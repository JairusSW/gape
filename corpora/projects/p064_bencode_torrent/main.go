package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
)

func BencodeEncode(v any) ([]byte, error) {
	var buf bytes.Buffer
	if err := bencodeWrite(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func bencodeWrite(buf *bytes.Buffer, v any) error {
	switch x := v.(type) {
	case int:
		_, _ = fmt.Fprintf(buf, "i%de", x)
	case int64:
		_, _ = fmt.Fprintf(buf, "i%de", x)
	case string:
		_, _ = fmt.Fprintf(buf, "%d:%s", len(x), x)
	case []byte:
		_, _ = fmt.Fprintf(buf, "%d:", len(x))
		buf.Write(x)
	case []any:
		buf.WriteByte('l')
		for _, elem := range x {
			if err := bencodeWrite(buf, elem); err != nil {
				return err
			}
		}
		buf.WriteByte('e')
	case map[string]any:
		buf.WriteByte('d')
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			_, _ = fmt.Fprintf(buf, "%d:%s", len(k), k)
			if err := bencodeWrite(buf, x[k]); err != nil {
				return err
			}
		}
		buf.WriteByte('e')
	default:
		return fmt.Errorf("unsupported bencode type %T", v)
	}
	return nil
}

type decoder struct {
	data          []byte
	pos           int
	infoRawStart  int
	infoRawEnd    int
	captureInfo   bool
}

func BencodeDecode(data []byte) (any, []byte, error) {
	d := &decoder{data: data, captureInfo: true}
	v, err := d.parse(0)
	if err != nil {
		return nil, nil, err
	}
	if d.pos != len(data) {
		return nil, nil, fmt.Errorf("trailing bytes at %d", d.pos)
	}
	var infoRaw []byte
	if d.infoRawEnd > d.infoRawStart {
		infoRaw = data[d.infoRawStart:d.infoRawEnd]
	}
	return v, infoRaw, nil
}

func (d *decoder) parse(depth int) (any, error) {
	if d.pos >= len(d.data) {
		return nil, fmt.Errorf("unexpected eof")
	}
	switch d.data[d.pos] {
	case 'i':
		d.pos++
		end := bytes.IndexByte(d.data[d.pos:], 'e')
		if end < 0 {
			return nil, fmt.Errorf("unterminated int")
		}
		n, err := strconv.ParseInt(string(d.data[d.pos:d.pos+end]), 10, 64)
		if err != nil {
			return nil, err
		}
		d.pos += end + 1
		return n, nil
	case 'l':
		d.pos++
		var list []any
		for d.pos < len(d.data) && d.data[d.pos] != 'e' {
			elem, err := d.parse(depth + 1)
			if err != nil {
				return nil, err
			}
			list = append(list, elem)
		}
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("unterminated list")
		}
		d.pos++
		return list, nil
	case 'd':
		d.pos++
		m := make(map[string]any)
		for d.pos < len(d.data) && d.data[d.pos] != 'e' {
			kBytes, err := d.parseBytes()
			if err != nil {
				return nil, err
			}
			k := string(kBytes)
			valStart := d.pos
			val, err := d.parse(depth + 1)
			if err != nil {
				return nil, err
			}
			if depth == 0 && d.captureInfo && k == "info" {
				d.infoRawStart = valStart
				d.infoRawEnd = d.pos
			}
			m[k] = val
		}
		if d.pos >= len(d.data) {
			return nil, fmt.Errorf("unterminated dict")
		}
		d.pos++
		return m, nil
	default:
		return d.parseBytes()
	}
}

func (d *decoder) parseBytes() ([]byte, error) {
	colon := bytes.IndexByte(d.data[d.pos:], ':')
	if colon <= 0 {
		return nil, fmt.Errorf("invalid string length at %d", d.pos)
	}
	n, err := strconv.Atoi(string(d.data[d.pos : d.pos+colon]))
	if err != nil || n < 0 {
		return nil, fmt.Errorf("bad length")
	}
	d.pos += colon + 1
	if d.pos+n > len(d.data) {
		return nil, fmt.Errorf("truncated byte string")
	}
	out := append([]byte(nil), d.data[d.pos:d.pos+n]...)
	d.pos += n
	return out, nil
}

type TorrentMeta struct {
	Announce    string
	Name        string
	PieceLength int64
	Length      int64
	Pieces      [][20]byte
	InfoHash    [20]byte
}

func BuildTorrent(announce, name string, payload []byte, pieceLen int) ([]byte, [20]byte, error) {
	var piecesBuf bytes.Buffer
	for off := 0; off < len(payload); off += pieceLen {
		end := off + pieceLen
		if end > len(payload) {
			end = len(payload)
		}
		sum := sha1.Sum(payload[off:end])
		piecesBuf.Write(sum[:])
	}
	info := map[string]any{
		"name":         name,
		"piece length": int64(pieceLen),
		"length":       int64(len(payload)),
		"pieces":       piecesBuf.Bytes(),
	}
	infoBytes, err := BencodeEncode(info)
	if err != nil {
		return nil, [20]byte{}, err
	}
	infoHash := sha1.Sum(infoBytes)

	root := map[string]any{
		"announce":   announce,
		"created by": "go-ape-bencode",
		"info":       info,
	}
	torrentBytes, err := BencodeEncode(root)
	return torrentBytes, infoHash, err
}

func ParseTorrent(raw []byte) (TorrentMeta, error) {
	v, infoRaw, err := BencodeDecode(raw)
	if err != nil {
		return TorrentMeta{}, err
	}
	root := v.(map[string]any)
	info := root["info"].(map[string]any)
	piecesRaw := info["pieces"].([]byte)
	if len(piecesRaw)%20 != 0 {
		return TorrentMeta{}, fmt.Errorf("invalid pieces length")
	}
	var pieces [][20]byte
	for i := 0; i < len(piecesRaw); i += 20 {
		var h [20]byte
		copy(h[:], piecesRaw[i:i+20])
		pieces = append(pieces, h)
	}
	return TorrentMeta{
		Announce:    string(root["announce"].([]byte)),
		Name:        string(info["name"].([]byte)),
		PieceLength: info["piece length"].(int64),
		Length:      info["length"].(int64),
		Pieces:      pieces,
		InfoHash:    sha1.Sum(infoRaw),
	}, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Create deterministic 50KB payload split into 16KB pieces (4 pieces)
	payload := make([]byte, 50000)
	for i := range payload {
		payload[i] = byte((i*7 + 13) % 251)
	}

	rawTorrent, expectedHash, err := BuildTorrent("http://tracker.example.com:6969/announce", "archive.bin", payload, 16384)
	assert(err == nil, "build torrent")

	meta, err := ParseTorrent(rawTorrent)
	assert(err == nil, "parse torrent")
	assert(meta.Announce == "http://tracker.example.com:6969/announce", "announce")
	assert(meta.Name == "archive.bin", "name")
	assert(meta.Length == int64(len(payload)) && meta.PieceLength == 16384, "lengths")
	assert(len(meta.Pieces) == 4, "piece count")
	assert(meta.InfoHash == expectedHash && len(hex.EncodeToString(meta.InfoHash[:])) == 40, "infohash match")

	// Verify every piece hash against payload
	for i, ph := range meta.Pieces {
		start := i * int(meta.PieceLength)
		end := start + int(meta.PieceLength)
		if end > len(payload) {
			end = len(payload)
		}
		assert(sha1.Sum(payload[start:end]) == ph, "piece hash verify")
	}

	fmt.Println("OK: projects/p064_bencode_torrent")
}
