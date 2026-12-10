package graphapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/LukasHirt/groupkit/store"

	"github.com/owncloud/ocis-groupware/internal/colleagues"
)

// hidingBook hides the cards of the listed people.
type hidingBook struct {
	ColleagueBook
	hide map[string]bool
}

func (h hidingBook) ListObjects(ctx context.Context, caller string, opts store.ListOptions) ([]store.Object, error) {
	objs, err := h.ColleagueBook.ListObjects(ctx, caller, opts)
	var out []store.Object
	for _, o := range objs {
		if !h.hide[strings.TrimSuffix(o.Name, ".vcf")] {
			out = append(out, o)
		}
	}
	return out, err
}

func (h hidingBook) GetObject(ctx context.Context, caller, name string) (store.Object, error) {
	if h.hide[strings.TrimSuffix(name, ".vcf")] {
		return store.Object{}, store.ErrNotFound
	}
	return h.ColleagueBook.GetObject(ctx, caller, name)
}

// colleagueFixture serves a facade over a store that holds a colleague book
// with the given people (id -> "Display Name|mail").
func colleagueFixture(t *testing.T, people map[string]string, wrap func(ColleagueBook) ColleagueBook) *fixture {
	t.Helper()
	f := newFixture(t, func(cfg *Config) {
		ref := store.CollectionRef{Owner: colleagues.Owner, Kind: store.KindAddressBook, Name: colleagues.CollectionName}
		if _, err := cfg.Store.CreateCollection(context.Background(), ref, store.Props{DisplayName: "stored"}); err != nil {
			t.Fatal(err)
		}
		for id, p := range people {
			name, mail, _ := strings.Cut(p, "|")
			card := fmt.Sprintf("BEGIN:VCARD\r\nVERSION:3.0\r\nUID:%s\r\nFN:%s\r\nEMAIL:%s\r\nEND:VCARD\r\n", id, name, mail)
			if _, err := cfg.Store.PutObject(context.Background(), ref, id+".vcf", []byte(card), store.PutOptions{}); err != nil {
				t.Fatal(err)
			}
		}
		var b ColleagueBook = colleagues.NewBook(cfg.Store, true)
		if wrap != nil {
			b = wrap(b)
		}
		cfg.Colleagues = b
	})
	return f
}

func colleagueFolder(t *testing.T, f *fixture, token string) contactFolderBody {
	t.Helper()
	rec := f.do(http.MethodGet, "/graph/v1.0/me/contactFolders", token, "")
	for _, b := range decodeBody[contactFolderList](t, rec).Value {
		if b.DisplayName == colleagues.DisplayName {
			return b
		}
	}
	t.Fatalf("no colleague folder in %s", rec.Body.String())
	return contactFolderBody{}
}

var twoPeople = map[string]string{"u1": "Ada Lovelace|lovelace@example.org", "u2": "Alan Turing|turing@example.org"}

func TestColleagueFolderListed(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	b := colleagueFolder(t, f, "einstein")
	if b.CanEdit || b.CanShare || b.IsDefault {
		t.Errorf("folder = %+v, want read-only and not default", b)
	}
	own := decodeBody[contactFolderList](t, f.do(http.MethodGet, "/graph/v1.0/me/contactFolders", "einstein", "")).Value
	if len(own) != 2 || !own[0].IsDefault || own[0].DisplayName == colleagues.DisplayName {
		t.Errorf("folders = %+v, want the own default first", own)
	}
	if rec := f.do(http.MethodGet, "/graph/v1.0/me/contactFolders/"+b.ID, "einstein", ""); rec.Code != http.StatusOK {
		t.Errorf("GET folder: %d", rec.Code)
	}
}

func TestColleagueFolderAbsentWithoutBook(t *testing.T) {
	f := newFixture(t)
	for _, b := range decodeBody[contactFolderList](t, f.do(http.MethodGet, "/graph/v1.0/me/contactFolders", "einstein", "")).Value {
		if b.DisplayName == colleagues.DisplayName {
			t.Fatal("colleague folder without a book")
		}
	}
}

func TestColleagueContactsListed(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	b := colleagueFolder(t, f, "einstein")
	rec := f.do(http.MethodGet, "/graph/v1.0/me/contactFolders/"+b.ID+"/contacts", "einstein", "")
	list := decodeBody[contactList](t, rec).Value
	if rec.Code != http.StatusOK || len(list) != 2 || list[0].DisplayName != "Ada Lovelace" || list[0].ParentFolderID != b.ID {
		t.Fatalf("contacts: %d %s", rec.Code, rec.Body.String())
	}
	rec = f.do(http.MethodGet, "/graph/v1.0/me/contacts/"+list[0].ID, "einstein", "")
	if rec.Code != http.StatusOK {
		t.Errorf("GET contact: %d %s", rec.Code, rec.Body.String())
	}
}

func TestColleagueContactWriteForbidden(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	b := colleagueFolder(t, f, "einstein")
	base := "/graph/v1.0/me/contactFolders/" + b.ID
	id := EventID(mustParse(t, b.ID), "u1.vcf")
	for _, tc := range []struct{ method, target, body string }{
		{http.MethodPost, base + "/contacts", `{"displayName":"X"}`},
		{http.MethodPatch, base + "/contacts/" + id, `{"jobTitle":"X"}`},
		{http.MethodDelete, base + "/contacts/" + id, ""},
		{http.MethodPatch, base, `{"displayName":"Mine"}`},
		{http.MethodDelete, base, ""},
	} {
		if rec := f.do(tc.method, tc.target, "einstein", tc.body); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s = %d, want 403", tc.method, tc.target, rec.Code)
		}
	}
}

func mustParse(t *testing.T, id string) string {
	t.Helper()
	c, err := ParseCalendarID(id)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func searchURL(term string, extra string) string {
	return "/graph/v1.0/me/contacts?$search=" + url.QueryEscape(term) + extra
}

func TestContactSearchAcrossFolders(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	ref, _ := einsteinBook(t, f)
	putCard(t, f, ref, "own.vcf", "BEGIN:VCARD\nVERSION:3.0\nUID:own\nFN:Ada Own\nEND:VCARD\n")
	rec := f.do(http.MethodGet, searchURL(`"ada"`, ""), "einstein", "")
	list := decodeBody[contactList](t, rec).Value
	if rec.Code != http.StatusOK || len(list) != 2 {
		t.Fatalf("search ada: %d %s", rec.Code, rec.Body.String())
	}
	if list[0].DisplayName != "Ada Lovelace" && list[1].DisplayName != "Ada Lovelace" {
		t.Errorf("results = %+v", list)
	}
	// Unquoted and mixed case work too.
	if l := decodeBody[contactList](t, f.do(http.MethodGet, searchURL("ADA", ""), "einstein", "")).Value; len(l) != 2 {
		t.Errorf("unquoted: %d results", len(l))
	}
	rec = f.do(http.MethodGet, searchURL(`"lovelace@"`, ""), "einstein", "")
	list = decodeBody[contactList](t, rec).Value
	if len(list) != 1 || list[0].DisplayName != "Ada Lovelace" {
		t.Errorf("by mail: %s", rec.Body.String())
	}
}

func TestContactSearchTop(t *testing.T) {
	people := map[string]string{}
	for i := range 30 {
		people[fmt.Sprintf("u%02d", i)] = fmt.Sprintf("Person %02d|p%02d@example.org", i, i)
	}
	f := colleagueFixture(t, people, nil)
	for _, tc := range []struct {
		extra string
		want  int
	}{{"", 20}, {"&$top=5", 5}, {"&$top=50", 20}} {
		rec := f.do(http.MethodGet, searchURL(`"person"`, tc.extra), "einstein", "")
		if got := len(decodeBody[contactList](t, rec).Value); rec.Code != 200 || got != tc.want {
			t.Errorf("%q: %d results (status %d), want %d", tc.extra, got, rec.Code, tc.want)
		}
	}
}

func TestContactSearchTooShort(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	for _, term := range []string{`"a"`, "a", `""`, ` `} {
		if rec := f.do(http.MethodGet, searchURL(term, ""), "einstein", ""); rec.Code != http.StatusBadRequest {
			t.Errorf("$search=%s: %d, want 400", term, rec.Code)
		}
	}
}

func TestContactSearchUsesVisible(t *testing.T) {
	f := colleagueFixture(t, twoPeople, func(b ColleagueBook) ColleagueBook {
		return hidingBook{ColleagueBook: b, hide: map[string]bool{"u1": true}}
	})
	rec := f.do(http.MethodGet, searchURL(`"example.org"`, ""), "einstein", "")
	list := decodeBody[contactList](t, rec).Value
	if len(list) != 1 || list[0].DisplayName != "Alan Turing" {
		t.Fatalf("results = %s", rec.Body.String())
	}
	b := colleagueFolder(t, f, "einstein")
	if l := decodeBody[contactList](t, f.do(http.MethodGet, "/graph/v1.0/me/contactFolders/"+b.ID+"/contacts", "einstein", "")).Value; len(l) != 1 {
		t.Errorf("folder list shows %d, want 1", len(l))
	}
	if rec := f.do(http.MethodGet, "/graph/v1.0/me/contacts/"+EventID(mustParse(t, b.ID), "u1.vcf"), "einstein", ""); rec.Code != http.StatusNotFound {
		t.Errorf("hidden contact: %d, want 404", rec.Code)
	}
}

func TestSearchStaysUnsupportedElsewhere(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	b := colleagueFolder(t, f, "einstein")
	for _, target := range []string{
		"/graph/v1.0/me/contactFolders/" + b.ID + "/contacts?$search=ada",
		"/graph/v1.0/me/contactFolders?$search=ada",
		"/graph/v1.0/me/events?$search=ada",
	} {
		if rec := f.do(http.MethodGet, target, "einstein", ""); rec.Code != http.StatusNotImplemented {
			t.Errorf("%s = %d, want 501", target, rec.Code)
		}
	}
}

func TestColleagueExportGoesThroughTheBook(t *testing.T) {
	f := colleagueFixture(t, twoPeople, func(b ColleagueBook) ColleagueBook {
		return hidingBook{ColleagueBook: b, hide: map[string]bool{"u1": true}}
	})
	b := colleagueFolder(t, f, "einstein")
	rec := f.do(http.MethodGet, "/groupware/v1/addressbooks/"+b.ID+"/export", "einstein", "")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "Alan Turing") || strings.Contains(body, "Ada Lovelace") {
		t.Fatalf("export: %d %s", rec.Code, body)
	}
}

func TestColleagueFolderIDNeverExportsAnOwnCollection(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	// Make einstein's principal exist, then give him a collection with the presented name.
	einsteinBook(t, f)
	ref := store.CollectionRef{Owner: "sub-einstein", Kind: store.KindAddressBook, Name: colleagues.PresentedName}
	if _, err := f.st.CreateCollection(context.Background(), ref, store.Props{DisplayName: "Mine"}); err != nil {
		t.Fatal(err)
	}
	putCard(t, f, ref, "own.vcf", "BEGIN:VCARD\nVERSION:3.0\nUID:own\nFN:Own Secret\nEND:VCARD\n")
	b := colleagueFolder(t, f, "einstein")
	rec := f.do(http.MethodGet, "/groupware/v1/addressbooks/"+b.ID+"/export", "einstein", "")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || strings.Contains(body, "Own Secret") || !strings.Contains(body, "Ada Lovelace") {
		t.Fatalf("export: %d %s", rec.Code, body)
	}
}

func TestColleagueImportRefused(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	b := colleagueFolder(t, f, "einstein")
	rec := f.do(http.MethodPost, "/groupware/v1/addressbooks/"+b.ID+"/import", "einstein", "BEGIN:VCARD\nVERSION:3.0\nUID:x\nFN:X\nEND:VCARD\n")
	if rec.Code != http.StatusForbidden {
		t.Errorf("import: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := f.h.storeItems(context.Background(), ContactFolderEntry{colleague: true}, store.KindAddressBook, nil); err == nil {
		t.Error("storeItems wrote through a colleague entry")
	}
}

func TestOnlyTheColleagueFolderCarriesTheMarker(t *testing.T) {
	f := colleagueFixture(t, twoPeople, nil)
	rec := f.do(http.MethodGet, "/graph/v1.0/me/contactFolders", "einstein", "")
	var raw struct {
		Value []map[string]any `json:"value"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Value) != 2 {
		t.Fatalf("folders = %s", rec.Body.String())
	}
	for _, folder := range raw.Value {
		marker, has := folder["groupware.isColleagues"]
		if folder["displayName"] == colleagues.DisplayName {
			if marker != true {
				t.Errorf("colleague folder marker = %v", marker)
			}
		} else if has {
			t.Errorf("own folder carries the marker: %v", folder)
		}
	}
	if !colleagueFolder(t, f, "einstein").IsColleagues {
		t.Error("the single folder lookup lacks the marker")
	}
}

// countingBook counts the lists of the book.
type countingBook struct {
	ColleagueBook
	lists *int
}

func (c countingBook) ListObjects(ctx context.Context, caller string, opts store.ListOptions) ([]store.Object, error) {
	*c.lists++
	return c.ColleagueBook.ListObjects(ctx, caller, opts)
}

func TestColleagueContactGetDoesNotListTheBook(t *testing.T) {
	lists := 0
	f := colleagueFixture(t, twoPeople, func(b ColleagueBook) ColleagueBook { return countingBook{b, &lists} })
	b := colleagueFolder(t, f, "einstein")
	id := EventID(mustParse(t, b.ID), "u1.vcf")
	rec := f.do(http.MethodGet, "/graph/v1.0/me/contacts/"+id, "einstein", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET contact: %d %s", rec.Code, rec.Body.String())
	}
	if lists != 0 {
		t.Errorf("the book was listed %d times for one contact", lists)
	}
}
