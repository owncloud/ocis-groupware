package stack

import (
	"fmt"
	"net/url"
)

// bulkEventStart is the start of the n-th test event, a UTC time in the format
// utcEvent takes. Each n gives its own hour, from 08:00 on.
func bulkEventStart(n int) string {
	return fmt.Sprintf("20261201T%02d0000Z", 8+n)
}

// bulkPaths returns the address of a collection twice: percent-encoded, for
// raw HTTP requests, and as plain text, for the go-webdav clients, which
// encode a path themselves. kind is "calendars" or "addressbooks".
func bulkPaths(kind, user, name string) (escaped, plain string) {
	return "/dav/" + kind + "/" + url.PathEscape(user) + "/" + url.PathEscape(name) + "/",
		"/dav/" + kind + "/" + user + "/" + name + "/"
}
