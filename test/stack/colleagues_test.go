//go:build stack

package stack

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-vcard"
	"github.com/emersion/go-webdav/carddav"
)

// colleagueWait bounds how long a test waits for the colleague sync. The
// compose stack sets GROUPWARE_COLLEAGUES_SYNC_INTERVAL=1m, so a change in the
// directory shows within about a minute; the rest is margin for a slow start.
const colleagueWait = 3 * time.Minute

const colleagueBook = "/dav/addressbooks/" + goUser + "/shared-colleagues/"

// adminJSON calls oCIS as the admin with a bearer token and returns the status
// and the body.
func adminJSON(t *testing.T, token, method, path, body string) (int, string) {
	t.Helper()
	headers := map[string]string{"Authorization": "Bearer " + token}
	var rd *strings.Reader
	if body != "" {
		headers["Content-Type"] = "application/json"
		rd = strings.NewReader(body)
	}
	if rd == nil {
		status, _, text := do(t, ctxTimeout(t), method, path, headers, nil)
		return status, text
	}
	status, _, text := do(t, ctxTimeout(t), method, path, headers, rd)
	return status, text
}

// notFound reports whether err is a 404 from the server. The book does not
// exist until the first sync that reaches the directory has finished, which on
// a freshly started stack can be a whole interval after the first attempt.
func notFound(err error) bool {
	// go-webdav's HTTP error type is internal; its text starts with the status.
	return err != nil && strings.Contains(err.Error(), "404 Not Found")
}

// syncColleagues runs a sync-collection on the colleague book as the account.
func syncColleagues(ctx context.Context, c *carddav.Client, token string) (*carddav.SyncResponse, error) {
	return c.SyncCollection(ctx, colleagueBook, &carddav.SyncQuery{
		DataRequest: carddav.AddressDataRequest{AllProp: true},
		SyncToken:   token,
	})
}

// TestColleagueBookFollowsIDM creates a user in oCIS, waits for the card to
// show in the colleague book of another user, then disables the user and waits
// for the card to be reported deleted.
func TestColleagueBookFollowsIDM(t *testing.T) {
	needsReport(t)
	admin := signIn(t, "admin", env("STACK_ADMIN_PASSWORD", "admin"))
	viewer := signInWithAppPassword(t, goUser, goPassword)
	c := cardClient(t, viewer.basic())

	suffix := strings.ToLower(randomString(t))[:8]
	username := "colleague-" + strings.NewReplacer("_", "", "-", "").Replace(suffix)
	display := "Colleague " + suffix
	create, err := json.Marshal(map[string]any{
		"onPremisesSamAccountName": username,
		"displayName":              display,
		"mail":                     username + "@example.org",
		"passwordProfile":          map[string]string{"password": "Colleague-" + randomString(t)},
	})
	if err != nil {
		t.Fatal(err)
	}
	status, text := adminJSON(t, admin, http.MethodPost, "/graph/v1.0/users", string(create))
	if status != http.StatusCreated {
		t.Fatalf("creating the user: %d: %s", status, text)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(text), &created); err != nil || created.ID == "" {
		t.Fatalf("creating the user: no id in %s (%v)", text, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		headers := map[string]string{"Authorization": "Bearer " + admin}
		if status, _, body := do(t, ctx, http.MethodDelete, "/graph/v1.0/users/"+created.ID, headers, nil); status >= 300 {
			t.Logf("deleting user %s: %d: %s", created.ID, status, body)
		}
	})
	cardPath := colleagueBook + created.ID + ".vcf"

	// The card appears after the next sync.
	ctx, cancel := context.WithTimeout(t.Context(), colleagueWait)
	defer cancel()
	var token string
	for {
		res, err := syncColleagues(ctx, c, "")
		if err != nil && !notFound(err) {
			t.Fatalf("sync-collection on %s: %v", colleagueBook, err)
		}
		if err == nil && slices.ContainsFunc(res.Updated, func(o carddav.AddressObject) bool { return o.Path == cardPath }) {
			// The client's sync-collection does not decode address data, so
			// read the card itself.
			obj, err := c.GetAddressObject(ctx, cardPath)
			if err != nil {
				t.Fatalf("GET %s: %v", cardPath, err)
			}
			card := obj.Card
			if got := card.PreferredValue(vcard.FieldUID); got != created.ID {
				t.Errorf("card UID = %q, want %q", got, created.ID)
			}
			if got := card.PreferredValue(vcard.FieldFormattedName); got != display {
				t.Errorf("card name = %q, want %q", got, display)
			}
			token = res.SyncToken
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("no card %s in the colleague book after %s", cardPath, colleagueWait)
		case <-time.After(5 * time.Second):
		}
	}

	// Disabling the user takes the card out of the book.
	ctx, cancel = context.WithTimeout(t.Context(), colleagueWait)
	defer cancel()
	status, text = adminJSON(t, admin, http.MethodPatch, "/graph/v1.0/users/"+created.ID, `{"accountEnabled":false}`)
	if status >= 300 {
		t.Fatalf("disabling the user: %d: %s", status, text)
	}
	for {
		res, err := syncColleagues(ctx, c, token)
		if err != nil {
			t.Fatalf("delta sync-collection on %s: %v", colleagueBook, err)
		}
		if slices.Contains(res.Deleted, cardPath) {
			return
		}
		if len(res.Updated) > 0 || len(res.Deleted) > 0 {
			token = res.SyncToken
		}
		select {
		case <-ctx.Done():
			t.Fatalf("card %s not reported deleted after %s", cardPath, colleagueWait)
		case <-time.After(5 * time.Second):
		}
	}
}

// TestColleagueBookReadOnly checks that a client cannot write to the book.
func TestColleagueBookReadOnly(t *testing.T) {
	needsReport(t)
	a := signInWithAppPassword(t, goUser, goPassword)
	body := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:stack-intruder\r\nFN:Intruder\r\nN:Intruder;;;;\r\nEND:VCARD\r\n"
	headers := basicHeader(a.user, a.appPassword)
	headers["Content-Type"] = "text/vcard"
	// Wait for the first sync to create the book: until then the target is a 404.
	ctx, cancel := context.WithTimeout(t.Context(), colleagueWait)
	defer cancel()
	var status int
	var text string
	for {
		status, _, text = do(t, ctx, http.MethodPut, colleagueBook+"intruder.vcf", headers, strings.NewReader(body))
		if status != http.StatusNotFound {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("the colleague book did not exist after %s", colleagueWait)
		case <-time.After(5 * time.Second):
		}
	}
	if status != http.StatusForbidden {
		t.Errorf("PUT into the colleague book = %d, want 403: %s", status, text)
	}
}
