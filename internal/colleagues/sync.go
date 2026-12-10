package colleagues

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/LukasHirt/groupkit/store"
	"github.com/prometheus/client_golang/prometheus"
)

// ErrEmptyDirectory is returned when the directory lists no users while the
// book has cards. The first such run keeps the book; a second one in a row is
// believed and empties it.
var ErrEmptyDirectory = errors.New("colleagues: directory returned no users")

// Source lists the people of the book.
type Source interface {
	People(ctx context.Context) ([]Person, error)
}

// SourceFunc adapts a function to a Source.
type SourceFunc func(ctx context.Context) ([]Person, error)

// People implements Source.
func (f SourceFunc) People(ctx context.Context) ([]Person, error) { return f(ctx) }

// Result counts what one run did. Total is the number of cards in the book
// afterwards.
type Result struct{ Added, Updated, Removed, Total int }

// SyncConfig configures a Syncer.
type SyncConfig struct {
	Store    store.Store
	Source   Source
	Email    bool
	Interval time.Duration
	Logger   *slog.Logger
	// Registerer receives the sync metrics. Nil means no metrics.
	Registerer prometheus.Registerer
}

// Syncer mirrors a Source into the colleague collection of a store.
type Syncer struct {
	store    store.Store
	source   Source
	email    bool
	interval time.Duration
	logger   *slog.Logger
	metrics  *metrics
	// after is time.After unless a test replaces it.
	after func(time.Duration) <-chan time.Time

	mu        sync.Mutex
	lastEmpty bool // the previous run saw an empty directory; memory only
}

type metrics struct {
	lastSuccess prometheus.Gauge
	users       prometheus.Gauge
	duration    prometheus.Histogram
	failures    prometheus.Counter
}

// NewSyncer checks cfg and builds a Syncer.
func NewSyncer(cfg SyncConfig) (*Syncer, error) {
	if cfg.Store == nil || cfg.Source == nil {
		return nil, errors.New("colleagues: store and source are required")
	}
	if cfg.Interval <= 0 {
		return nil, errors.New("colleagues: sync interval must be positive")
	}
	s := &Syncer{
		store: cfg.Store, source: cfg.Source, email: cfg.Email,
		interval: cfg.Interval, logger: cfg.Logger, after: time.After,
	}
	if s.logger == nil {
		s.logger = slog.Default()
	}
	if cfg.Registerer != nil {
		m := &metrics{
			lastSuccess: prometheus.NewGauge(prometheus.GaugeOpts{
				Name: "groupware_colleagues_last_success_timestamp_seconds",
				Help: "Unix time of the last successful colleague sync.",
			}),
			users: prometheus.NewGauge(prometheus.GaugeOpts{
				Name: "groupware_colleagues_users",
				Help: "Number of users in the colleague address book.",
			}),
			duration: prometheus.NewHistogram(prometheus.HistogramOpts{
				Name:    "groupware_colleagues_sync_duration_seconds",
				Help:    "Duration of colleague sync runs.",
				Buckets: prometheus.ExponentialBuckets(0.01, 4, 8),
			}),
			failures: prometheus.NewCounter(prometheus.CounterOpts{
				Name: "groupware_colleagues_sync_failures_total",
				Help: "Number of failed colleague sync runs.",
			}),
		}
		for _, c := range []prometheus.Collector{m.lastSuccess, m.users, m.duration, m.failures} {
			if err := cfg.Registerer.Register(c); err != nil {
				return nil, fmt.Errorf("colleagues: register metrics: %w", err)
			}
		}
		s.metrics = m
	}
	return s, nil
}

// retryDelays are the waits after the first failed runs. Later retries double
// the last one.
var retryDelays = []time.Duration{10 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute}

// retryDelay is the wait before retry number attempt (from 0) after a failed
// run, never longer than the sync interval.
func retryDelay(attempt int, interval time.Duration) time.Duration {
	d := retryDelays[len(retryDelays)-1]
	if attempt < len(retryDelays) {
		d = retryDelays[attempt]
	} else {
		for i := len(retryDelays); i <= attempt && d < interval; i++ {
			d *= 2
		}
	}
	return min(d, interval)
}

// Run syncs once, then every interval, until ctx is done. A failed run is
// logged and counted, and retried after a growing wait that never exceeds the
// interval. A successful run resets the wait.
func (s *Syncer) Run(ctx context.Context) {
	failed := 0
	for {
		wait := s.interval
		if _, err := s.RunOnce(ctx); err != nil {
			if ctx.Err() == nil {
				s.logger.Error("colleague sync failed", "error", err)
			}
			wait = retryDelay(failed, s.interval)
			failed++
		} else {
			failed = 0
		}
		select {
		case <-ctx.Done():
			return
		case <-s.after(wait):
		}
	}
}

// RunOnce makes the book match the directory. When the directory cannot be
// read, the book is left as it was.
func (s *Syncer) RunOnce(ctx context.Context) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	start := time.Now()
	res, err := s.sync(ctx)
	if s.metrics != nil {
		s.metrics.duration.Observe(time.Since(start).Seconds())
		if err != nil {
			s.metrics.failures.Inc()
		} else {
			s.metrics.users.Set(float64(res.Total))
			s.metrics.lastSuccess.SetToCurrentTime()
		}
	}
	if err == nil && (res.Added+res.Updated+res.Removed) > 0 {
		s.logger.Info("colleague book synced", "added", res.Added, "updated", res.Updated,
			"removed", res.Removed, "total", res.Total)
	}
	return res, err
}

func (s *Syncer) sync(ctx context.Context) (Result, error) {
	ref := store.CollectionRef{Owner: Owner, Kind: store.KindAddressBook, Name: CollectionName}
	people, err := s.source.People(ctx)
	if err != nil {
		s.lastEmpty = false
		return Result{}, fmt.Errorf("colleagues: read directory: %w", err)
	}
	if err := s.ensureCollection(ctx, ref); err != nil {
		return Result{}, err
	}
	have, err := s.store.ListObjects(ctx, ref, store.ListOptions{IncludeData: true})
	if err != nil {
		return Result{}, fmt.Errorf("colleagues: list book: %w", err)
	}

	want := make(map[string]Person, len(people))
	for _, p := range people {
		name := ObjectName(p.ID)
		if p.ID == "" || store.ValidateName(name) != nil {
			s.logger.Warn("colleague skipped: unusable id", "id", p.ID, "username", p.Username)
			continue
		}
		if _, dup := want[name]; dup {
			s.logger.Warn("colleague skipped: duplicate id", "id", p.ID, "username", p.Username)
			continue
		}
		want[name] = p
	}

	if len(want) == 0 && len(have) > 0 && !s.lastEmpty {
		s.lastEmpty = true
		return Result{Total: len(have)}, ErrEmptyDirectory
	}
	s.lastEmpty = len(want) == 0

	existing := make(map[string]store.Object, len(have))
	for _, o := range have {
		existing[o.Name] = o
	}
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	sort.Strings(names)

	var res Result
	for _, name := range names {
		p := want[name]
		data := Card(p, s.email)
		old, ok := existing[name]
		if ok && string(old.Data) == string(data) {
			continue
		}
		if _, err := s.store.PutObject(ctx, ref, name, data, store.PutOptions{UID: p.ID}); err != nil {
			return res, fmt.Errorf("colleagues: write %s: %w", name, err)
		}
		if ok {
			res.Updated++
		} else {
			res.Added++
		}
	}
	for _, o := range have {
		if _, keep := want[o.Name]; keep {
			continue
		}
		if err := s.store.DeleteObject(ctx, ref, o.Name, store.DeleteOptions{}); err != nil && !errors.Is(err, store.ErrNotFound) {
			return res, fmt.Errorf("colleagues: delete %s: %w", o.Name, err)
		}
		res.Removed++
	}
	res.Total = len(want)
	return res, nil
}

func (s *Syncer) ensureCollection(ctx context.Context, ref store.CollectionRef) error {
	_, err := s.store.GetCollection(ctx, ref)
	if err == nil {
		return nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("colleagues: get book: %w", err)
	}
	_, err = s.store.CreateCollection(ctx, ref, store.Props{DisplayName: DisplayName})
	if err != nil && !errors.Is(err, store.ErrExists) {
		return fmt.Errorf("colleagues: create book: %w", err)
	}
	return nil
}
