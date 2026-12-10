package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// serverTimeouts are the limits of the admin server. The bulk endpoints move
// the deadlines of their own request as they make progress.
type serverTimeouts struct {
	readHeader, read, write, idle time.Duration
}

// defaultTimeouts keep a client that connects and sends nothing, or trickles
// a request, from holding the service's shutdown.
var defaultTimeouts = serverTimeouts{
	readHeader: 10 * time.Second,
	read:       30 * time.Second,
	write:      5 * time.Minute,
	idle:       time.Minute,
}

// Serve serves the admin API on l until ctx is cancelled, then shuts the
// server down and returns. It takes a unix listener and nothing else, so a
// network listener cannot be handed to it by mistake. Closing the listener
// does not remove the socket file; the caller does that.
func Serve(ctx context.Context, l *net.UnixListener, reg Registry, logger *slog.Logger, opts ...Option) error {
	if l == nil {
		return errors.New("admin: no listener")
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	h := newHandler(reg, logger, opts)
	srv := &http.Server{
		Handler:           h.routes(),
		ReadHeaderTimeout: h.timeouts.readHeader,
		ReadTimeout:       h.timeouts.read,
		WriteTimeout:      h.timeouts.write,
		IdleTimeout:       h.timeouts.idle,
		MaxHeaderBytes:    16 << 10,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("admin: serve: %w", err)
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("admin: shutdown: %w", err)
		}
		return nil
	}
}
