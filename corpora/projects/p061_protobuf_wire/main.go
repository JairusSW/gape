package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	WireVarint  = 0
	WireFixed64 = 1
	WireBytes   = 2
	WireFixed32 = 5
)

func ZigZagEncode64(v int64) uint64 {
	return uint64((v << 1) ^ (v >> 63))
}

func ZigZagDecode64(u uint64) int64 {
	return int64((u >> 1) ^ -(u & 1))
}

type Writer struct {
	buf bytes.Buffer
}

func (w *Writer) writeTag(fieldNum uint32, wireType uint32) {
	w.writeVarint(uint64(fieldNum<<3 | wireType))
}

func (w *Writer) writeVarint(v uint64) {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], v)
	w.buf.Write(tmp[:n])
}

func (w *Writer) WriteVarintField(fieldNum uint32, v uint64) {
	w.writeTag(fieldNum, WireVarint)
	w.writeVarint(v)
}

func (w *Writer) WriteSInt64Field(fieldNum uint32, v int64) {
	w.writeTag(fieldNum, WireVarint)
	w.writeVarint(ZigZagEncode64(v))
}

func (w *Writer) WriteFixed32Field(fieldNum uint32, v uint32) {
	w.writeTag(fieldNum, WireFixed32)
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	w.buf.Write(b[:])
}

func (w *Writer) WriteFloat64Field(fieldNum uint32, v float64) {
	w.writeTag(fieldNum, WireFixed64)
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], math.Float64bits(v))
	w.buf.Write(b[:])
}

func (w *Writer) WriteBytesField(fieldNum uint32, b []byte) {
	w.writeTag(fieldNum, WireBytes)
	w.writeVarint(uint64(len(b)))
	w.buf.Write(b)
}

func (w *Writer) WriteStringField(fieldNum uint32, s string) {
	w.WriteBytesField(fieldNum, []byte(s))
}

func (w *Writer) Bytes() []byte {
	return w.buf.Bytes()
}

type Reader struct {
	data []byte
	pos  int
}

func NewReader(data []byte) *Reader { return &Reader{data: data} }

func (r *Reader) EOF() bool { return r.pos >= len(r.data) }

func (r *Reader) ReadVarint() (uint64, error) {
	v, n := binary.Uvarint(r.data[r.pos:])
	if n <= 0 {
		return 0, fmt.Errorf("invalid varint at %d", r.pos)
	}
	r.pos += n
	return v, nil
}

func (r *Reader) ReadTag() (uint32, uint32, error) {
	v, err := r.ReadVarint()
	if err != nil {
		return 0, 0, err
	}
	return uint32(v >> 3), uint32(v & 7), nil
}

func (r *Reader) ReadFixed32() (uint32, error) {
	if r.pos+4 > len(r.data) {
		return 0, fmt.Errorf("eof fixed32")
	}
	v := binary.LittleEndian.Uint32(r.data[r.pos : r.pos+4])
	r.pos += 4
	return v, nil
}

func (r *Reader) ReadFixed64() (uint64, error) {
	if r.pos+8 > len(r.data) {
		return 0, fmt.Errorf("eof fixed64")
	}
	v := binary.LittleEndian.Uint64(r.data[r.pos : r.pos+8])
	r.pos += 8
	return v, nil
}

func (r *Reader) ReadBytes() ([]byte, error) {
	l, err := r.ReadVarint()
	if err != nil {
		return nil, err
	}
	if r.pos+int(l) > len(r.data) {
		return nil, fmt.Errorf("eof bytes")
	}
	out := append([]byte(nil), r.data[r.pos:r.pos+int(l)]...)
	r.pos += int(l)
	return out, nil
}

func (r *Reader) Skip(wireType uint32) error {
	switch wireType {
	case WireVarint:
		_, err := r.ReadVarint()
		return err
	case WireFixed32:
		_, err := r.ReadFixed32()
		return err
	case WireFixed64:
		_, err := r.ReadFixed64()
		return err
	case WireBytes:
		_, err := r.ReadBytes()
		return err
	default:
		return fmt.Errorf("unknown wire type %d", wireType)
	}
}

type LineItem struct {
	SKU   string
	Qty   uint64
	Delta int64
}

type Order struct {
	ID      uint64
	Note    string
	Total   float64
	Crc     uint32
	Items   []LineItem
	Payload []byte
}

func (li LineItem) Marshal() []byte {
	var w Writer
	w.WriteStringField(1, li.SKU)
	w.WriteVarintField(2, li.Qty)
	w.WriteSInt64Field(3, li.Delta)
	return w.Bytes()
}

func UnmarshalLineItem(b []byte) (LineItem, error) {
	r := NewReader(b)
	var li LineItem
	for !r.EOF() {
		f, wt, err := r.ReadTag()
		if err != nil {
			return li, err
		}
		switch f {
		case 1:
			bs, err := r.ReadBytes()
			if err != nil {
				return li, err
			}
			li.SKU = string(bs)
		case 2:
			v, err := r.ReadVarint()
			if err != nil {
				return li, err
			}
			li.Qty = v
		case 3:
			v, err := r.ReadVarint()
			if err != nil {
				return li, err
			}
			li.Delta = ZigZagDecode64(v)
		default:
			if err := r.Skip(wt); err != nil {
				return li, err
			}
		}
	}
	return li, nil
}

func (o Order) Marshal() []byte {
	var w Writer
	w.WriteVarintField(1, o.ID)
	w.WriteStringField(2, o.Note)
	w.WriteFloat64Field(3, o.Total)
	w.WriteFixed32Field(4, o.Crc)
	for _, it := range o.Items {
		w.WriteBytesField(5, it.Marshal())
	}
	w.WriteBytesField(6, o.Payload)
	return w.Bytes()
}

func UnmarshalOrder(b []byte) (Order, error) {
	r := NewReader(b)
	var o Order
	for !r.EOF() {
		f, wt, err := r.ReadTag()
		if err != nil {
			return o, err
		}
		switch f {
		case 1:
			v, err := r.ReadVarint()
			if err != nil {
				return o, err
			}
			o.ID = v
		case 2:
			bs, err := r.ReadBytes()
			if err != nil {
				return o, err
			}
			o.Note = string(bs)
		case 3:
			bits, err := r.ReadFixed64()
			if err != nil {
				return o, err
			}
			o.Total = math.Float64frombits(bits)
		case 4:
			v, err := r.ReadFixed32()
			if err != nil {
				return o, err
			}
			o.Crc = v
		case 5:
			bs, err := r.ReadBytes()
			if err != nil {
				return o, err
			}
			li, err := UnmarshalLineItem(bs)
			if err != nil {
				return o, err
			}
			o.Items = append(o.Items, li)
		case 6:
			bs, err := r.ReadBytes()
			if err != nil {
				return o, err
			}
			o.Payload = bs
		default:
			if err := r.Skip(wt); err != nil {
				return o, err
			}
		}
	}
	return o, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Verify zigzag edge cases
	for _, v := range []int64{0, -1, 1, -2, 2, -123456789, math.MinInt64, math.MaxInt64} {
		assert(ZigZagDecode64(ZigZagEncode64(v)) == v, "zigzag roundtrip")
	}

	orig := Order{
		ID:      9876543210,
		Note:    "priority shipment",
		Total:   199.95,
		Crc:     0xDEADBEEF,
		Payload: []byte{0x00, 0x01, 0xFF, 0x7F},
		Items: []LineItem{
			{SKU: "WIDGET-A", Qty: 3, Delta: -5},
			{SKU: "GADGET-Z", Qty: 12, Delta: 42},
		},
	}

	raw := orig.Marshal()
	// Append unknown fields (varint, fixed32, fixed64, bytes) to test forward compatibility
	var extra Writer
	extra.WriteVarintField(99, 12345)
	extra.WriteFixed32Field(100, 0xCAFEBABE)
	extra.WriteFloat64Field(101, 3.14159)
	extra.WriteStringField(102, "unknown future field")
	raw = append(raw, extra.Bytes()...)

	dec, err := UnmarshalOrder(raw)
	assert(err == nil, "unmarshal order")
	assert(dec.ID == orig.ID && dec.Note == orig.Note, "id/note")
	assert(dec.Total == orig.Total && dec.Crc == orig.Crc, "total/crc")
	assert(bytes.Equal(dec.Payload, orig.Payload), "payload")
	assert(len(dec.Items) == 2 && dec.Items[0] == orig.Items[0] && dec.Items[1] == orig.Items[1], "items")

	fmt.Println("OK: projects/p061_protobuf_wire")
}
