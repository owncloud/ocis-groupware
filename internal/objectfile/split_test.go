package objectfile

import (
	"strings"
	"testing"
)

const event = "BEGIN:VEVENT\r\nDTSTAMP:20260101T000000Z\r\nDTSTART:20260102T100000Z\r\nSUMMARY:S\r\n"

func cal(body string) []byte {
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//t//EN\r\n" + body + "END:VCALENDAR\r\n")
}

func TestSplitCalendarKeepsUIDsAndGivesMissingOnes(t *testing.T) {
	data := cal(event + "UID:a\r\nEND:VEVENT\r\n" + event + "END:VEVENT\r\n")
	items, err := SplitCalendar(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	if items[0].UID != "a" || items[0].Err != "" || len(items[0].Data) == 0 {
		t.Fatalf("first item: %+v", items[0])
	}
	if items[1].UID == "" || items[1].Err != "" || !strings.Contains(string(items[1].Data), "UID:"+items[1].UID) {
		t.Fatalf("second item did not get a UID: %+v", items[1])
	}
}

func TestSplitCalendarFailsAnItemTheCalendarCannotStore(t *testing.T) {
	data := cal("BEGIN:VTODO\r\nUID:t\r\nDTSTAMP:20260101T000000Z\r\nEND:VTODO\r\n" + event + "UID:a\r\nEND:VEVENT\r\n")
	items, err := SplitCalendar(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	if !strings.HasPrefix(items[0].Err, "not an event the calendar can store: ") || items[0].UID != "t" || items[0].Data != nil {
		t.Fatalf("task item: %+v", items[0])
	}
	if items[1].Err != "" {
		t.Fatalf("event item: %+v", items[1])
	}
}

func TestSplitCalendarRejectsGarbage(t *testing.T) {
	if _, err := SplitCalendar([]byte("not a calendar")); err == nil {
		t.Fatal("want an error")
	}
}

func TestSplitCardsGivesMissingUIDAndFailsBrokenCards(t *testing.T) {
	data := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:x\r\nFN:X\r\nN:X;;;;\r\nEND:VCARD\r\n" +
		"BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Y\r\nN:Y;;;;\r\nEND:VCARD\r\n" +
		"BEGIN:VCARD\r\nVERSION:9.9\r\nUID:z\r\nFN:Z\r\nEND:VCARD\r\n"
	items, err := SplitCards([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("got %d items, want 3", len(items))
	}
	if items[0].UID != "x" || items[0].Err != "" {
		t.Fatalf("first: %+v", items[0])
	}
	if items[1].UID == "" || items[1].Err != "" || !strings.Contains(string(items[1].Data), "UID:"+items[1].UID+"\r\nEND:VCARD") {
		t.Fatalf("second did not get a UID: %+v", items[1])
	}
	if !strings.HasPrefix(items[2].Err, "not a valid card: ") {
		t.Fatalf("third: %+v", items[2])
	}
}

func TestSplitCalendarMarksTasksUnsupported(t *testing.T) {
	todo := "BEGIN:VTODO\r\nDTSTAMP:20260101T000000Z\r\nUID:t\r\nSUMMARY:T\r\nEND:VTODO\r\n"
	items, err := SplitCalendar(cal(event + "UID:a\r\nEND:VEVENT\r\n" + todo))
	if err != nil {
		t.Fatalf("SplitCalendar: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	if items[0].Unsupported || items[0].Err != "" {
		t.Errorf("event item = %+v, want stored", items[0])
	}
	if !items[1].Unsupported || items[1].Err == "" || items[1].UID != "t" {
		t.Errorf("task item = %+v, want unsupported with an error and UID t", items[1])
	}
}

func TestNameUsesUIDOrItsHash(t *testing.T) {
	if got := Name("abc-1", ".ics"); got != "abc-1.ics" {
		t.Errorf("Name(abc-1) = %q", got)
	}
	for _, uid := range []string{"a/b", ".hidden", ""} {
		got := Name(uid, ".vcf")
		if !strings.HasSuffix(got, ".vcf") || strings.ContainsAny(got, "/") || strings.HasPrefix(got, ".") || len(got) != 32+4 {
			t.Errorf("Name(%q) = %q, want a hash name", uid, got)
		}
	}
	if Name("a/b", ".ics") == Name("a/c", ".ics") {
		t.Error("different UIDs got the same hash name")
	}
}

func TestStableUIDsAreDerivedFromTheContent(t *testing.T) {
	data := cal(event + "END:VEVENT\r\n")
	a, err := SplitCalendar(data, StableUIDs())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := SplitCalendar(data, StableUIDs())
	if a[0].UID == "" || a[0].UID != b[0].UID || string(a[0].Data) != string(b[0].Data) {
		t.Errorf("stable UIDs differ: %q, %q", a[0].UID, b[0].UID)
	}
	random, _ := SplitCalendar(data)
	if random[0].UID == a[0].UID {
		t.Error("the default split gave the stable UID")
	}

	card := []byte("BEGIN:VCARD\r\nVERSION:3.0\r\nFN:X\r\nEND:VCARD\r\n")
	c1, _ := SplitCards(card, StableUIDs())
	c2, _ := SplitCards(card, StableUIDs())
	if c1[0].UID == "" || c1[0].UID != c2[0].UID {
		t.Errorf("stable card UIDs differ: %q, %q", c1[0].UID, c2[0].UID)
	}
	other, _ := SplitCards([]byte("BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Y\r\nEND:VCARD\r\n"), StableUIDs())
	if other[0].UID == c1[0].UID {
		t.Error("different cards got the same UID")
	}
	if len(c1[0].UID) != 36 || strings.Count(c1[0].UID, "-") != 4 {
		t.Errorf("UID %q is not in the 8-4-4-4-12 form", c1[0].UID)
	}
}

func TestHashNameIgnoresTheUIDAsName(t *testing.T) {
	if got := HashName("x", ".vcf"); got == "x.vcf" || len(got) != 36 {
		t.Errorf("HashName(x) = %q", got)
	}
	if HashName("a/b", ".ics") != Name("a/b", ".ics") {
		t.Error("HashName differs from Name's fallback")
	}
}
