package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

const (
	TypeA     uint16 = 1
	TypeCNAME uint16 = 5
	TypeMX    uint16 = 15
	TypeTXT   uint16 = 16
	TypeAAAA  uint16 = 28
	ClassIN   uint16 = 1
)

type DNSHeader struct {
	ID      uint16
	Flags   uint16
	QDCount uint16
	ANCount uint16
	NSCount uint16
	ARCount uint16
}

type DNSQuestion struct {
	Name  string
	Type  uint16
	Class uint16
}

type DNSRecord struct {
	Name       string
	Type       uint16
	Class      uint16
	TTL        uint32
	IP         net.IP
	Target     string
	Preference uint16
	TXT        []string
}

type DNSPacket struct {
	Header    DNSHeader
	Questions []DNSQuestion
	Answers   []DNSRecord
}

func encodeName(buf *bytes.Buffer, name string, offsets map[string]int) {
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	if name == "" {
		buf.WriteByte(0)
		return
	}
	labels := strings.Split(name, ".")
	for i := 0; i < len(labels); i++ {
		suffix := strings.Join(labels[i:], ".")
		if pos, ok := offsets[suffix]; ok && pos < 0x3FFF {
			ptr := uint16(0xC000 | pos)
			_ = binary.Write(buf, binary.BigEndian, ptr)
			return
		}
		if offsets != nil && buf.Len() < 0x3FFF {
			offsets[suffix] = buf.Len()
		}
		lbl := labels[i]
		buf.WriteByte(byte(len(lbl)))
		buf.WriteString(lbl)
	}
	buf.WriteByte(0)
}

func decodeName(msg []byte, offset int) (string, int, error) {
	var labels []string
	visited := make(map[int]bool)
	origOffset := offset
	jumped := false

	for {
		if offset >= len(msg) {
			return "", 0, fmt.Errorf("name out of bounds")
		}
		if visited[offset] {
			return "", 0, fmt.Errorf("compression pointer loop")
		}
		visited[offset] = true

		b := msg[offset]
		if b == 0 {
			offset++
			break
		}
		if b&0xC0 == 0xC0 {
			if offset+1 >= len(msg) {
				return "", 0, fmt.Errorf("truncated pointer")
			}
			ptr := int(binary.BigEndian.Uint16(msg[offset:offset+2]) & 0x3FFF)
			if !jumped {
				origOffset = offset + 2
				jumped = true
			}
			offset = ptr
			continue
		}
		if b&0xC0 != 0 {
			return "", 0, fmt.Errorf("invalid label length byte 0x%x", b)
		}
		l := int(b)
		offset++
		if offset+l > len(msg) {
			return "", 0, fmt.Errorf("truncated label")
		}
		labels = append(labels, string(msg[offset:offset+l]))
		offset += l
	}
	if !jumped {
		origOffset = offset
	}
	return strings.Join(labels, "."), origOffset, nil
}

func EncodePacket(p DNSPacket, compress bool) ([]byte, error) {
	var buf bytes.Buffer
	h := p.Header
	h.QDCount = uint16(len(p.Questions))
	h.ANCount = uint16(len(p.Answers))
	_ = binary.Write(&buf, binary.BigEndian, h)

	var offsets map[string]int
	if compress {
		offsets = make(map[string]int)
	}

	for _, q := range p.Questions {
		encodeName(&buf, q.Name, offsets)
		_ = binary.Write(&buf, binary.BigEndian, q.Type)
		_ = binary.Write(&buf, binary.BigEndian, q.Class)
	}

	for _, rr := range p.Answers {
		encodeName(&buf, rr.Name, offsets)
		_ = binary.Write(&buf, binary.BigEndian, rr.Type)
		_ = binary.Write(&buf, binary.BigEndian, rr.Class)
		_ = binary.Write(&buf, binary.BigEndian, rr.TTL)

		rdLenPos := buf.Len()
		_ = binary.Write(&buf, binary.BigEndian, uint16(0))
		rdStart := buf.Len()

		switch rr.Type {
		case TypeA:
			ip4 := rr.IP.To4()
			if ip4 == nil {
				return nil, fmt.Errorf("invalid IPv4")
			}
			buf.Write(ip4)
		case TypeAAAA:
			ip6 := rr.IP.To16()
			if ip6 == nil {
				return nil, fmt.Errorf("invalid IPv6")
			}
			buf.Write(ip6)
		case TypeCNAME:
			encodeName(&buf, rr.Target, offsets)
		case TypeMX:
			_ = binary.Write(&buf, binary.BigEndian, rr.Preference)
			encodeName(&buf, rr.Target, offsets)
		case TypeTXT:
			for _, s := range rr.TXT {
				buf.WriteByte(byte(len(s)))
				buf.WriteString(s)
			}
		default:
			return nil, fmt.Errorf("unsupported record type %d", rr.Type)
		}

		rdLen := buf.Len() - rdStart
		binary.BigEndian.PutUint16(buf.Bytes()[rdLenPos:rdLenPos+2], uint16(rdLen))
	}
	return buf.Bytes(), nil
}

func DecodePacket(data []byte) (DNSPacket, error) {
	if len(data) < 12 {
		return DNSPacket{}, fmt.Errorf("packet too short")
	}
	var p DNSPacket
	r := bytes.NewReader(data[:12])
	_ = binary.Read(r, binary.BigEndian, &p.Header)
	off := 12

	for i := 0; i < int(p.Header.QDCount); i++ {
		name, next, err := decodeName(data, off)
		if err != nil {
			return DNSPacket{}, err
		}
		if next+4 > len(data) {
			return DNSPacket{}, fmt.Errorf("truncated question")
		}
		q := DNSQuestion{
			Name:  name,
			Type:  binary.BigEndian.Uint16(data[next : next+2]),
			Class: binary.BigEndian.Uint16(data[next+2 : next+4]),
		}
		off = next + 4
		p.Questions = append(p.Questions, q)
	}

	for i := 0; i < int(p.Header.ANCount); i++ {
		name, next, err := decodeName(data, off)
		if err != nil {
			return DNSPacket{}, err
		}
		if next+10 > len(data) {
			return DNSPacket{}, fmt.Errorf("truncated rr header")
		}
		rr := DNSRecord{
			Name:  name,
			Type:  binary.BigEndian.Uint16(data[next : next+2]),
			Class: binary.BigEndian.Uint16(data[next+2 : next+4]),
			TTL:   binary.BigEndian.Uint32(data[next+4 : next+8]),
		}
		rdLen := int(binary.BigEndian.Uint16(data[next+8 : next+10]))
		rdStart := next + 10
		if rdStart+rdLen > len(data) {
			return DNSPacket{}, fmt.Errorf("truncated rdata")
		}
		switch rr.Type {
		case TypeA:
			rr.IP = net.IP(append([]byte(nil), data[rdStart:rdStart+4]...))
		case TypeAAAA:
			rr.IP = net.IP(append([]byte(nil), data[rdStart:rdStart+16]...))
		case TypeCNAME:
			target, _, err := decodeName(data, rdStart)
			if err != nil {
				return DNSPacket{}, err
			}
			rr.Target = target
		case TypeMX:
			rr.Preference = binary.BigEndian.Uint16(data[rdStart : rdStart+2])
			target, _, err := decodeName(data, rdStart+2)
			if err != nil {
				return DNSPacket{}, err
			}
			rr.Target = target
		case TypeTXT:
			pos := rdStart
			end := rdStart + rdLen
			for pos < end {
				l := int(data[pos])
				pos++
				rr.TXT = append(rr.TXT, string(data[pos:pos+l]))
				pos += l
			}
		}
		off = rdStart + rdLen
		p.Answers = append(p.Answers, rr)
	}
	return p, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	pkt := DNSPacket{
		Header: DNSHeader{ID: 0xABCD, Flags: 0x8180},
		Questions: []DNSQuestion{
			{Name: "www.example.com", Type: TypeA, Class: ClassIN},
		},
		Answers: []DNSRecord{
			{Name: "www.example.com", Type: TypeCNAME, Class: ClassIN, TTL: 300, Target: "edge.cdn.example.com"},
			{Name: "edge.cdn.example.com", Type: TypeA, Class: ClassIN, TTL: 60, IP: net.ParseIP("93.184.216.34")},
			{Name: "edge.cdn.example.com", Type: TypeAAAA, Class: ClassIN, TTL: 60, IP: net.ParseIP("2606:2800:220:1:248:1893:25c8:1946")},
			{Name: "example.com", Type: TypeMX, Class: ClassIN, TTL: 600, Preference: 10, Target: "mail.example.com"},
			{Name: "example.com", Type: TypeTXT, Class: ClassIN, TTL: 120, TXT: []string{"v=spf1 include:_spf.example.com ~all", "k=rsa"}},
		},
	}

	rawComp, err := EncodePacket(pkt, true)
	assert(err == nil, "encode compressed")
	rawFull, err := EncodePacket(pkt, false)
	assert(err == nil, "encode uncompressed")
	assert(len(rawComp) < len(rawFull), "compression must reduce packet size")

	dec, err := DecodePacket(rawComp)
	assert(err == nil, "decode compressed")
	assert(dec.Header.ID == 0xABCD && dec.Header.Flags == 0x8180, "header")
	assert(len(dec.Questions) == 1 && dec.Questions[0].Name == "www.example.com", "question")
	assert(len(dec.Answers) == 5, "answers count")
	assert(dec.Answers[0].Target == "edge.cdn.example.com", "CNAME target")
	assert(dec.Answers[1].IP.String() == "93.184.216.34", "A ip")
	assert(dec.Answers[2].IP.Equal(net.ParseIP("2606:2800:220:1:248:1893:25c8:1946")), "AAAA ip")
	assert(dec.Answers[3].Preference == 10 && dec.Answers[3].Target == "mail.example.com", "MX")
	assert(len(dec.Answers[4].TXT) == 2 && dec.Answers[4].TXT[1] == "k=rsa", "TXT")

	// Loop detection test: pointer pointing to itself
	bad := []byte{0xC0, 0x00}
	_, _, err = decodeName(bad, 0)
	assert(err != nil, "pointer loop must fail")

	fmt.Println("OK: projects/p058_dns_wire_codec")
}
