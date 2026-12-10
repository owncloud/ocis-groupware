package stack

import (
	"net/url"
	"testing"
	"time"
)

func TestBulkEventStartParses(t *testing.T) {
	for n := 0; n < 5; n++ {
		s := bulkEventStart(n)
		got, err := time.Parse("20060102T150405Z", s)
		if err != nil {
			t.Fatalf("bulkEventStart(%d) = %q: %v", n, s, err)
		}
		if got.Hour() != 8+n {
			t.Errorf("bulkEventStart(%d) = %q, hour %d", n, s, got.Hour())
		}
	}
}

func TestBulkPathsEncodeOnce(t *testing.T) {
	escaped, plain := bulkPaths("addressbooks", "u1", "Kollegen & Kolleginnen ☕/x")
	if plain != "/dav/addressbooks/u1/Kollegen & Kolleginnen ☕/x/" {
		t.Errorf("plain = %q", plain)
	}
	u, err := url.PathUnescape(escaped)
	if err != nil || u != plain && u != "/dav/addressbooks/u1/Kollegen & Kolleginnen ☕%2Fx/" {
		t.Errorf("escaped = %q does not decode once to the name (%q, %v)", escaped, u, err)
	}
	for _, c := range escaped {
		if c > 127 || c == ' ' {
			t.Errorf("escaped path %q holds %q", escaped, c)
		}
	}
}
