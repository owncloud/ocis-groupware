package radicale

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// The files in testdata/pickle were written by Python's pickle.dump with each protocol.
func TestUnpickleWhatPythonWrites(t *testing.T) {
	want := []any{"1", map[string]any{
		"s": "café", "t": true, "f": false, "n": nil, "i1": int64(7), "i2": int64(300), "i4": int64(70000), "neg": int64(-5),
		"big": int64(1 << 40), "negbig": int64(-(1 << 40)), "fl": 1.5, "d": map[string]any{"a": map[string]any{}},
		"l": []any{int64(1), "x", []any{int64(2)}}, "tp": []any{int64(1), int64(2), int64(3), int64(4)},
		"e": []any{}, "t1": []any{"q"}, "long": strings.Repeat("z", 300),
	}}
	for _, proto := range []int{2, 3, 4, 5} {
		data := readFile(t, fmt.Sprintf("testdata/pickle/protocol%d.pkl", proto))
		got, err := unpickle(data)
		if err != nil {
			t.Fatalf("protocol %d: %v", proto, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("protocol %d: got %#v", proto, got)
		}
		// Every cut of the file is an error, never a panic or a value.
		for n := 0; n < len(data); n += 7 {
			if _, err := unpickle(data[:n]); err == nil {
				t.Errorf("protocol %d: %d bytes decoded", proto, n)
			}
		}
	}
}

func TestUnpickleHandWritten(t *testing.T) {
	good := map[string]struct {
		in   string
		want any
	}{
		"memo put and get":        {"}q\x01" + "0" + "h\x01.", map[string]any{}},
		"long memo put and get":   {"}r\x01\x00\x00\x00" + "0" + "j\x01\x00\x00\x00.", map[string]any{}},
		"memoize and get":         {"}\x94" + "0" + "h\x00.", map[string]any{}},
		"append":                  {"]K\x01a.", []any{int64(1)}},
		"setitem":                 {"}\x8c\x01kK\x01s.", map[string]any{"k": int64(1)}},
		"binunicode8":             {"\x8d\x02\x00\x00\x00\x00\x00\x00\x00hi.", "hi"},
		"long4":                   {"\x8b\x01\x00\x00\x00\xff.", int64(-1)},
		"long of zero bytes":      {"\x8a\x00.", int64(0)},
		"long1 positive":          {"\x8a\x02\xff\x00.", int64(255)},
		"tuple1 and 3":            {"K\x01\x85K\x02K\x03K\x04\x87\x86.", []any{[]any{int64(1)}, []any{int64(2), int64(3), int64(4)}}},
		"frame and proto":         {"\x80\x04\x95\x00\x00\x00\x00\x00\x00\x00\x00N.", nil},
		"binint negative":         {"J\xfe\xff\xff\xff.", int64(-2)},
		"empty list appends none": {"](e.", []any{}},
	}
	for name, c := range good {
		got, err := unpickle([]byte(c.in))
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %#v, %v; want %#v", name, got, err, c.want)
		}
	}

	bad := map[string]string{
		"empty":                    "",
		"stop on an empty stack":   ".",
		"two values at stop":       "NN.",
		"unsupported opcode":       "cos\nsystem\n.",
		"pop on empty":             "0.",
		"append on empty":          "a.",
		"setitem on empty":         "s.",
		"setitem needs a key":      "NNs.",
		"setitem on a non-dict":    "NK\x01K\x02s.",
		"setitems odd":             "}(K\x01u.",
		"setitems non-string key":  "}(K\x01K\x02u.",
		"setitems without mark":    "}u.",
		"setitems on a non-dict":   "N(u.",
		"appends on a non-list":    "}(e.",
		"appends on empty":         "(e.",
		"append on a non-list":     "}K\x01a.",
		"tuple underflow":          "\x86.",
		"tuple without mark":       "t.",
		"memoize on empty":         "\x94.",
		"memo put on empty":        "q\x01.",
		"memo get of nothing":      "h\x07.",
		"long memo get of nothing": "j\x07\x00\x00\x00.",
		"long wider than 64 bits":  "\x8a\x09" + strings.Repeat("\x01", 9) + ".",
		"long truncated":           "\x8a\x04\x01.",
		"long without length":      "\x8a",
		"string too long":          "\x8d\xff\xff\xff\xff\xff\xff\xff\x7fx.",
		"string truncated":         "\x8c\x05ab.",
		"float truncated":          "G\x00.",
		"frame truncated":          "\x95\x00",
		"proto truncated":          "\x80",
		"binint truncated":         "J\x00.",
	}
	for name, in := range bad {
		if v, err := unpickle([]byte(in)); err == nil {
			t.Errorf("%s: decoded %#v", name, v)
		}
	}
}
