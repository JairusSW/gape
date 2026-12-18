package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"sort"
)

func Encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := encodeValue(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeValue(buf *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case nil:
		buf.WriteByte(0xc0)
	case bool:
		if x {
			buf.WriteByte(0xc3)
		} else {
			buf.WriteByte(0xc2)
		}
	case int:
		return encodeInt64(buf, int64(x))
	case int64:
		return encodeInt64(buf, x)
	case float64:
		buf.WriteByte(0xcb)
		_ = binary.Write(buf, binary.BigEndian, math.Float64bits(x))
	case string:
		n := len(x)
		switch {
		case n < 32:
			buf.WriteByte(0xa0 | byte(n))
		case n <= 0xff:
			buf.WriteByte(0xd9)
			buf.WriteByte(byte(n))
		case n <= 0xffff:
			buf.WriteByte(0xda)
			_ = binary.Write(buf, binary.BigEndian, uint16(n))
		default:
			buf.WriteByte(0xdb)
			_ = binary.Write(buf, binary.BigEndian, uint32(n))
		}
		buf.WriteString(x)
	case []byte:
		n := len(x)
		switch {
		case n <= 0xff:
			buf.WriteByte(0xc4)
			buf.WriteByte(byte(n))
		case n <= 0xffff:
			buf.WriteByte(0xc5)
			_ = binary.Write(buf, binary.BigEndian, uint16(n))
		default:
			buf.WriteByte(0xc6)
			_ = binary.Write(buf, binary.BigEndian, uint32(n))
		}
		buf.Write(x)
	case []any:
		n := len(x)
		switch {
		case n < 16:
			buf.WriteByte(0x90 | byte(n))
		case n <= 0xffff:
			buf.WriteByte(0xdc)
			_ = binary.Write(buf, binary.BigEndian, uint16(n))
		default:
			buf.WriteByte(0xdd)
			_ = binary.Write(buf, binary.BigEndian, uint32(n))
		}
		for _, elem := range x {
			if err := encodeValue(buf, elem); err != nil {
				return err
			}
		}
	case map[string]any:
		n := len(x)
		switch {
		case n < 16:
			buf.WriteByte(0x80 | byte(n))
		case n <= 0xffff:
			buf.WriteByte(0xde)
			_ = binary.Write(buf, binary.BigEndian, uint16(n))
		default:
			buf.WriteByte(0xdf)
			_ = binary.Write(buf, binary.BigEndian, uint32(n))
		}
		keys := make([]string, 0, n)
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := encodeValue(buf, k); err != nil {
				return err
			}
			if err := encodeValue(buf, x[k]); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported type %T", v)
	}
	return nil
}

func encodeInt64(buf *bytes.Buffer, n int64) error {
	switch {
	case n >= 0 && n <= 127:
		buf.WriteByte(byte(n))
	case n >= -32 && n < 0:
		buf.WriteByte(byte(n))
	case n >= math.MinInt8 && n <= math.MaxInt8:
		buf.WriteByte(0xd0)
		buf.WriteByte(byte(int8(n)))
	case n >= math.MinInt16 && n <= math.MaxInt16:
		buf.WriteByte(0xd1)
		_ = binary.Write(buf, binary.BigEndian, int16(n))
	case n >= math.MinInt32 && n <= math.MaxInt32:
		buf.WriteByte(0xd2)
		_ = binary.Write(buf, binary.BigEndian, int32(n))
	default:
		buf.WriteByte(0xd3)
		_ = binary.Write(buf, binary.BigEndian, n)
	}
	return nil
}

func Decode(data []byte) (any, error) {
	r := bytes.NewReader(data)
	v, err := decodeValue(r)
	if err != nil {
		return nil, err
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("trailing bytes: %d", r.Len())
	}
	return v, nil
}

func decodeValue(r *bytes.Reader) (any, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	switch {
	case b <= 0x7f:
		return int64(b), nil
	case b >= 0xe0:
		return int64(int8(b)), nil
	case b >= 0xa0 && b <= 0xbf:
		return readStr(r, int(b&0x1f))
	case b >= 0x90 && b <= 0x9f:
		return readArray(r, int(b&0x0f))
	case b >= 0x80 && b <= 0x8f:
		return readMap(r, int(b&0x0f))
	}

	switch b {
	case 0xc0:
		return nil, nil
	case 0xc2:
		return false, nil
	case 0xc3:
		return true, nil
	case 0xc4:
		n, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		return readBytes(r, int(n))
	case 0xc5:
		var n uint16
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readBytes(r, int(n))
	case 0xc6:
		var n uint32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readBytes(r, int(n))
	case 0xcb:
		var bits uint64
		if err := binary.Read(r, binary.BigEndian, &bits); err != nil {
			return nil, err
		}
		return math.Float64frombits(bits), nil
	case 0xd0:
		var n int8
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return int64(n), nil
	case 0xd1:
		var n int16
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return int64(n), nil
	case 0xd2:
		var n int32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return int64(n), nil
	case 0xd3:
		var n int64
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return n, nil
	case 0xd9:
		n, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		return readStr(r, int(n))
	case 0xda:
		var n uint16
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readStr(r, int(n))
	case 0xdb:
		var n uint32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readStr(r, int(n))
	case 0xdc:
		var n uint16
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readArray(r, int(n))
	case 0xdd:
		var n uint32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readArray(r, int(n))
	case 0xde:
		var n uint16
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readMap(r, int(n))
	case 0xdf:
		var n uint32
		if err := binary.Read(r, binary.BigEndian, &n); err != nil {
			return nil, err
		}
		return readMap(r, int(n))
	default:
		return nil, fmt.Errorf("unsupported msgpack tag 0x%02x", b)
	}
}

func readBytes(r *bytes.Reader, n int) ([]byte, error) {
	out := make([]byte, n)
	if _, err := r.Read(out); err != nil && n > 0 {
		return nil, err
	}
	return out, nil
}

func readStr(r *bytes.Reader, n int) (string, error) {
	b, err := readBytes(r, n)
	return string(b), err
}

func readArray(r *bytes.Reader, n int) ([]any, error) {
	arr := make([]any, n)
	for i := 0; i < n; i++ {
		v, err := decodeValue(r)
		if err != nil {
			return nil, err
		}
		arr[i] = v
	}
	return arr, nil
}

func readMap(r *bytes.Reader, n int) (map[string]any, error) {
	m := make(map[string]any, n)
	for i := 0; i < n; i++ {
		k, err := decodeValue(r)
		if err != nil {
			return nil, err
		}
		ks, ok := k.(string)
		if !ok {
			return nil, fmt.Errorf("expected string map key, got %T", k)
		}
		v, err := decodeValue(r)
		if err != nil {
			return nil, err
		}
		m[ks] = v
	}
	return m, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	longStr := string(bytes.Repeat([]byte("abcde"), 60)) // 300 bytes -> str16
	binBlob := bytes.Repeat([]byte{0xDE, 0xAD, 0xBE, 0xEF}, 80)

	orig := map[string]any{
		"nil":    nil,
		"boolT":  true,
		"boolF":  false,
		"ints":   []any{int64(0), int64(42), int64(-1), int64(-32), int64(-100), int64(30000), int64(-100000), int64(1 << 40)},
		"float":  3.141592653589793,
		"short":  "hello",
		"long":   longStr,
		"binary": binBlob,
		"nested": map[string]any{
			"k1": int64(1),
			"k2": []any{"x", "y", int64(-999)},
		},
	}

	raw, err := Encode(orig)
	assert(err == nil, "encode")
	dec, err := Decode(raw)
	assert(err == nil, "decode")
	assert(reflect.DeepEqual(dec, orig), "deep equal roundtrip")

	// Determinism check
	raw2, err := Encode(dec)
	assert(err == nil && bytes.Equal(raw, raw2), "deterministic re-encode")

	fmt.Println("OK: projects/p062_msgpack_codec")
}
