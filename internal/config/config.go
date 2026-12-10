// Package config loads ocis-groupware's configuration from defaults, an optional YAML
// file, and environment variables, in that precedence order (env wins).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/owncloud/ocis-groupware/internal/logging"
	"github.com/owncloud/ocis-groupware/internal/ratelimit"
)

// Config holds ocis-groupware's runtime configuration.
type Config struct {
	HTTPAddr string `yaml:"http_addr"`
	// DebugAddr is where /metrics and /healthz are served, apart from the
	// public listener. It defaults to the loopback interface. Empty turns the
	// listener off.
	DebugAddr  string `yaml:"debug_addr"`
	LogLevel   string `yaml:"log_level"`
	OIDCIssuer string `yaml:"oidc_issuer"`
	// OIDCAudience lists the OAuth client ids whose tokens are accepted. A
	// token passes when its aud claim contains one of them or its azp claim
	// equals one of them. The default is "web", the client of oCIS Web. The
	// single entry "*" turns the check off.
	OIDCAudience StringList `yaml:"oidc_audience"`
	// OIDCCAFile is an optional PEM bundle of extra CAs trusted when
	// contacting the issuer.
	OIDCCAFile string `yaml:"oidc_ca_file"`
	// OCISURL is the URL the service reaches the oCIS Graph API at, with the
	// caller's token, to learn the caller's oCIS id and groups at sign-in. It
	// defaults to OIDCIssuer. It uses OIDCCAFile for TLS.
	OCISURL string `yaml:"ocis_url"`
	// DataDir is the directory that holds all service state. It must be writable.
	DataDir string `yaml:"data_dir"`
	// AdminSocket is the path of the unix socket that serves the admin API.
	// It defaults to admin.sock in DataDir.
	AdminSocket string `yaml:"admin_socket"`
	// LegacyTokenSecret is the instance secret of a classic installation. It
	// is needed to sign in with an app token imported from there: the
	// classic server keeps a token as sha512(token . secret). Without it,
	// imported tokens do not work.
	LegacyTokenSecret string `yaml:"legacy_token_secret"`
	// LegacyTokenTTL is how long an imported token stays valid without being
	// used. A Go duration such as 4320h.
	LegacyTokenTTL time.Duration `yaml:"legacy_token_ttl"`
	// CompatPaths also serves the classic DAV layout below /remote.php/dav:
	// principals at principals/users/{user}/, address books at
	// addressbooks/users/{user}/ and calendars at calendars/{user}/. Clients
	// that were set up against a classic server keep working at the URLs they
	// stored. The ingress has to send those paths to the service. Off by
	// default.
	CompatPaths bool `yaml:"compat_paths"`
	// IdentityMaxAge is the identity lease: a Basic sign-in (app password or
	// imported token) succeeds only if oCIS confirmed the user, with the
	// user's own token, within this time. The service has no credential for
	// oCIS, so this is how long the password of a deleted or disabled user, or
	// of a user removed from a group, can keep working. A Go duration such as
	// 720h. 0 turns the check off.
	IdentityMaxAge time.Duration `yaml:"identity_max_age"`
	// AppPasswordMaxLifetime is the lifetime of a new app password when the
	// request names none, and the longest one a request can ask for. A Go
	// duration such as 4320h, at least 24h. Passwords that exist keep the
	// expiry they were created with.
	AppPasswordMaxLifetime time.Duration `yaml:"app_password_max_lifetime"`
	// TrustedProxies lists the addresses and networks of the reverse proxies
	// in front of the service. Only requests from them are believed when they
	// say who the client is in X-Forwarded-For. The sign-in rate limiter
	// counts failures per client address.
	TrustedProxies []string `yaml:"trusted_proxies"`
	// AuthMaxFailures is how many failed app password sign-ins of one user
	// from one address are allowed within AuthFailureWindow. After that the
	// service answers 429 until the window has passed.
	AuthMaxFailures int `yaml:"auth_max_failures"`
	// AuthFailureWindow is how long failed sign-ins count.
	AuthFailureWindow time.Duration `yaml:"auth_failure_window"`

	// Colleagues configures the colleague address book. Its keys sit at the
	// top level of the YAML file.
	Colleagues Colleagues `yaml:",inline"`
	// LDAP is how the service reads the oCIS user directory for the
	// colleague address book.
	LDAP LDAP `yaml:"ldap"`
}

// Colleagues configures the shared colleague address book.
type Colleagues struct {
	// Enabled turns the book on (GROUPWARE_COLLEAGUES_ENABLED).
	Enabled bool `yaml:"colleagues_enabled"`
	// Email puts each user's address on their card (GROUPWARE_COLLEAGUES_EMAIL).
	Email bool `yaml:"colleagues_email"`
	// SyncInterval is the time between directory reads
	// (GROUPWARE_COLLEAGUES_SYNC_INTERVAL), at least MinColleaguesSyncInterval.
	SyncInterval time.Duration `yaml:"colleagues_sync_interval"`
}

// MinColleaguesSyncInterval is the least Colleagues.SyncInterval.
const MinColleaguesSyncInterval = time.Minute

// LDAP holds the directory settings. Every setting except the bind DN and
// password is read from the GROUPWARE_ variable first and from the same
// name with an OCIS_ prefix second (GROUPWARE_LDAP_URI, OCIS_LDAP_URI). The bind DN and password are read from GROUPWARE_LDAP_BIND_DN and
// GROUPWARE_LDAP_BIND_PASSWORD only, so the service never picks up the
// credentials of another oCIS service by accident.
//
// Environment variables, in field order: GROUPWARE_LDAP_URI,
// GROUPWARE_LDAP_CACERT, GROUPWARE_LDAP_INSECURE, GROUPWARE_LDAP_BIND_DN,
// GROUPWARE_LDAP_BIND_PASSWORD, GROUPWARE_LDAP_USER_BASE_DN,
// GROUPWARE_LDAP_USER_SCOPE, GROUPWARE_LDAP_USER_FILTER,
// GROUPWARE_LDAP_USER_OBJECTCLASS, GROUPWARE_LDAP_USER_SCHEMA_ID,
// GROUPWARE_LDAP_USER_SCHEMA_ID_IS_OCTETSTRING,
// GROUPWARE_LDAP_USER_SCHEMA_USERNAME, GROUPWARE_LDAP_USER_SCHEMA_DISPLAYNAME,
// GROUPWARE_LDAP_USER_SCHEMA_MAIL, GROUPWARE_LDAP_USER_SCHEMA_USER_TYPE,
// GROUPWARE_LDAP_DISABLE_USER_MECHANISM, GROUPWARE_LDAP_USER_ENABLED_ATTRIBUTE,
// GROUPWARE_LDAP_DISABLED_USERS_GROUP_DN, GROUPWARE_LDAP_USER_MEMBER_ATTRIBUTE,
// GROUPWARE_MULTI_INSTANCE_ENABLED, GROUPWARE_MULTI_INSTANCE_INSTANCEID.
type LDAP struct {
	URI      string `yaml:"uri"`
	CACert   string `yaml:"cacert"`
	Insecure bool   `yaml:"insecure"`

	BindDN       string `yaml:"bind_dn"`
	BindPassword string `yaml:"bind_password"`

	UserBaseDN      string `yaml:"user_base_dn"`
	UserScope       string `yaml:"user_scope"`
	UserFilter      string `yaml:"user_filter"`
	UserObjectClass string `yaml:"user_object_class"`

	UserIDAttribute     string `yaml:"user_id_attribute"`
	UserIDIsOctetString bool   `yaml:"user_id_is_octet_string"`

	UsernameAttribute    string `yaml:"username_attribute"`
	DisplayNameAttribute string `yaml:"display_name_attribute"`
	MailAttribute        string `yaml:"mail_attribute"`
	UserTypeAttribute    string `yaml:"user_type_attribute"`

	// DisableUserMechanism is none, attribute or group.
	DisableUserMechanism string `yaml:"disable_user_mechanism"`
	UserEnabledAttribute string `yaml:"user_enabled_attribute"`
	DisabledUsersGroupDN string `yaml:"disabled_users_group_dn"`

	MultiInstance       bool   `yaml:"multi_instance"`
	InstanceID          string `yaml:"instance_id"`
	UserMemberAttribute string `yaml:"user_member_attribute"`
}

// MinAppPasswordMaxLifetime is the least AppPasswordMaxLifetime: the shortest
// lifetime a request can ask for is one day.
const MinAppPasswordMaxLifetime = 24 * time.Hour

// StringList is a list of strings that YAML may spell as a list or as one
// scalar. A scalar may hold several entries separated by commas, as the
// environment variable does.
type StringList []string

// UnmarshalYAML implements yaml.Unmarshaler.
func (l *StringList) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		*l = splitList(node.Value)
		return nil
	case yaml.SequenceNode:
		var items []string
		if err := node.Decode(&items); err != nil {
			return err
		}
		*l = splitList(strings.Join(items, ","))
		return nil
	}
	return fmt.Errorf("line %d: want a string or a list of strings", node.Line)
}

// AllowsAnyClient reports whether the list is the "*" wildcard.
func (l StringList) AllowsAnyClient() bool {
	return len(l) == 1 && l[0] == "*"
}

// splitList splits a comma separated value and drops blanks.
func splitList(v string) StringList {
	list := StringList{}
	for _, entry := range strings.Split(v, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			list = append(list, entry)
		}
	}
	return list
}

// DefaultLDAPBindDN is the account the sync binds as unless configured.
const DefaultLDAPBindDN = "uid=reva,ou=sysusers,o=libregraph-idm"

// Default returns the built-in configuration defaults.
func Default() Config {
	return Config{
		HTTPAddr:  ":8080",
		DebugAddr: "127.0.0.1:9180",
		LogLevel:  "info",

		OIDCAudience: StringList{"web"},

		LegacyTokenTTL: 180 * 24 * time.Hour,

		AppPasswordMaxLifetime: 4320 * time.Hour,
		IdentityMaxAge:         720 * time.Hour,

		AuthMaxFailures:   10,
		AuthFailureWindow: 15 * time.Minute,

		Colleagues: Colleagues{
			Enabled:      true,
			Email:        true,
			SyncInterval: 15 * time.Minute,
		},
		LDAP: LDAP{
			BindDN:               DefaultLDAPBindDN,
			UserBaseDN:           "ou=users,o=libregraph-idm",
			UserScope:            "sub",
			UserObjectClass:      "inetOrgPerson",
			UserIDAttribute:      "owncloudUUID",
			UsernameAttribute:    "uid",
			DisplayNameAttribute: "displayName",
			MailAttribute:        "mail",
			UserTypeAttribute:    "ownCloudUserType",
			DisableUserMechanism: "attribute",
			UserEnabledAttribute: "ownCloudUserEnabled",
			DisabledUsersGroupDN: "cn=DisabledUsersGroup,ou=groups,o=libregraph-idm",
		},
	}
}

// Load builds a Config starting from Default(), overlaying the YAML file at
// path (if path is non-empty), then overlaying any set GROUPWARE_* environment
// variables. Environment variables always win over the file, which always
// wins over defaults.
func Load(path string) (Config, error) {
	cfg := Default()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("config: reading %s: %w", path, err)
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("config: parsing %s: %w", path, err)
		}
	}

	if v, ok := os.LookupEnv("GROUPWARE_HTTP_ADDR"); ok {
		cfg.HTTPAddr = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_DEBUG_ADDR"); ok {
		cfg.DebugAddr = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_LOG_LEVEL"); ok {
		cfg.LogLevel = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_OIDC_ISSUER"); ok {
		cfg.OIDCIssuer = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_OIDC_AUDIENCE"); ok {
		cfg.OIDCAudience = splitList(v)
	}
	if v, ok := os.LookupEnv("GROUPWARE_OIDC_CA_FILE"); ok {
		cfg.OIDCCAFile = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_OCIS_URL"); ok {
		cfg.OCISURL = v
	}
	if cfg.OCISURL == "" {
		cfg.OCISURL = cfg.OIDCIssuer
	}
	if v, ok := os.LookupEnv("GROUPWARE_DATA_DIR"); ok {
		cfg.DataDir = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_ADMIN_SOCKET"); ok {
		cfg.AdminSocket = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_LEGACY_TOKEN_SECRET"); ok {
		cfg.LegacyTokenSecret = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_LEGACY_TOKEN_TTL"); ok {
		ttl, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: GROUPWARE_LEGACY_TOKEN_TTL: %w", err)
		}
		cfg.LegacyTokenTTL = ttl
	}
	if v, ok := os.LookupEnv("GROUPWARE_IDENTITY_MAX_AGE"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: GROUPWARE_IDENTITY_MAX_AGE: %w", err)
		}
		cfg.IdentityMaxAge = d
	}
	if v, ok := os.LookupEnv("GROUPWARE_APP_PASSWORD_MAX_LIFETIME"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: GROUPWARE_APP_PASSWORD_MAX_LIFETIME: %w", err)
		}
		cfg.AppPasswordMaxLifetime = d
	}
	if v, ok := os.LookupEnv("GROUPWARE_COMPAT_PATHS"); ok {
		on, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: GROUPWARE_COMPAT_PATHS: %w", err)
		}
		cfg.CompatPaths = on
	}
	if v, ok := os.LookupEnv("GROUPWARE_TRUSTED_PROXIES"); ok {
		cfg.TrustedProxies = splitList(v)
	}
	if v, ok := os.LookupEnv("GROUPWARE_AUTH_MAX_FAILURES"); ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: GROUPWARE_AUTH_MAX_FAILURES: %w", err)
		}
		cfg.AuthMaxFailures = n
	}
	if v, ok := os.LookupEnv("GROUPWARE_AUTH_FAILURE_WINDOW"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("config: GROUPWARE_AUTH_FAILURE_WINDOW: %w", err)
		}
		cfg.AuthFailureWindow = d
	}
	if cfg.AdminSocket == "" && cfg.DataDir != "" {
		cfg.AdminSocket = filepath.Join(cfg.DataDir, "admin.sock")
	}
	if err := loadColleagues(&cfg); err != nil {
		return Config{}, err
	}
	if err := cfg.validateColleagues(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// lookupLDAP returns the value of GROUPWARE_<name>, or else OCIS_<name>. An
// empty value counts as unset.
func lookupLDAP(name string) (string, bool) {
	if v, ok := os.LookupEnv("GROUPWARE_" + name); ok && v != "" {
		return v, true
	}
	if v, ok := os.LookupEnv("OCIS_" + name); ok && v != "" {
		return v, true
	}
	return "", false
}

// loadColleagues overlays the colleague book and LDAP environment variables.
func loadColleagues(cfg *Config) error {
	boolEnv := func(key string, dst *bool, lookup func(string) (string, bool)) error {
		if v, ok := lookup(key); ok {
			on, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("config: %s: %w", key, err)
			}
			*dst = on
		}
		return nil
	}
	own := func(name string) (string, bool) { return os.LookupEnv("GROUPWARE_" + name) }
	for _, b := range []struct {
		name string
		dst  *bool
	}{
		{"COLLEAGUES_ENABLED", &cfg.Colleagues.Enabled},
		{"COLLEAGUES_EMAIL", &cfg.Colleagues.Email},
	} {
		if err := boolEnv(b.name, b.dst, own); err != nil {
			return err
		}
	}
	if v, ok := os.LookupEnv("GROUPWARE_COLLEAGUES_SYNC_INTERVAL"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("config: GROUPWARE_COLLEAGUES_SYNC_INTERVAL: %w", err)
		}
		cfg.Colleagues.SyncInterval = d
	}

	l := &cfg.LDAP
	// The bind account is never taken from OCIS_LDAP_BIND_*.
	if v, ok := os.LookupEnv("GROUPWARE_LDAP_BIND_DN"); ok {
		l.BindDN = v
	}
	if v, ok := os.LookupEnv("GROUPWARE_LDAP_BIND_PASSWORD"); ok {
		l.BindPassword = v
	}
	for _, s := range []struct {
		name string
		dst  *string
	}{
		{"LDAP_URI", &l.URI},
		{"LDAP_CACERT", &l.CACert},
		{"LDAP_USER_BASE_DN", &l.UserBaseDN},
		{"LDAP_USER_SCOPE", &l.UserScope},
		{"LDAP_USER_FILTER", &l.UserFilter},
		{"LDAP_USER_OBJECTCLASS", &l.UserObjectClass},
		{"LDAP_USER_SCHEMA_ID", &l.UserIDAttribute},
		{"LDAP_USER_SCHEMA_USERNAME", &l.UsernameAttribute},
		{"LDAP_USER_SCHEMA_DISPLAYNAME", &l.DisplayNameAttribute},
		{"LDAP_USER_SCHEMA_MAIL", &l.MailAttribute},
		{"LDAP_USER_SCHEMA_USER_TYPE", &l.UserTypeAttribute},
		{"LDAP_DISABLE_USER_MECHANISM", &l.DisableUserMechanism},
		{"LDAP_USER_ENABLED_ATTRIBUTE", &l.UserEnabledAttribute},
		{"LDAP_DISABLED_USERS_GROUP_DN", &l.DisabledUsersGroupDN},
		{"LDAP_USER_MEMBER_ATTRIBUTE", &l.UserMemberAttribute},
		{"MULTI_INSTANCE_INSTANCEID", &l.InstanceID},
	} {
		if v, ok := lookupLDAP(s.name); ok {
			*s.dst = v
		}
	}
	for _, b := range []struct {
		name string
		dst  *bool
	}{
		{"LDAP_INSECURE", &l.Insecure},
		{"LDAP_USER_SCHEMA_ID_IS_OCTETSTRING", &l.UserIDIsOctetString},
		{"MULTI_INSTANCE_ENABLED", &l.MultiInstance},
	} {
		if err := boolEnv(b.name, b.dst, lookupLDAP); err != nil {
			return err
		}
	}
	return nil
}

// ColleaguesActive says whether the colleague book will run: it is switched
// on and the directory has a URI and a bind password. Otherwise it is off.
func (cfg Config) ColleaguesActive() bool {
	return cfg.Colleagues.Enabled && cfg.LDAP.URI != "" && cfg.LDAP.BindPassword != ""
}

// validateColleagues checks the colleague book and LDAP settings.
func (cfg Config) validateColleagues() error {
	if cfg.Colleagues.SyncInterval < MinColleaguesSyncInterval {
		return fmt.Errorf("config: colleagues_sync_interval must be at least %v", MinColleaguesSyncInterval)
	}
	if !cfg.ColleaguesActive() {
		// The book is off, so inherited LDAP settings are never used.
		return nil
	}
	switch cfg.LDAP.DisableUserMechanism {
	case "none", "attribute", "group":
	default:
		return fmt.Errorf("config: ldap.disable_user_mechanism must be none, attribute or group, not %q", cfg.LDAP.DisableUserMechanism)
	}
	return nil
}

// Validate checks that cfg is well-formed.
func (cfg Config) Validate() error {
	if cfg.HTTPAddr == "" {
		return fmt.Errorf("config: http_addr must not be empty")
	}
	if _, err := logging.ParseLevel(cfg.LogLevel); err != nil {
		return fmt.Errorf("config: log_level: %w", err)
	}
	if cfg.OIDCIssuer == "" {
		return fmt.Errorf("config: oidc_issuer must be set (GROUPWARE_OIDC_ISSUER)")
	}
	if len(cfg.OIDCAudience) == 0 {
		return fmt.Errorf(`config: oidc_audience must list at least one client id (GROUPWARE_OIDC_AUDIENCE); use "*" to accept tokens of any client`)
	}
	if cfg.DataDir == "" {
		return fmt.Errorf("config: data_dir must be set (GROUPWARE_DATA_DIR)")
	}
	if cfg.LegacyTokenTTL < 0 {
		return fmt.Errorf("config: legacy_token_ttl must not be negative")
	}
	if cfg.IdentityMaxAge < 0 {
		return fmt.Errorf("config: identity_max_age must not be negative")
	}
	if cfg.AppPasswordMaxLifetime < MinAppPasswordMaxLifetime {
		return fmt.Errorf("config: app_password_max_lifetime must be at least %v", MinAppPasswordMaxLifetime)
	}
	if cfg.AuthMaxFailures < 1 {
		return fmt.Errorf("config: auth_max_failures must be at least 1")
	}
	if cfg.AuthFailureWindow <= 0 {
		return fmt.Errorf("config: auth_failure_window must be positive")
	}
	if _, err := ratelimit.ParseProxies(cfg.TrustedProxies); err != nil {
		return fmt.Errorf("config: trusted_proxies: %w", err)
	}
	return nil
}
