package graphapi

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// minSearchLength is the shortest $search term, in characters.
	minSearchLength = 2
	// maxSearchPage is the default and the largest $top of a search.
	maxSearchPage = 20
)

// searchTerm reads the value of $search. OData quotes it ($search="ada");
// unquoted text is accepted too. The term is lower-cased for matching.
func searchTerm(r *http.Request) (string, *apiError) {
	term := strings.TrimSpace(r.URL.Query().Get("$search"))
	if len(term) >= 2 && strings.HasPrefix(term, `"`) && strings.HasSuffix(term, `"`) {
		term = strings.TrimSpace(term[1 : len(term)-1])
	}
	if utf8.RuneCountInString(term) < minSearchLength {
		return "", badRequest("$search must have at least " + strconv.Itoa(minSearchLength) + " characters")
	}
	return strings.ToLower(term), nil
}

// matchesSearch says whether the contact's display name or any of its e-mail
// addresses contains the lower-cased term.
func matchesSearch(c contactJSON, term string) bool {
	if strings.Contains(strings.ToLower(c.DisplayName), term) {
		return true
	}
	return slices.ContainsFunc(c.EmailAddresses, func(e emailAddress) bool {
		return strings.Contains(strings.ToLower(e.Address), term)
	})
}

// searchContacts answers GET /me/contacts?$search=: the contacts of every
// folder the caller sees whose display name or e-mail address contains the
// term. A page holds 20 contacts at most.
func (a *Handler) searchContacts(w http.ResponseWriter, r *http.Request, c *call) {
	if aerr := checkOptions(r); aerr != nil {
		writeError(w, aerr)
		return
	}
	term, aerr := searchTerm(r)
	if aerr != nil {
		writeError(w, aerr)
		return
	}
	q := r.URL.Query()
	if n, err := strconv.Atoi(q.Get("$top")); err != nil || n > maxSearchPage {
		if q.Has("$top") && err != nil {
			writeError(w, badRequest("$top must be a number from 1 to "+strconv.Itoa(maxSearchPage)))
			return
		}
		q.Set("$top", strconv.Itoa(maxSearchPage))
		r.URL.RawQuery = q.Encode()
	}
	_, entries, _, err := a.myContactFolders(r.Context(), c.caller)
	if err != nil {
		a.logger.Error("could not list contact folders", "sub", c.caller.Sub, "error", err)
		writeError(w, internalError())
		return
	}
	var out []contactJSON
	for _, e := range entries {
		contacts, groups, err := a.loadContacts(r.Context(), c.caller, e)
		if err != nil {
			writeError(w, a.storeError("search contacts", c.caller, err))
			return
		}
		for _, s := range contacts {
			if v := s.view(groups); matchesSearch(v, term) {
				out = append(out, v)
			}
		}
	}
	slices.SortStableFunc(out, contactSpec.order["displayName"])
	writeList(w, r, out, contactSpec)
}
