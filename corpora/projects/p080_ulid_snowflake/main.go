package main

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"strings"
	"sync"
)

// --- 1. ULID (Crockford Base32, 48-bit ms timestamp + 80-bit monotonic entropy) ---

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

var crockfordInv [256]int8

func init() {
	for i := range crockfordInv {
		crockfordInv[i] = -1
	}
	for i := 0; i < len(crockford); i++ {
		crockfordInv[crockford[i]] = int8(i)
	}
}

type ULIDGen struct {
	mu      sync.Mutex
	lastMs  uint64
	lastRnd [10]byte
}

func (g *ULIDGen) Next(ms uint64) string {
	g.mu.Lock()
	defer g.mu.Unlock()

	if ms == g.lastMs {
		// Increment 80-bit big-endian randomness by 1
		for i := 9; i >= 0; i-- {
			g.lastRnd[i]++
			if g.lastRnd[i] != 0 {
				break
			}
		}
	} else {
		g.lastMs = ms
		_, _ = rand.Read(g.lastRnd[:])
		g.lastRnd[0] &= 0x7F // leave headroom for monotonic increments
	}

	var raw [16]byte
	raw[0] = byte(ms >> 40)
	raw[1] = byte(ms >> 32)
	raw[2] = byte(ms >> 24)
	raw[3] = byte(ms >> 16)
	raw[4] = byte(ms >> 8)
	raw[5] = byte(ms)
	copy(raw[6:], g.lastRnd[:])

	return encodeULID(raw)
}

func encodeULID(b [16]byte) string {
	var dst [26]byte
	// Timestamp (48 bits -> 10 base32 chars)
	dst[0] = crockford[(b[0]&224)>>5]
	dst[1] = crockford[b[0]&31]
	dst[2] = crockford[(b[1]&248)>>3]
	dst[3] = crockford[((b[1]&7)<<2)|((b[2]&192)>>6)]
	dst[4] = crockford[(b[2]&62)>>1]
	dst[5] = crockford[((b[2]&1)<<4)|((b[3]&240)>>4)]
	dst[6] = crockford[((b[3]&15)<<1)|((b[4]&128)>>7)]
	dst[7] = crockford[(b[4]&124)>>2]
	dst[8] = crockford[((b[4]&3)<<3)|((b[5]&224)>>5)]
	dst[9] = crockford[b[5]&31]

	// Randomness (80 bits -> 16 base32 chars, 2 groups of 40 bits -> 8 chars)
	for grp := 0; grp < 2; grp++ {
		s := b[6+grp*5:]
		d := dst[10+grp*8:]
		d[0] = crockford[(s[0]&248)>>3]
		d[1] = crockford[((s[0]&7)<<2)|((s[1]&192)>>6)]
		d[2] = crockford[(s[1]&62)>>1]
		d[3] = crockford[((s[1]&1)<<4)|((s[2]&240)>>4)]
		d[4] = crockford[((s[2]&15)<<1)|((s[3]&128)>>7)]
		d[5] = crockford[(s[3]&124)>>2]
		d[6] = crockford[((s[3]&3)<<3)|((s[4]&224)>>5)]
		d[7] = crockford[s[4]&31]
	}
	return string(dst[:])
}

func DecodeULIDTimestamp(id string) uint64 {
	var ts uint64
	for i := 0; i < 10; i++ {
		ts = (ts << 5) | uint64(crockfordInv[id[i]])
	}
	return ts
}

// --- 2. Snowflake (41-bit ms since epoch | 10-bit node | 12-bit seq) ---

const snowflakeEpoch int64 = 1700000000000

type SnowflakeGen struct {
	mu     sync.Mutex
	nodeID int64
	lastMs int64
	seq    int64
}

func NewSnowflakeGen(nodeID int64) *SnowflakeGen {
	return &SnowflakeGen{nodeID: nodeID & 0x3FF}
}

func (g *SnowflakeGen) Next(ms int64) int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ms == g.lastMs {
		g.seq = (g.seq + 1) & 0xFFF
		if g.seq == 0 {
			ms++
			g.lastMs = ms
		}
	} else {
		g.lastMs = ms
		g.seq = 0
	}
	return ((ms - snowflakeEpoch) << 22) | (g.nodeID << 12) | g.seq
}

func DecodeSnowflake(id int64) (ms, nodeID, seq int64) {
	ms = (id >> 22) + snowflakeEpoch
	nodeID = (id >> 12) & 0x3FF
	seq = id & 0xFFF
	return
}

// --- 3. UUIDv7 (RFC 9562: 48-bit ms | ver 7 | 12-bit monotonic seq | var 10 | 62-bit rand) ---

type UUIDv7Gen struct {
	mu     sync.Mutex
	lastMs uint64
	seq    uint16
}

func (g *UUIDv7Gen) Next(ms uint64) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ms == g.lastMs {
		g.seq = (g.seq + 1) & 0x0FFF
	} else {
		g.lastMs = ms
		g.seq = 0
	}
	var b [16]byte
	b[0] = byte(ms >> 40)
	b[1] = byte(ms >> 32)
	b[2] = byte(ms >> 24)
	b[3] = byte(ms >> 16)
	b[4] = byte(ms >> 8)
	b[5] = byte(ms)
	b[6] = 0x70 | byte((g.seq>>8)&0x0F)
	b[7] = byte(g.seq & 0xFF)
	_, _ = rand.Read(b[8:])
	b[8] = (b[8] & 0x3F) | 0x80 // RFC 4122 variant 10xx

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		binary.BigEndian.Uint32(b[0:4]),
		binary.BigEndian.Uint16(b[4:6]),
		binary.BigEndian.Uint16(b[6:8]),
		binary.BigEndian.Uint16(b[8:10]),
		b[10:16],
	)
}

func DecodeUUIDv7Timestamp(u string) (uint64, byte, byte) {
	hexStr := strings.ReplaceAll(u, "-", "")
	var b [16]byte
	for i := 0; i < 16; i++ {
		_, _ = fmt.Sscanf(hexStr[i*2:i*2+2], "%02x", &b[i])
	}
	ts := (uint64(b[0]) << 40) | (uint64(b[1]) << 32) | (uint64(b[2]) << 24) |
		(uint64(b[3]) << 16) | (uint64(b[4]) << 8) | uint64(b[5])
	ver := b[6] >> 4
	variant := b[8] >> 6
	return ts, ver, variant
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	baseMs := uint64(1735689600123)

	// 1. ULID monotonicity & timestamp decoding (same ms + advancing ms)
	ug := &ULIDGen{}
	var prevULID string
	for i := 0; i < 100; i++ {
		ts := baseMs + uint64(i/10)
		id := ug.Next(ts)
		assert(len(id) == 26, "ULID length 26")
		assert(DecodeULIDTimestamp(id) == ts, "ULID timestamp decode")
		if prevULID != "" {
			assert(id > prevULID, "ULID strictly monotonic")
		}
		prevULID = id
	}

	// 2. Snowflake monotonicity & field decoding
	sg := NewSnowflakeGen(371)
	var prevSF int64
	for i := 0; i < 100; i++ {
		ts := int64(baseMs) + int64(i/10)
		id := sg.Next(ts)
		assert(id > prevSF, "Snowflake strictly monotonic")
		gotMs, gotNode, gotSeq := DecodeSnowflake(id)
		assert(gotMs == ts && gotNode == 371 && gotSeq == int64(i%10), "Snowflake decode")
		prevSF = id
	}

	// 3. UUIDv7 monotonicity, version/variant & timestamp decoding
	vg := &UUIDv7Gen{}
	var prevU7 string
	for i := 0; i < 100; i++ {
		ts := baseMs + uint64(i/10)
		id := vg.Next(ts)
		assert(len(id) == 36, "UUIDv7 length 36")
		gotMs, ver, variant := DecodeUUIDv7Timestamp(id)
		assert(gotMs == ts && ver == 7 && variant == 2, "UUIDv7 fields")
		if prevU7 != "" {
			assert(id > prevU7, "UUIDv7 strictly monotonic")
		}
		prevU7 = id
	}

	fmt.Println("OK: projects/p080_ulid_snowflake")
}
