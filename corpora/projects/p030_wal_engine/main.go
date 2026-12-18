package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
)

const (
	recPut        byte = 1
	recDelete     byte = 2
	recCheckpoint byte = 3
	walHeaderSize      = 4 + 8 + 1 + 4 // crc32 + lsn + type + payloadLen
)

type walRecord struct {
	lsn     uint64
	recType byte
	key     string
	val     string
}

type walEngine struct {
	buf       bytes.Buffer
	nextLSN   uint64
	state     map[string]string
	lastCkpt  uint64
	recovered int
}

func newWALEngine() *walEngine {
	return &walEngine{state: make(map[string]string)}
}

func encodePayload(key, val string) []byte {
	b := make([]byte, 4+len(key)+4+len(val))
	binary.LittleEndian.PutUint32(b[0:4], uint32(len(key)))
	copy(b[4:4+len(key)], key)
	off := 4 + len(key)
	binary.LittleEndian.PutUint32(b[off:off+4], uint32(len(val)))
	copy(b[off+4:], val)
	return b
}

func decodePayload(p []byte) (string, string, bool) {
	if len(p) < 8 {
		return "", "", false
	}
	kl := int(binary.LittleEndian.Uint32(p[0:4]))
	if 4+kl+4 > len(p) {
		return "", "", false
	}
	key := string(p[4 : 4+kl])
	vl := int(binary.LittleEndian.Uint32(p[4+kl : 8+kl]))
	if 8+kl+vl != len(p) {
		return "", "", false
	}
	val := string(p[8+kl : 8+kl+vl])
	return key, val, true
}

func (w *walEngine) appendRaw(recType byte, payload []byte) uint64 {
	w.nextLSN++
	lsn := w.nextLSN
	body := make([]byte, 8+1+4+len(payload))
	binary.LittleEndian.PutUint64(body[0:8], lsn)
	body[8] = recType
	binary.LittleEndian.PutUint32(body[9:13], uint32(len(payload)))
	copy(body[13:], payload)
	sum := crc32.ChecksumIEEE(body)

	var crcBuf [4]byte
	binary.LittleEndian.PutUint32(crcBuf[:], sum)
	w.buf.Write(crcBuf[:])
	w.buf.Write(body)
	return lsn
}

func (w *walEngine) Put(key, val string) uint64 {
	lsn := w.appendRaw(recPut, encodePayload(key, val))
	w.state[key] = val
	return lsn
}

func (w *walEngine) Delete(key string) uint64 {
	lsn := w.appendRaw(recDelete, encodePayload(key, ""))
	delete(w.state, key)
	return lsn
}

func (w *walEngine) Checkpoint() uint64 {
	// Serialize full snapshot into a checkpoint record and truncate old log.
	var snap bytes.Buffer
	var countBuf [4]byte
	binary.LittleEndian.PutUint32(countBuf[:], uint32(len(w.state)))
	snap.Write(countBuf[:])
	for k, v := range w.state {
		p := encodePayload(k, v)
		var lbuf [4]byte
		binary.LittleEndian.PutUint32(lbuf[:], uint32(len(p)))
		snap.Write(lbuf[:])
		snap.Write(p)
	}
	w.buf.Reset()
	lsn := w.appendRaw(recCheckpoint, snap.Bytes())
	w.lastCkpt = lsn
	return lsn
}

func recoverFromBytes(raw []byte) (*walEngine, int) {
	eng := newWALEngine()
	pos := 0
	validRecords := 0

	for pos+walHeaderSize <= len(raw) {
		wantCRC := binary.LittleEndian.Uint32(raw[pos : pos+4])
		lsn := binary.LittleEndian.Uint64(raw[pos+4 : pos+12])
		recType := raw[pos+12]
		plen := int(binary.LittleEndian.Uint32(raw[pos+13 : pos+17]))
		frameEnd := pos + walHeaderSize + plen
		if plen < 0 || frameEnd > len(raw) {
			break // truncated tail
		}
		gotCRC := crc32.ChecksumIEEE(raw[pos+4 : frameEnd])
		if gotCRC != wantCRC {
			break // corrupted frame
		}
		payload := raw[pos+walHeaderSize : frameEnd]
		switch recType {
		case recPut:
			k, v, ok := decodePayload(payload)
			if !ok {
				goto done
			}
			eng.state[k] = v
		case recDelete:
			k, _, ok := decodePayload(payload)
			if !ok {
				goto done
			}
			delete(eng.state, k)
		case recCheckpoint:
			if len(payload) < 4 {
				goto done
			}
			cnt := int(binary.LittleEndian.Uint32(payload[0:4]))
			off := 4
			eng.state = make(map[string]string, cnt)
			for i := 0; i < cnt; i++ {
				if off+4 > len(payload) {
					goto done
				}
				el := int(binary.LittleEndian.Uint32(payload[off : off+4]))
				off += 4
				if off+el > len(payload) {
					goto done
				}
				k, v, ok := decodePayload(payload[off : off+el])
				if !ok {
					goto done
				}
				eng.state[k] = v
				off += el
			}
			eng.lastCkpt = lsn
		default:
			goto done
		}
		if lsn > eng.nextLSN {
			eng.nextLSN = lsn
		}
		pos = frameEnd
		validRecords++
	}
done:
	eng.buf.Write(raw[:pos])
	eng.recovered = validRecords
	return eng, pos
}

func main() {
	w := newWALEngine()
	for i := 0; i < 20; i++ {
		w.Put(fmt.Sprintf("k%02d", i), fmt.Sprintf("v%02d", i))
	}
	w.Delete("k05")
	w.Delete("k12")
	ckptLSN := w.Checkpoint()
	if ckptLSN == 0 {
		panic("checkpoint LSN should be non-zero")
	}
	w.Put("k05", "restored")
	w.Put("k20", "after_ckpt")
	w.Delete("k00")

	// Simulate crash with partial/corrupted trailing write.
	raw := append([]byte(nil), w.buf.Bytes()...)
	validLen := len(raw)
	corrupt := append(raw, 0xde, 0xad, 0xbe, 0xef, 0x01, 0x02, 0x03)

	rec, consumed := recoverFromBytes(corrupt)
	if consumed != validLen {
		panic(fmt.Sprintf("consumed %d != validLen %d", consumed, validLen))
	}
	if rec.recovered != 4 { // 1 checkpoint + 3 post-checkpoint records
		panic(fmt.Sprintf("expected 4 recovered records, got %d", rec.recovered))
	}
	if len(rec.state) != len(w.state) {
		panic("recovered state size mismatch")
	}
	for k, v := range w.state {
		if rec.state[k] != v {
			panic(fmt.Sprintf("state mismatch for %s: got %q want %q", k, rec.state[k], v))
		}
	}

	// Simulate bit-flip corruption in the last record.
	bitFlip := append([]byte(nil), w.buf.Bytes()...)
	bitFlip[len(bitFlip)-1] ^= 0xFF
	rec2, _ := recoverFromBytes(bitFlip)
	if rec2.recovered != 3 {
		panic(fmt.Sprintf("expected 3 records before corrupted tail, got %d", rec2.recovered))
	}
	if rec2.state["k00"] != "v00" {
		panic("corrupted delete should not have been applied")
	}

	fmt.Println("OK: projects/p030_wal_engine")
}
