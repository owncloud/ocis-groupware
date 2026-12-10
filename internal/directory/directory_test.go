package directory

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/go-ldap/ldap/v3"
	"github.com/google/uuid"
)

const groupDN = "cn=DisabledUsersGroup,ou=groups,o=libregraph-idm"

type fakeConn struct {
	users      []*ldap.Entry
	group      *ldap.Entry
	bindErr    error
	searchErr  error
	groupReqs  []*ldap.SearchRequest
	userReqs   []*ldap.SearchRequest
	closeCalls int
}

func (f *fakeConn) Bind(string, string) error { return f.bindErr }
func (f *fakeConn) Close() error              { f.closeCalls++; return nil }
func (f *fakeConn) SearchWithPaging(req *ldap.SearchRequest, _ uint32) (*ldap.SearchResult, error) {
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	if req.BaseDN == groupDN {
		f.groupReqs = append(f.groupReqs, req)
		if f.group == nil {
			return &ldap.SearchResult{}, nil
		}
		return &ldap.SearchResult{Entries: []*ldap.Entry{f.group}}, nil
	}
	f.userReqs = append(f.userReqs, req)
	return &ldap.SearchResult{Entries: f.users}, nil
}

func settings() Settings {
	return Settings{
		URI:                  "ldaps://localhost:9235",
		BindDN:               "uid=reva,ou=sysusers,o=libregraph-idm",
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
		DisabledUsersGroupDN: groupDN,
	}
}

func entry(dn string, attrs map[string]string) *ldap.Entry {
	m := map[string][]string{}
	for k, v := range attrs {
		m[k] = []string{v}
	}
	return ldap.NewEntry(dn, m)
}

func reader(t *testing.T, s Settings, c *fakeConn) *Reader {
	t.Helper()
	r, err := New(s, slog.New(slog.NewTextHandler(io.Discard, nil)),
		WithDialer(func(context.Context) (Conn, error) { return c, nil }))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNewRefusesLibregraphBind(t *testing.T) {
	s := settings()
	s.BindDN = "uid=libregraph,ou=sysusers,o=libregraph-idm"
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("got %v, want ErrMisconfigured", err)
	}
	s.BindDN = " UID=libregraph, ou=sysusers,o=libregraph-idm "
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("case/space variant: got %v, want ErrMisconfigured", err)
	}
}

func TestNewRequiresURI(t *testing.T) {
	s := settings()
	s.URI = ""
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("got %v, want ErrMisconfigured", err)
	}
}

func TestNewMultiInstanceNeedsInstance(t *testing.T) {
	s := settings()
	s.MultiInstance = true
	s.UserMemberAttribute = "ownCloudMemberOf"
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("empty instance id: got %v", err)
	}
	s.InstanceID = "i1"
	s.UserMemberAttribute = ""
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("empty member attribute: got %v", err)
	}
	s.UserMemberAttribute = "ownCloudMemberOf"
	if _, err := New(s, nil); err != nil {
		t.Fatalf("valid: %v", err)
	}
}

func TestUsersMapsAttributes(t *testing.T) {
	c := &fakeConn{users: []*ldap.Entry{entry("uid=ada", map[string]string{
		"owncloudUUID": "u1", "uid": "ada", "displayName": "Ada Lovelace", "mail": "ada@x",
	})}}
	got, err := reader(t, settings(), c).Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []User{{"u1", "ada", "Ada Lovelace", "ada@x"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if c.closeCalls != 1 {
		t.Fatalf("connection closed %d times", c.closeCalls)
	}
	req := c.userReqs[0]
	if req.BaseDN != "ou=users,o=libregraph-idm" || req.Scope != ldap.ScopeWholeSubtree {
		t.Fatalf("unexpected request %+v", req)
	}
	if req.Filter != "(&(objectClass=inetOrgPerson))" {
		t.Fatalf("filter %q", req.Filter)
	}
}

func TestUsersOctetStringID(t *testing.T) {
	id := uuid.New()
	e := ldap.NewEntry("uid=ada", nil)
	e.Attributes = []*ldap.EntryAttribute{
		{Name: "owncloudUUID", Values: []string{string(id[:])}, ByteValues: [][]byte{id[:]}},
		{Name: "uid", Values: []string{"ada"}, ByteValues: [][]byte{[]byte("ada")}},
	}
	s := settings()
	s.UserIDIsOctetString = true
	got, err := reader(t, s, &fakeConn{users: []*ldap.Entry{e}}).Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != id.String() {
		t.Fatalf("got %+v, want id %s", got, id)
	}
}

func TestUsersOctetStringBadLengthSkipped(t *testing.T) {
	e := ldap.NewEntry("uid=ada", nil)
	e.Attributes = []*ldap.EntryAttribute{
		{Name: "owncloudUUID", ByteValues: [][]byte{{1, 2, 3}}, Values: []string{"\x01\x02\x03"}},
		{Name: "uid", Values: []string{"ada"}, ByteValues: [][]byte{[]byte("ada")}},
	}
	s := settings()
	s.UserIDIsOctetString = true
	got, err := reader(t, s, &fakeConn{users: []*ldap.Entry{e}}).Users(context.Background())
	if err != nil || len(got) != 0 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestUsersSkipsDisabledByAttribute(t *testing.T) {
	c := &fakeConn{users: []*ldap.Entry{
		entry("uid=off", map[string]string{"owncloudUUID": "1", "uid": "off", "ownCloudUserEnabled": "FALSE"}),
		entry("uid=on", map[string]string{"owncloudUUID": "2", "uid": "on", "ownCloudUserEnabled": "TRUE"}),
		entry("uid=none", map[string]string{"owncloudUUID": "3", "uid": "none"}),
	}}
	got, err := reader(t, settings(), c).Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ids := idsOf(got); !reflect.DeepEqual(ids, []string{"2", "3"}) {
		t.Fatalf("got %v", ids)
	}
}

func TestUsersSkipsDisabledByGroup(t *testing.T) {
	g := ldap.NewEntry(groupDN, map[string][]string{"member": {"uid=off,ou=users,o=libregraph-idm"}})
	c := &fakeConn{group: g, users: []*ldap.Entry{
		entry("uid=off,ou=users,o=libregraph-idm", map[string]string{"owncloudUUID": "1", "uid": "off"}),
		entry("uid=on,ou=users,o=libregraph-idm", map[string]string{"owncloudUUID": "2", "uid": "on", "ownCloudUserEnabled": "false"}),
	}}
	s := settings()
	s.DisableUserMechanism = "group"
	got, err := reader(t, s, c).Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ids := idsOf(got); !reflect.DeepEqual(ids, []string{"2"}) {
		t.Fatalf("got %v", ids)
	}
	if len(c.groupReqs) != 1 || c.groupReqs[0].Scope != ldap.ScopeBaseObject {
		t.Fatalf("group requests: %+v", c.groupReqs)
	}
}

func TestUsersDisableMechanismNone(t *testing.T) {
	c := &fakeConn{users: []*ldap.Entry{
		entry("uid=off", map[string]string{"owncloudUUID": "1", "uid": "off", "ownCloudUserEnabled": "false"}),
	}}
	s := settings()
	s.DisableUserMechanism = "none"
	got, err := reader(t, s, c).Users(context.Background())
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
}

func TestUsersSkipsNonMembers(t *testing.T) {
	c := &fakeConn{users: []*ldap.Entry{
		entry("uid=g", map[string]string{"owncloudUUID": "1", "uid": "g", "ownCloudUserType": "Guest"}),
		entry("uid=f", map[string]string{"owncloudUUID": "2", "uid": "f", "ownCloudUserType": "Federated"}),
		entry("uid=m", map[string]string{"owncloudUUID": "3", "uid": "m", "ownCloudUserType": "Member"}),
		entry("uid=n", map[string]string{"owncloudUUID": "4", "uid": "n"}),
	}}
	got, err := reader(t, settings(), c).Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ids := idsOf(got); !reflect.DeepEqual(ids, []string{"3", "4"}) {
		t.Fatalf("got %v", ids)
	}
}

func TestUsersSkipsMissingIDOrUsername(t *testing.T) {
	c := &fakeConn{users: []*ldap.Entry{
		entry("uid=a", map[string]string{"uid": "a"}),
		entry("uid=b", map[string]string{"owncloudUUID": "2"}),
		entry("uid=c", map[string]string{"owncloudUUID": "3", "uid": "c"}),
	}}
	got, err := reader(t, settings(), c).Users(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []User{{ID: "3", Username: "c"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestUsersPropagatesErrors(t *testing.T) {
	boom := errors.New("boom")
	for name, c := range map[string]*fakeConn{
		"search": {searchErr: boom},
		"bind":   {bindErr: boom},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := reader(t, settings(), c).Users(context.Background())
			if !errors.Is(err, boom) {
				t.Fatalf("got %v, want wrapped boom", err)
			}
			if c.closeCalls != 1 {
				t.Fatalf("connection closed %d times", c.closeCalls)
			}
		})
	}
}

func TestUsersDialError(t *testing.T) {
	boom := errors.New("tls failure")
	r, err := New(settings(), nil, WithDialer(func(context.Context) (Conn, error) { return nil, boom }))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Users(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}

func idsOf(us []User) []string {
	ids := make([]string, 0, len(us))
	for _, u := range us {
		ids = append(ids, u.ID)
	}
	return ids
}

func TestNewValidatesDisableMechanism(t *testing.T) {
	s := settings()
	s.DisableUserMechanism = "bogus"
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("bogus: got %v", err)
	}
	s.DisableUserMechanism = "group"
	s.DisabledUsersGroupDN = ""
	if _, err := New(s, nil); !errors.Is(err, ErrMisconfigured) {
		t.Fatalf("group without DN: got %v", err)
	}
	for _, m := range []string{"none", "attribute", "group"} {
		s.DisableUserMechanism, s.DisabledUsersGroupDN = m, groupDN
		if _, err := New(s, nil); err != nil {
			t.Fatalf("%s: %v", m, err)
		}
	}
}

type blockingConn struct {
	fakeConn
	once    sync.Once
	closed  chan struct{}
	started chan struct{}
}

func (b *blockingConn) Close() error { b.once.Do(func() { close(b.closed) }); return nil }
func (b *blockingConn) SearchWithPaging(*ldap.SearchRequest, uint32) (*ldap.SearchResult, error) {
	close(b.started)
	<-b.closed
	return nil, errors.New("connection closed")
}

func TestUsersCancelledContextReturnsPromptly(t *testing.T) {
	c := &blockingConn{closed: make(chan struct{}), started: make(chan struct{})}
	r, err := New(settings(), nil, WithDialer(func(context.Context) (Conn, error) { return c, nil }))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	res := make(chan error, 1)
	go func() { _, err := r.Users(ctx); res <- err }()
	<-c.started
	cancel()
	select {
	case err := <-res:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Users did not return after cancel")
	}
}
