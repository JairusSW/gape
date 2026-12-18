package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"sort"
)

const (
	majorUint   = 0
	majorNegInt = 1
	majorBytes  = 2
	majorText   = 3
	majorArray  = 4
	majorMap    = 5
	majorSimple = 7
)

func writeHead(buf *bytes.Buffer, major byte, arg uint64) {
	m := major << 5
	switch {
	case arg < 24:
		buf.WriteByte(m | byte(arg))
	case arg <= 0xff:
		buf.WriteByte(m | 24)
		buf.WriteByte(byte(arg))
	case arg <= 0xffff:
		buf.WriteByte(m | 25)
		_ = binary.Write(buf, binary.BigEndian, uint16(arg))
	case arg <= 0xffffffff:
		buf.WriteByte(m | 26)
		_ = binary.Write(buf, binary.BigEndian, uint32(arg))
	default:
		buf.WriteByte(m | 27)
		_ = binary.Write(buf, binary.BigEndian, arg)
	}
}

func EncodeCanonical(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := encodeCBOR(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeCBOR(buf *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		buf.WriteByte((majorSimple << 5) | 22)
	case bool:
		if x {
			buf.WriteByte((majorSimple << 5) | 21)
		} else {
			buf.WriteByte((majorSimple << 5) | 20)
		}
	case uint64:
		writeHead(buf, majorUint, x)
	case int:
		return encodeCBOR(buf, int64(x))
	case int64:
		if x >= 0 {
			writeHead(buf, majorUint, uint64(x))
		} else {
			writeHead(buf, majorNegInt, uint64(-1-x))
		}
	case float64:
		buf.WriteByte((majorSimple << 5) | 27)
		_ = binary.Write(buf, binary.BigEndian, math.Float64bits(x))
	case []byte:
		writeHead(buf, majorBytes, uint64(len(x)))
		buf.Write(x)
	case string:
		writeHead(buf, majorText, uint64(len(x)))
		buf.WriteString(x)
	case []any:
		writeHead(buf, majorArray, uint64(len(x)))
		for _, elem := range x {
			if err := encodeCBOR(buf, elem); err != nil {
				return err
			}
		}
	case map[string]any:
		// RFC 8949 Section 4.2.1 canonical map key order: bytewise lexicographical order of encoded keys.
		type kv struct {
			encKey []byte
			val    any
		}
		pairs := make([]kv, 0, len(x))
		for k, val := range x {
			ek, err := EncodeCanonical(k)
			if err != nil {
				return err
			}
			pairs = append(pairs, kv{encKey: ek, val: val})
		}
		sort.Slice(pairs, func(i, j int) bool {
			return bytes.Compare(pairs[i].encKey, pairs[j].encKey) < 0
		})
		writeHead(buf, majorMap, uint64(len(pairs)))
		for _, p := range pairs {
			buf.Write(p.encKey)
			if err := encodeCBOR(buf, p.val); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported cbor type %T", v)
	}
	return nil
}

func readHead(r *bytes.Reader) (byte, uint64, error) {
	b, err := r.ReadByte()
	if err != nil {
		return 0, 0, err
	}
	major := b >> 5
	ai := b & 0x1f
	switch {
	case ai < 24:
		return major, uint64(ai), nil
	case ai == 24:
		v, err := r.ReadByte()
		return major, uint64(v), err
	case ai == 25:
		var v uint16
		err := binary.Read(r, binary.BigEndian, &v)
		return major, uint64(v), err
	case ai == 26:
		var v uint32
		err := binary.Read(r, binary.BigEndian, &v)
		return major, uint64(v), err
	case ai == 27:
		var v uint64
		err := binary.Read(r, binary.BigEndian, &v)
		return major, v, err
	default:
		return 0, 0, fmt.Errorf("unsupported additional info %d", ai)
	}
}

func Decode(data []byte) (any, error) {
	r := bytes.NewReader(data)
	v, err := decodeCBOR(r)
	if err != nil {
		return nil, err
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("trailing bytes: %d", r.Len())
	}
	return v, nil
}

func decodeCBOR(r *bytes.Reader) (any, error) {
	major, arg, err := readHead(r)
	if err != nil {
		return nil, err
	}
	switch major {
	case majorUint:
		return int64(arg), nil
	case majorNegInt:
		return -1 - int64(arg), nil
	case majorBytes:
		out := make([]byte, arg)
		if _, err := r.Read(out); err != nil && arg > 0 {
			return nil, err
		}
		return out, nil
	case majorText:
		out := make([]byte, arg)
		if _, err := r.Read(out); err != nil && arg > 0 {
			return nil, err
		}
		return string(out), nil
	case majorArray:
		arr := make([]any, arg)
		for i := uint64(0); i < arg; i++ {
			v, err := decodeCBOR(r)
			if err != nil {
				return nil, err
			}
			arr[i] = v
		}
		return arr, nil
	case majorMap:
		m := make(map[string]any, arg)
		for i := uint64(0); i < arg; i++ {
			k, err := decodeCBOR(r)
			if err != nil {
				return nil, err
			}
			ks, ok := k.(string)
			if !ok {
				return nil, fmt.Errorf("non-string key %T", k)
			}
			v, err := decodeCBOR(r)
			if err != nil {
				return nil, err
			}
			m[ks] = v
		}
		return m, nil
	case majorSimple:
		switch arg {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22:
			return nil, nil
		default:
			return math.Float64frombits(arg), nil
		}
	default:
		return nil, fmt.Errorf("unknown major type %d", major)
	}
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Verify RFC 8949 canonical map key ordering: "a" (len 1), "z" (len 1), "aa" (len 2), "bb" (len 2)
	// Because shorter text strings have smaller header byte (0x61 < 0x62), "z" must precede "aa".
	m := map[string]any{
		"aa": int64(3),
		"z":  int64(2),
		"a":  int64(1),
		"bb": int64(4),
	}
	rawM, err := EncodeCanonical(m)
	assert(err == nil, "encode canonical map")
	// Expected: a4 61 61 01 61 7a 02 62 61 61 03 62 62 62 04
	expected := []byte{0xa4, 0x61, 'a', 0x01, 0x61, 'z', 0x02, 0x62, 'a', 'a', 0x03, 0x62, 'b', 'b', 0x04}
	assert(bytes.Equal(rawM, expected), "RFC 8949 canonical key order")

	// Full nested round-trip
	doc := map[string]any{
		"nums":   []any{int64(0), int64(23), int64(24), int64(1000), int64(-1), int64(-24), int64(-100000)},
		"bools":  []any{true, false, nil},
		"pi":     3.1415926535,
		"bytes":  []byte{0x01, 0x02, 0xFE, 0xFF},
		"text":   "hello canonical cbor",
		"nested": m,
	}
	rawDoc, err := EncodeCanonical(doc)
	assert(err == nil, "encode doc")
	dec, err := Decode(rawDoc)
	assert(err == nil, "decode doc")
	assert(reflect.DeepEqual(dec, doc), "deep equal doc")

	rawDoc2, err := EncodeCanonical(dec)
	assert(err == nil && bytes.Equal(rawDoc, rawDoc2), "canonical re-encode identical")

	fmt.Println("OK: projects/p063_cbor_codec")
}
