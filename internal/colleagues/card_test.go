package colleagues

import (
	"bytes"
	"testing"

	"github.com/LukasHirt/groupkit/vcard"
)

func parse(t *testing.T, b []byte) *vcard.Card {
	t.Helper()
	c, err := vcard.Parse(b)
	if err != nil {
		t.Fatalf("parse %q: %v", b, err)
	}
	return c
}

func TestCardFields(t *testing.T) {
	c := parse(t, Card(Person{"u1", "ada", "Ada Lovelace", "ada@x"}, true))
	if c.Version != "3.0" || c.UID() != "u1" {
		t.Fatalf("version %q uid %q", c.Version, c.UID())
	}
	if got := c.Find("FN"); len(got) != 1 || got[0].Text() != "Ada Lovelace" {
		t.Fatalf("FN %v", got)
	}
	n := c.Find("N")
	if len(n) != 1 || n[0].Raw != "Ada Lovelace;;;;" {
		t.Fatalf("N %v", n)
	}
	e := c.Find("EMAIL")
	if len(e) != 1 || e[0].Text() != "ada@x" || len(e[0].Params["TYPE"]) != 1 || e[0].Params["TYPE"][0] != "INTERNET" {
		t.Fatalf("EMAIL %+v", e)
	}
	if u := c.Find("X-OCIS-USERNAME"); len(u) != 1 || u[0].Text() != "ada" {
		t.Fatalf("username %v", u)
	}
}

func TestCardWithoutEmail(t *testing.T) {
	c := parse(t, Card(Person{"u1", "ada", "Ada", "ada@x"}, false))
	if len(c.Find("EMAIL")) != 0 {
		t.Fatal("EMAIL present")
	}
	c = parse(t, Card(Person{"u1", "ada", "Ada", ""}, true))
	if len(c.Find("EMAIL")) != 0 {
		t.Fatal("EMAIL present for empty mail")
	}
}

func TestCardDeterministic(t *testing.T) {
	p := Person{"u1", "ada", "Ada Lovelace", "ada@x"}
	if !bytes.Equal(Card(p, true), Card(p, true)) {
		t.Fatal("not deterministic")
	}
}

func TestCardEscapes(t *testing.T) {
	name := "Doe, Jane; \\ \"x\"\nsecond"
	mail := "a,b;c\\d@x"
	c := parse(t, Card(Person{"u1", "us,er;1", name, mail}, true))
	if got := c.Find("FN")[0].Text(); got != name {
		t.Fatalf("FN %q", got)
	}
	if got := c.Find("EMAIL")[0].Text(); got != mail {
		t.Fatalf("EMAIL %q", got)
	}
	if got := c.Find("X-OCIS-USERNAME")[0].Text(); got != "us,er;1" {
		t.Fatalf("username %q", got)
	}
	if got := c.UID(); got != "u1" {
		t.Fatalf("uid %q", got)
	}
}

func TestCardLongNameFolds(t *testing.T) {
	name := ""
	for i := 0; i < 60; i++ {
		name += "Äbc "
	}
	c := parse(t, Card(Person{"u1", "x", name, ""}, true))
	if got := c.Find("FN")[0].Text(); got != name {
		t.Fatalf("FN %q", got)
	}
}

func TestCardNIsNotSplit(t *testing.T) {
	for name, want := range map[string]string{
		"Maria de la Cruz": "Maria de la Cruz;;;;",
		"Cher":             "Cher;;;;",
	} {
		c := parse(t, Card(Person{"u1", "x", name, ""}, true))
		if n := c.Find("N"); len(n) != 1 || n[0].Raw != want {
			t.Fatalf("%q: N %v", name, n)
		}
	}
}
