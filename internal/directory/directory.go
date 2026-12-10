// Package directory reads oCIS users, read-only, from the LDAP server oCIS
// itself uses. It does not import the service configuration so it can be
// tested and reused on its own.
package directory

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"
	"github.com/google/uuid"
)

// ErrMisconfigured is returned by New when the settings cannot work.
var ErrMisconfigured = errors.New("directory: misconfigured")

const (
	libregraphBindDN = "uid=libregraph,ou=sysusers,o=libregraph-idm"
	pagingSize       = 500
	dialTimeout      = 15 * time.Second
	requestTimeout   = 30 * time.Second
	userTypeMember   = "Member"
)

// User is a directory user as the address book needs it.
type User struct{ ID, Username, DisplayName, Mail string }

// Settings mirror the LDAP settings of the service configuration.
type Settings struct {
	URI                  string
	CACert               string
	Insecure             bool
	BindDN               string
	BindPassword         string
	UserBaseDN           string
	UserScope            string
	UserFilter           string
	UserObjectClass      string
	UserIDAttribute      string
	UserIDIsOctetString  bool
	UsernameAttribute    string
	DisplayNameAttribute string
	MailAttribute        string
	UserTypeAttribute    string
	DisableUserMechanism string
	UserEnabledAttribute string
	DisabledUsersGroupDN string
	MultiInstance        bool
	InstanceID           string
	UserMemberAttribute  string
}

// Conn is the part of *ldap.Conn the reader uses. Tests fake it.
type Conn interface {
	Bind(username, password string) error
	SearchWithPaging(req *ldap.SearchRequest, pagingSize uint32) (*ldap.SearchResult, error)
	Close() error
}

// Option customises a Reader.
type Option func(*Reader)

// WithDialer replaces the LDAP dialer.
func WithDialer(dial func(ctx context.Context) (Conn, error)) Option {
	return func(r *Reader) { r.dial = dial }
}

// Reader lists users from LDAP.
type Reader struct {
	s      Settings
	scope  int
	dial   func(ctx context.Context) (Conn, error)
	logger *slog.Logger
}

// New validates the settings and returns a Reader.
func New(s Settings, logger *slog.Logger, opts ...Option) (*Reader, error) {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if s.URI == "" {
		return nil, fmt.Errorf("%w: LDAP URI is not set", ErrMisconfigured)
	}
	if normalizeDN(s.BindDN) == libregraphBindDN {
		return nil, fmt.Errorf("%w: refusing to bind as %s, use a dedicated read-only account", ErrMisconfigured, libregraphBindDN)
	}
	if s.MultiInstance && (s.InstanceID == "" || s.UserMemberAttribute == "") {
		return nil, fmt.Errorf("%w: multi-instance mode needs an instance id and a user member attribute", ErrMisconfigured)
	}
	switch strings.ToLower(s.DisableUserMechanism) {
	case "none", "attribute":
	case "group":
		if s.DisabledUsersGroupDN == "" {
			return nil, fmt.Errorf("%w: disable user mechanism group needs a disabled users group DN", ErrMisconfigured)
		}
	default:
		return nil, fmt.Errorf("%w: invalid disable user mechanism %q", ErrMisconfigured, s.DisableUserMechanism)
	}
	var scope int
	switch strings.ToLower(s.UserScope) {
	case "", "sub":
		scope = ldap.ScopeWholeSubtree
	case "one":
		scope = ldap.ScopeSingleLevel
	case "base":
		scope = ldap.ScopeBaseObject
	default:
		return nil, fmt.Errorf("%w: invalid user scope %q", ErrMisconfigured, s.UserScope)
	}
	r := &Reader{s: s, scope: scope, logger: logger}
	r.dial = r.dialLDAP
	for _, o := range opts {
		o(r)
	}
	if s.Insecure {
		logger.Warn("LDAP server certificate verification is disabled")
	}
	return r, nil
}

// Users returns all enabled users of type Member.
func (r *Reader) Users(ctx context.Context) ([]User, error) {
	c, err := r.dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("directory: connect: %w", err)
	}
	defer func() { _ = c.Close() }()

	// A stalled server must not block the caller past ctx: closing the
	// connection makes the pending request return.
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = c.Close()
		case <-done:
		}
	}()
	users, err := r.users(ctx, c)
	if err != nil {
		if cerr := ctx.Err(); cerr != nil {
			return nil, cerr
		}
		return nil, err
	}
	return users, nil
}

func (r *Reader) users(ctx context.Context, c Conn) ([]User, error) {
	var err error
	if err := c.Bind(r.s.BindDN, r.s.BindPassword); err != nil {
		return nil, fmt.Errorf("directory: bind: %w", err)
	}

	var disabledDNs map[string]struct{}
	if strings.EqualFold(r.s.DisableUserMechanism, "group") {
		if disabledDNs, err = r.disabledMembers(c); err != nil {
			return nil, err
		}
	}

	req := ldap.NewSearchRequest(r.s.UserBaseDN, r.scope, ldap.NeverDerefAliases, 0, 0, false,
		userFilter(r.s), r.attributes(), nil)
	res, err := c.SearchWithPaging(req, pagingSize)
	if err != nil {
		return nil, fmt.Errorf("directory: search users: %w", err)
	}

	users := make([]User, 0, len(res.Entries))
	for _, e := range res.Entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if t := e.GetEqualFoldAttributeValue(r.s.UserTypeAttribute); t != "" && t != userTypeMember {
			continue
		}
		if !r.enabled(e, disabledDNs) {
			continue
		}
		id := r.userID(e)
		username := e.GetEqualFoldAttributeValue(r.s.UsernameAttribute)
		if id == "" || username == "" {
			r.logger.Warn("skipping directory entry without id or username", "dn", e.DN)
			continue
		}
		users = append(users, User{
			ID:          id,
			Username:    username,
			DisplayName: e.GetEqualFoldAttributeValue(r.s.DisplayNameAttribute),
			Mail:        e.GetEqualFoldAttributeValue(r.s.MailAttribute),
		})
	}
	return users, nil
}

func (r *Reader) attributes() []string {
	attrs := []string{r.s.UserIDAttribute, r.s.UsernameAttribute, r.s.DisplayNameAttribute, r.s.MailAttribute, r.s.UserTypeAttribute}
	if strings.EqualFold(r.s.DisableUserMechanism, "attribute") {
		attrs = append(attrs, r.s.UserEnabledAttribute)
	}
	out := attrs[:0]
	for _, a := range attrs {
		if a != "" {
			out = append(out, a)
		}
	}
	return out
}

// userID reads the id attribute, converting a 16 byte binary value to its
// UUID string as oCIS does.
func (r *Reader) userID(e *ldap.Entry) string {
	if !r.s.UserIDIsOctetString {
		return e.GetEqualFoldAttributeValue(r.s.UserIDAttribute)
	}
	id, err := uuid.FromBytes(e.GetEqualFoldRawAttributeValue(r.s.UserIDAttribute))
	if err != nil {
		return ""
	}
	return id.String()
}

// enabled applies the oCIS disable mechanisms. With "attribute" a user is
// enabled unless the attribute parses as false; with "group" a user is
// disabled when listed as member of the disabled users group.
func (r *Reader) enabled(e *ldap.Entry, disabled map[string]struct{}) bool {
	switch strings.ToLower(r.s.DisableUserMechanism) {
	case "attribute":
		if v, err := strconv.ParseBool(e.GetEqualFoldAttributeValue(r.s.UserEnabledAttribute)); err == nil {
			return v
		}
	case "group":
		_, off := disabled[normalizeDN(e.DN)]
		return !off
	}
	return true
}

func (r *Reader) disabledMembers(c Conn) (map[string]struct{}, error) {
	req := ldap.NewSearchRequest(r.s.DisabledUsersGroupDN, ldap.ScopeBaseObject, ldap.NeverDerefAliases, 1, 0, false,
		"(objectClass=*)", []string{"member"}, nil)
	res, err := c.SearchWithPaging(req, pagingSize)
	if err != nil {
		return nil, fmt.Errorf("directory: read disabled users group: %w", err)
	}
	m := map[string]struct{}{}
	for _, e := range res.Entries {
		for _, dn := range e.GetEqualFoldAttributeValues("member") {
			m[normalizeDN(dn)] = struct{}{}
		}
	}
	return m, nil
}

func normalizeDN(dn string) string {
	parsed, err := ldap.ParseDN(dn)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(dn))
	}
	parts := make([]string, 0, len(parsed.RDNs))
	for _, rdn := range parsed.RDNs {
		for _, a := range rdn.Attributes {
			parts = append(parts, strings.ToLower(a.Type)+"="+strings.ToLower(a.Value))
		}
	}
	return strings.Join(parts, ",")
}

// tlsConfig builds the client TLS configuration. ServerName comes from the
// URI because go-ldap's StartTLS does not set it.
func tlsConfig(s Settings) (*tls.Config, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: s.Insecure} //nolint:gosec // explicit opt-in, warned about in New
	if u, err := url.Parse(s.URI); err == nil {
		cfg.ServerName = u.Hostname()
	}
	if s.CACert != "" {
		pem, err := os.ReadFile(s.CACert)
		if err != nil {
			return nil, fmt.Errorf("read CA certificate: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("no certificates found in %s", s.CACert)
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

func (r *Reader) dialLDAP(ctx context.Context) (Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tlsCfg, err := tlsConfig(r.s)
	if err != nil {
		return nil, err
	}
	conn, err := ldap.DialURL(r.s.URI,
		ldap.DialWithDialer(&net.Dialer{Timeout: dialTimeout}),
		ldap.DialWithTLSConfig(tlsCfg))
	if err != nil {
		return nil, err
	}
	conn.SetTimeout(requestTimeout)
	if strings.HasPrefix(strings.ToLower(r.s.URI), "ldap://") {
		if err := conn.StartTLS(tlsCfg.Clone()); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("start TLS: %w", err)
		}
	}
	return conn, nil
}
