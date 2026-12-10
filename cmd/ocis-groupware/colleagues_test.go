package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/LukasHirt/groupkit/store/filestore"
	"golang.org/x/crypto/bcrypt"

	"github.com/owncloud/ocis-groupware/internal/auth"
	"github.com/owncloud/ocis-groupware/internal/colleagues"
	"github.com/owncloud/ocis-groupware/internal/config"
	"github.com/owncloud/ocis-groupware/internal/davmount"
	"github.com/owncloud/ocis-groupware/internal/directory"
	"github.com/owncloud/ocis-groupware/internal/graphapi"
	"github.com/owncloud/ocis-groupware/internal/principals"
)

type noVerifier struct{}

func (noVerifier) Verify(context.Context, string) (auth.Claims, error) {
	return auth.Claims{}, auth.ErrInvalidToken
}

// davFixture is the DAV handler over the colleague wiring of main, with alice
// signed in by app password.
type davFixture struct {
	dav    http.Handler
	header string
	logs   *bytes.Buffer
}

func newDAVFixture(t *testing.T, cfg config.Config, src colleagues.Source) *davFixture {
	t.Helper()
	dir := t.TempDir()
	st, err := filestore.Open(dir, filestore.WithMaxJournal(20000))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewTextHandler(logs, nil))
	reg, err := principals.NewRegistry(dir, st, st.OwnerDir, logger,
		principals.WithBcryptCost(bcrypt.MinCost), principals.WithReservedOwners(colleagues.Owner))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := reg.Provision(context.Background(), "sub-1", "alice", "Alice"); err != nil {
		t.Fatal(err)
	}
	_, secret, err := reg.IssueAppPassword(context.Background(), "sub-1", "Phone", time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	colleagueSource = src
	t.Cleanup(func() { colleagueSource = nil })
	ctx, cancel := context.WithCancel(context.Background())
	book, stop := startColleagues(ctx, cfg, st, nil, logger)
	t.Cleanup(func() { cancel(); stop() })

	dav, _, err := davmount.New(davmount.Config{
		Store: colleagues.Wrap(st, book), Registry: reg, Verifier: noVerifier{}, Logger: logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	return &davFixture{
		dav:    dav,
		header: "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:"+secret)),
		logs:   logs,
	}
}

func (f *davFixture) home(t *testing.T) string {
	t.Helper()
	req := httptest.NewRequest("PROPFIND", "/dav/addressbooks/alice/", strings.NewReader(
		`<?xml version="1.0"?><d:propfind xmlns:d="DAV:"><d:prop><d:displayname/></d:prop></d:propfind>`))
	req.Header.Set("Authorization", f.header)
	req.Header.Set("Depth", "1")
	rec := httptest.NewRecorder()
	f.dav.ServeHTTP(rec, req)
	if rec.Code != http.StatusMultiStatus {
		t.Fatalf("PROPFIND = %d %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

func colleagueConfig(uri string) config.Config {
	cfg := config.Config{}
	cfg.Colleagues = config.Colleagues{Enabled: true, Email: true, SyncInterval: time.Minute}
	cfg.LDAP.URI = uri
	cfg.LDAP.BindPassword = "secret"
	return cfg
}

func TestColleaguesOffWithoutURI(t *testing.T) {
	src := colleagues.SourceFunc(func(context.Context) ([]colleagues.Person, error) {
		t.Error("the source was read although there is no LDAP URI")
		return nil, nil
	})
	f := newDAVFixture(t, colleagueConfig(""), src)
	time.Sleep(50 * time.Millisecond)
	if body := f.home(t); strings.Contains(body, colleagues.PresentedName) {
		t.Fatalf("home lists the book:\n%s", body)
	}
	if n := strings.Count(f.logs.String(), "colleague book is off: no LDAP URI"); n != 1 {
		t.Fatalf("logged %d times, want once:\n%s", n, f.logs)
	}
}

func TestColleaguesOffWithoutBindPassword(t *testing.T) {
	src := colleagues.SourceFunc(func(context.Context) ([]colleagues.Person, error) {
		t.Error("the source was read although there is no bind password")
		return nil, nil
	})
	cfg := colleagueConfig("ldaps://directory.invalid:636")
	cfg.LDAP.BindPassword = ""
	f := newDAVFixture(t, cfg, src)
	time.Sleep(50 * time.Millisecond)
	if body := f.home(t); strings.Contains(body, colleagues.PresentedName) {
		t.Fatalf("home lists the book:\n%s", body)
	}
	logs := f.logs.String()
	if n := strings.Count(logs, "colleague book is off: no LDAP bind password"); n != 1 {
		t.Fatalf("logged %d times, want once:\n%s", n, logs)
	}
	if strings.Contains(logs, "level=ERROR") || strings.Contains(logs, "level=WARN") {
		t.Fatalf("unexpected error logs:\n%s", logs)
	}
}

func TestColleaguesWiredIntoDAV(t *testing.T) {
	src := colleagues.SourceFunc(func(context.Context) ([]colleagues.Person, error) {
		return []colleagues.Person{{ID: "u1", Username: "ada", DisplayName: "Ada Lovelace", Mail: "ada@example.org"}}, nil
	})
	f := newDAVFixture(t, colleagueConfig("ldaps://directory.invalid:636"), src)
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(f.home(t), colleagues.PresentedName) {
		if time.Now().After(deadline) {
			t.Fatalf("home never listed %s:\n%s", colleagues.PresentedName, f.home(t))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestColleaguesMisconfiguredLeavesServiceUp(t *testing.T) {
	cfg := colleagueConfig("ldaps://directory.invalid:636")
	cfg.LDAP.DisableUserMechanism = ""
	f := newDAVFixture(t, cfg, nil)
	if strings.Contains(f.home(t), colleagues.PresentedName) {
		t.Fatal("the book is listed")
	}
	if !strings.Contains(f.logs.String(), "colleague book is off") {
		t.Fatalf("no log line:\n%s", f.logs)
	}
}

func TestDirectorySettingsMapsEveryField(t *testing.T) {
	var in config.LDAP
	v := reflect.ValueOf(&in).Elem()
	for i := range v.NumField() {
		switch v.Field(i).Kind() {
		case reflect.String:
			v.Field(i).SetString("v-" + v.Type().Field(i).Name)
		case reflect.Bool:
			v.Field(i).SetBool(true)
		}
	}
	out := directorySettings(in)
	if got, want := reflect.TypeFor[directory.Settings]().NumField(), v.NumField(); got != want {
		t.Fatalf("Settings has %d fields, config.LDAP %d", got, want)
	}
	o := reflect.ValueOf(out)
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		got := o.FieldByName(name)
		if !got.IsValid() || !got.Equal(v.Field(i)) {
			t.Errorf("field %s: got %v, want %v", name, got, v.Field(i))
		}
	}
}

// graphVerifier accepts the bearer token "alice" as alice.
type graphVerifier struct{}

func (graphVerifier) Verify(context.Context, string) (auth.Claims, error) {
	return auth.Claims{Subject: "sub-1", PreferredUsername: "alice", DisplayName: "Alice"}, nil
}

func TestGraphFacadeListsColleagueBook(t *testing.T) {
	src := colleagues.SourceFunc(func(context.Context) ([]colleagues.Person, error) {
		return []colleagues.Person{{ID: "u1", Username: "ada", DisplayName: "Ada Lovelace", Mail: "ada@example.org"}}, nil
	})
	dir := t.TempDir()
	st, err := filestore.Open(dir, filestore.WithMaxJournal(20000))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	logger := slog.New(slog.DiscardHandler)
	reg, err := principals.NewRegistry(dir, st, st.OwnerDir, logger,
		principals.WithBcryptCost(bcrypt.MinCost), principals.WithReservedOwners(colleagues.Owner))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := reg.Provision(context.Background(), "sub-1", "alice", "Alice"); err != nil {
		t.Fatal(err)
	}

	colleagueSource = src
	t.Cleanup(func() { colleagueSource = nil })
	ctx, cancel := context.WithCancel(context.Background())
	book, stop := startColleagues(ctx, colleagueConfig("ldaps://directory.invalid:636"), st, nil, logger)
	t.Cleanup(func() { cancel(); stop() })

	facade, err := newFacade(graphapi.Config{Store: st, Registry: reg, Logger: logger}, book)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(graphapi.Prefix+"/", facade)
	handler := auth.Middleware(graphVerifier{}, logger)(mux)

	want := `"displayName":"` + colleagues.DisplayName + `"`
	deadline := time.Now().Add(5 * time.Second)
	for {
		req := httptest.NewRequest(http.MethodGet, graphapi.Prefix+"/me/contactFolders", nil)
		req.Header.Set("Authorization", "Bearer alice")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET contactFolders = %d %s", rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), want) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no colleague folder after the first sync:\n%s", rec.Body)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestPurgerAllowedWhileBookIsNotActive(t *testing.T) {
	for name, mod := range map[string]func(*config.Config){
		"no URI":      func(c *config.Config) { c.LDAP.URI = "" },
		"no password": func(c *config.Config) { c.LDAP.BindPassword = "" },
		"disabled":    func(c *config.Config) { c.Colleagues.Enabled = false },
	} {
		cfg := colleagueConfig("ldaps://x")
		mod(&cfg)
		if colleaguePurger(cfg, nil).Enabled() {
			t.Errorf("%s: purger says the book is on", name)
		}
	}
	if !colleaguePurger(colleagueConfig("ldaps://x"), nil).Enabled() {
		t.Error("active book: purger says the book is off")
	}
}
