/* SPDX-License-Identifier: CC0-1.0
 * SPDX-FileContributor: Jaxxen & age-plugin-fido2-rk contributors
 */

package mock

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
)

type Raw []byte

func head(major byte, n uint64) []byte {
	switch {
	case n < 24:
		return []byte{major<<5 | byte(n)}
	case n <= 0xff:
		return []byte{major<<5 | 24, byte(n)}
	case n <= 0xffff:
		return binary.BigEndian.AppendUint16([]byte{major<<5 | 25}, uint16(n))
	case n <= 0xffffffff:
		return binary.BigEndian.AppendUint32([]byte{major<<5 | 26}, uint32(n))
	}
	return binary.BigEndian.AppendUint64([]byte{major<<5 | 27}, n)
}

func enc(v any) []byte {
	switch x := v.(type) {
	case nil:
		return []byte{0xf6}
	case bool:
		if x {
			return []byte{0xf5}
		}
		return []byte{0xf4}
	case int:
		return encInt(int64(x))
	case int64:
		return encInt(x)
	case uint64:
		return head(0, x)
	case byte:
		return head(0, uint64(x))
	case []byte:
		return append(head(2, uint64(len(x))), x...)
	case Raw:
		return x
	case string:
		return append(head(3, uint64(len(x))), x...)
	case []string:
		out := head(4, uint64(len(x)))
		for _, e := range x {
			out = append(out, enc(e)...)
		}
		return out
	case []int:
		out := head(4, uint64(len(x)))
		for _, e := range x {
			out = append(out, enc(e)...)
		}
		return out
	case [][]byte:
		out := head(4, uint64(len(x)))
		for _, e := range x {
			out = append(out, enc(e)...)
		}
		return out
	case []any:
		out := head(4, uint64(len(x)))
		for _, e := range x {
			out = append(out, enc(e)...)
		}
		return out
	case map[int]any:
		pairs := make([][2][]byte, 0, len(x))
		for k, e := range x {
			pairs = append(pairs, [2][]byte{encInt(int64(k)), enc(e)})
		}
		return encMap(pairs)
	case map[string]any:
		pairs := make([][2][]byte, 0, len(x))
		for k, e := range x {
			pairs = append(pairs, [2][]byte{enc(k), enc(e)})
		}
		return encMap(pairs)
	case map[string]bool:
		pairs := make([][2][]byte, 0, len(x))
		for k, e := range x {
			pairs = append(pairs, [2][]byte{enc(k), enc(e)})
		}
		return encMap(pairs)
	}
	panic(fmt.Sprintf("cbor: cannot encode %T", v))
}

func encInt(n int64) []byte {
	if n >= 0 {
		return head(0, uint64(n))
	}
	return head(1, uint64(-1-n))
}

func encMap(pairs [][2][]byte) []byte {
	sort.Slice(pairs, func(i, j int) bool {
		a, b := pairs[i][0], pairs[j][0]
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		return bytes.Compare(a, b) < 0
	})
	out := head(5, uint64(len(pairs)))
	for _, p := range pairs {
		out = append(out, p[0]...)
		out = append(out, p[1]...)
	}
	return out
}

type Map map[any]any

var errCBOR = errors.New("malformed CBOR")

func decode(b []byte) (any, []byte, error) { return dec(b, 0) }

func dec(b []byte, depth int) (any, []byte, error) {
	if len(b) == 0 || depth > 16 {
		return nil, nil, errCBOR
	}
	major, info := b[0]>>5, b[0]&0x1f
	b = b[1:]
	var n uint64
	switch {
	case info < 24:
		n = uint64(info)
	case info == 24 && len(b) >= 1:
		n, b = uint64(b[0]), b[1:]
	case info == 25 && len(b) >= 2:
		n, b = uint64(binary.BigEndian.Uint16(b)), b[2:]
	case info == 26 && len(b) >= 4:
		n, b = uint64(binary.BigEndian.Uint32(b)), b[4:]
	case info == 27 && len(b) >= 8:
		n, b = binary.BigEndian.Uint64(b), b[8:]
	default:
		return nil, nil, errCBOR
	}
	switch major {
	case 0:
		return int64(n), b, nil
	case 1:
		return -1 - int64(n), b, nil
	case 2, 3:
		if uint64(len(b)) < n {
			return nil, nil, errCBOR
		}
		if major == 2 {
			return append([]byte(nil), b[:n]...), b[n:], nil
		}
		return string(b[:n]), b[n:], nil
	case 4:
		if n > 1024 {
			return nil, nil, errCBOR
		}
		out := make([]any, 0, n)
		for range n {
			v, rest, err := dec(b, depth+1)
			if err != nil {
				return nil, nil, err
			}
			out, b = append(out, v), rest
		}
		return out, b, nil
	case 5:
		if n > 256 {
			return nil, nil, errCBOR
		}
		out := Map{}
		for range n {
			k, rest, err := dec(b, depth+1)
			if err != nil {
				return nil, nil, err
			}
			v, rest, err := dec(rest, depth+1)
			if err != nil {
				return nil, nil, err
			}
			if _, dup := out[k]; dup {
				return nil, nil, errCBOR
			}
			out[k], b = v, rest
		}
		return out, b, nil
	case 7:
		switch info {
		case 20:
			return false, b, nil
		case 21:
			return true, b, nil
		case 22:
			return nil, b, nil
		}
	}
	return nil, nil, errCBOR
}

func decodeMap(b []byte) (Map, error) {
	v, rest, err := decode(b)
	if err != nil {
		return nil, err
	}
	m, ok := v.(Map)
	if !ok || len(rest) != 0 {
		return nil, errCBOR
	}
	return m, nil
}

func key(k any) any {
	switch x := k.(type) {
	case int:
		return int64(x)
	}
	return k
}

func (m Map) Int(k any) (int64, bool) {
	v, ok := m[key(k)].(int64)
	return v, ok
}

func (m Map) Bytes(k any) []byte {
	v, _ := m[key(k)].([]byte)
	return v
}

func (m Map) Text(k any) string {
	v, _ := m[key(k)].(string)
	return v
}

func (m Map) Bool(k any) (bool, bool) {
	v, ok := m[key(k)].(bool)
	return v, ok
}

func (m Map) Sub(k any) Map {
	v, _ := m[key(k)].(Map)
	return v
}

func (m Map) List(k any) []any {
	v, _ := m[key(k)].([]any)
	return v
}

func (m Map) Has(k any) bool {
	_, ok := m[key(k)]
	return ok
}
