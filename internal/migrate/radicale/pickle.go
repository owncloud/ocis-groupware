package radicale

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

// unpickle decodes the subset of Python's pickle format that Radicale's
// "files" sharing database uses: a tuple holding a version string and a dict
// of strings, booleans, integers, None and nested dicts (radicale/sharing/
// files.py writes pickle.dump((version, row)) with the default protocol, 4 or
// 5 depending on the Python version; protocols 2 and 3 are read too).
//
// Strings become string, dicts map[string]any, tuples and lists []any, None
// nil, integers int64 and floats float64. Opcodes that import or call
// something (GLOBAL, REDUCE, BUILD and so on) are rejected, so a doctored
// file cannot run code.
func unpickle(b []byte) (any, error) {
	d := decoder{b: b, memo: map[uint32]any{}}
	v, err := d.run()
	if err != nil {
		return nil, fmt.Errorf("pickle: %w", err)
	}
	return v, nil
}

type mark struct{}

type decoder struct {
	b     []byte
	pos   int
	stack []any
	memo  map[uint32]any
	next  uint32
}

var errShort = errors.New("truncated data")

func (d *decoder) take(n int) ([]byte, error) {
	if n < 0 || n > len(d.b)-d.pos {
		return nil, errShort
	}
	out := d.b[d.pos : d.pos+n]
	d.pos += n
	return out, nil
}

func (d *decoder) uint(n int) (uint64, error) {
	raw, err := d.take(n)
	if err != nil {
		return 0, err
	}
	var buf [8]byte
	copy(buf[:], raw)
	return binary.LittleEndian.Uint64(buf[:]), nil
}

func (d *decoder) push(v any) { d.stack = append(d.stack, v) }

func (d *decoder) pop() (any, error) {
	if len(d.stack) == 0 {
		return nil, errors.New("stack underflow")
	}
	v := d.stack[len(d.stack)-1]
	d.stack = d.stack[:len(d.stack)-1]
	return v, nil
}

// popMark removes and returns everything above the last mark.
func (d *decoder) popMark() ([]any, error) {
	for i := len(d.stack) - 1; i >= 0; i-- {
		if _, ok := d.stack[i].(mark); ok {
			items := append([]any(nil), d.stack[i+1:]...)
			d.stack = d.stack[:i]
			return items, nil
		}
	}
	return nil, errors.New("no mark on the stack")
}

func (d *decoder) top() (any, error) {
	if len(d.stack) == 0 {
		return nil, errors.New("stack underflow")
	}
	return d.stack[len(d.stack)-1], nil
}

func (d *decoder) str(n uint64) error {
	if n > uint64(len(d.b)) {
		return errShort
	}
	raw, err := d.take(int(n))
	if err != nil {
		return err
	}
	d.push(string(raw))
	return nil
}

func (d *decoder) tuple(n int) error {
	if len(d.stack) < n {
		return errors.New("stack underflow")
	}
	t := append([]any(nil), d.stack[len(d.stack)-n:]...)
	d.stack = d.stack[:len(d.stack)-n]
	d.push(t)
	return nil
}

func (d *decoder) setItems(items []any) error {
	if len(items)%2 != 0 {
		return errors.New("odd number of dict items")
	}
	v, err := d.top()
	if err != nil {
		return err
	}
	m, ok := v.(map[string]any)
	if !ok {
		return errors.New("SETITEMS on something that is not a dict")
	}
	for i := 0; i < len(items); i += 2 {
		k, ok := items[i].(string)
		if !ok {
			return errors.New("dict key that is not a string")
		}
		m[k] = items[i+1]
	}
	return nil
}

func (d *decoder) appendItems(items []any) error {
	v, err := d.top()
	if err != nil {
		return err
	}
	list, ok := v.([]any)
	if !ok {
		return errors.New("APPENDS on something that is not a list")
	}
	// Lists are values on the stack, so replace the top.
	d.stack[len(d.stack)-1] = append(list, items...)
	return nil
}

func (d *decoder) run() (any, error) {
	for {
		opb, err := d.take(1)
		if err != nil {
			return nil, err
		}
		op := opb[0]
		switch op {
		case 0x80: // PROTO
			if _, err = d.take(1); err != nil {
				return nil, err
			}
		case 0x95: // FRAME
			_, err = d.take(8)
		case '.': // STOP
			if len(d.stack) != 1 {
				return nil, fmt.Errorf("%d values left on the stack at STOP", len(d.stack))
			}
			return d.stack[0], nil
		case '}': // EMPTY_DICT
			d.push(map[string]any{})
		case ']': // EMPTY_LIST
			d.push([]any{})
		case ')': // EMPTY_TUPLE
			d.push([]any{})
		case '(': // MARK
			d.push(mark{})
		case 'N':
			d.push(nil)
		case 0x88: // NEWTRUE
			d.push(true)
		case 0x89: // NEWFALSE
			d.push(false)
		case 0x8c: // SHORT_BINUNICODE
			var n uint64
			if n, err = d.uint(1); err == nil {
				err = d.str(n)
			}
		case 'X': // BINUNICODE
			var n uint64
			if n, err = d.uint(4); err == nil {
				err = d.str(n)
			}
		case 0x8d: // BINUNICODE8
			var n uint64
			if n, err = d.uint(8); err == nil {
				err = d.str(n)
			}
		case 'K': // BININT1
			var n uint64
			if n, err = d.uint(1); err == nil {
				d.push(int64(n))
			}
		case 'M': // BININT2
			var n uint64
			if n, err = d.uint(2); err == nil {
				d.push(int64(n))
			}
		case 'J': // BININT
			var n uint64
			if n, err = d.uint(4); err == nil {
				d.push(int64(int32(n)))
			}
		case 0x8a: // LONG1
			err = d.long(1)
		case 0x8b: // LONG4
			err = d.long(4)
		case 'G': // BINFLOAT, big endian
			var raw []byte
			if raw, err = d.take(8); err == nil {
				d.push(math.Float64frombits(binary.BigEndian.Uint64(raw)))
			}
		case 0x85:
			err = d.tuple(1)
		case 0x86:
			err = d.tuple(2)
		case 0x87:
			err = d.tuple(3)
		case 't': // TUPLE
			var items []any
			if items, err = d.popMark(); err == nil {
				d.push(items)
			}
		case 'a': // APPEND
			var v any
			if v, err = d.pop(); err == nil {
				err = d.appendItems([]any{v})
			}
		case 'e': // APPENDS
			var items []any
			if items, err = d.popMark(); err == nil {
				err = d.appendItems(items)
			}
		case 's': // SETITEM
			var k, v any
			if v, err = d.pop(); err == nil {
				if k, err = d.pop(); err == nil {
					err = d.setItems([]any{k, v})
				}
			}
		case 'u': // SETITEMS
			var items []any
			if items, err = d.popMark(); err == nil {
				err = d.setItems(items)
			}
		case '0': // POP
			_, err = d.pop()
		case 0x94: // MEMOIZE
			var v any
			if v, err = d.top(); err == nil {
				d.memo[d.next] = v
				d.next++
			}
		case 'q', 'r': // BINPUT, LONG_BINPUT
			var n uint64
			width := 1
			if op == 'r' {
				width = 4
			}
			if n, err = d.uint(width); err == nil {
				var v any
				if v, err = d.top(); err == nil {
					d.memo[uint32(n)] = v
				}
			}
		case 'h', 'j': // BINGET, LONG_BINGET
			var n uint64
			width := 1
			if op == 'j' {
				width = 4
			}
			if n, err = d.uint(width); err == nil {
				v, ok := d.memo[uint32(n)]
				if !ok {
					return nil, fmt.Errorf("memo %d is not set", n)
				}
				d.push(v)
			}
		default:
			return nil, fmt.Errorf("unsupported opcode 0x%02x at byte %d", op, d.pos-1)
		}
		if err != nil {
			return nil, err
		}
	}
}

// long reads a little-endian two's complement integer of up to 8 bytes.
func (d *decoder) long(width int) error {
	n, err := d.uint(width)
	if err != nil {
		return err
	}
	if n > 8 {
		return errors.New("integer wider than 64 bits")
	}
	raw, err := d.take(int(n))
	if err != nil {
		return err
	}
	var v int64
	for i := len(raw) - 1; i >= 0; i-- {
		v = v<<8 | int64(raw[i])
	}
	if len(raw) > 0 && len(raw) < 8 && raw[len(raw)-1]&0x80 != 0 {
		v -= 1 << (8 * len(raw))
	}
	d.push(v)
	return nil
}
