package colleagues

import (
	"strings"
	"unicode/utf8"
)

// Person is one directory user.
type Person struct {
	ID          string
	Username    string
	DisplayName string
	Mail        string
}

// ObjectName is the name of the person's card in the book.
func ObjectName(id string) string { return id + ".vcf" }

// Card builds the vCard 3.0 of p. Equal input gives equal bytes. The mail
// address is left out when withEmail is false or p has none.
func Card(p Person, withEmail bool) []byte {
	var b strings.Builder
	line := func(s string) { fold(&b, s) }
	line("BEGIN:VCARD")
	line("VERSION:3.0")
	line("UID:" + escape(p.ID))
	line("FN:" + escape(p.DisplayName))
	line("N:" + escape(p.DisplayName) + ";;;;")
	if withEmail && p.Mail != "" {
		line("EMAIL;TYPE=INTERNET:" + escape(p.Mail))
	}
	if p.Username != "" {
		line("X-OCIS-USERNAME:" + escape(p.Username))
	}
	line("END:VCARD")
	return []byte(b.String())
}

// escape escapes a text value per RFC 2426 section 5: backslash, comma and
// semicolon get a backslash, a newline becomes \n, and a carriage return is
// dropped. Other control characters are dropped too, as they cannot be
// written on a content line.
func escape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\\', r == ',', r == ';':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f || r == utf8.RuneError:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// fold writes one content line, folded at 75 octets without splitting a rune,
// and ends it with CRLF.
func fold(b *strings.Builder, s string) {
	const limit = 75
	n := 0 // octets on the current physical line
	for _, r := range s {
		w := utf8.RuneLen(r)
		if n+w > limit {
			b.WriteString("\r\n ")
			n = 1
		}
		b.WriteRune(r)
		n += w
	}
	b.WriteString("\r\n")
}
