package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

const (
	OpCont   byte = 0x0
	OpText   byte = 0x1
	OpBinary byte = 0x2
	OpClose  byte = 0x8
	OpPing   byte = 0x9
	OpPong   byte = 0xA
)

type Frame struct {
	Fin     bool
	Opcode  byte
	Masked  bool
	MaskKey [4]byte
	Payload []byte
}

func WriteFrame(w io.Writer, f Frame) error {
	var hdr [14]byte
	n := 2
	if f.Fin {
		hdr[0] |= 0x80
	}
	hdr[0] |= f.Opcode & 0x0F

	plen := uint64(len(f.Payload))
	if f.Masked {
		hdr[1] |= 0x80
	}
	switch {
	case plen < 126:
		hdr[1] |= byte(plen)
	case plen <= 0xFFFF:
		hdr[1] |= 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(plen))
		n = 4
	default:
		hdr[1] |= 127
		binary.BigEndian.PutUint64(hdr[2:10], plen)
		n = 10
	}

	var payload []byte
	if f.Masked {
		key := f.MaskKey
		if key == ([4]byte{}) {
			_, _ = rand.Read(key[:])
		}
		copy(hdr[n:n+4], key[:])
		n += 4
		payload = make([]byte, len(f.Payload))
		for i, b := range f.Payload {
			payload[i] = b ^ key[i%4]
		}
	} else {
		payload = f.Payload
	}

	if _, err := w.Write(hdr[:n]); err != nil {
		return err
	}
	if len(payload) > 0 {
		if _, err := w.Write(payload); err != nil {
			return err
		}
	}
	return nil
}

func ReadFrame(r io.Reader) (Frame, error) {
	var b2 [2]byte
	if _, err := io.ReadFull(r, b2[:]); err != nil {
		return Frame{}, err
	}
	f := Frame{
		Fin:    b2[0]&0x80 != 0,
		Opcode: b2[0] & 0x0F,
		Masked: b2[1]&0x80 != 0,
	}
	plen := uint64(b2[1] & 0x7F)
	switch plen {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return Frame{}, err
		}
		plen = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return Frame{}, err
		}
		plen = binary.BigEndian.Uint64(ext[:])
	}
	if f.Masked {
		if _, err := io.ReadFull(r, f.MaskKey[:]); err != nil {
			return Frame{}, err
		}
	}
	f.Payload = make([]byte, plen)
	if plen > 0 {
		if _, err := io.ReadFull(r, f.Payload); err != nil {
			return Frame{}, err
		}
	}
	if f.Masked {
		for i := range f.Payload {
			f.Payload[i] ^= f.MaskKey[i%4]
		}
	}
	return f, nil
}

func BuildClosePayload(code uint16, reason string) []byte {
	out := make([]byte, 2+len(reason))
	binary.BigEndian.PutUint16(out[:2], code)
	copy(out[2:], reason)
	return out
}

func ParseClosePayload(p []byte) (uint16, string) {
	if len(p) < 2 {
		return 0, ""
	}
	return binary.BigEndian.Uint16(p[:2]), string(p[2:])
}

func runServer(conn net.Conn, done chan<- error) {
	defer conn.Close()
	var msgBuf bytes.Buffer
	var msgOp byte
	inFrag := false

	for {
		f, err := ReadFrame(conn)
		if err != nil {
			done <- err
			return
		}
		switch f.Opcode {
		case OpPing:
			if err := WriteFrame(conn, Frame{Fin: true, Opcode: OpPong, Payload: f.Payload}); err != nil {
				done <- err
				return
			}
		case OpClose:
			code, reason := ParseClosePayload(f.Payload)
			_ = WriteFrame(conn, Frame{Fin: true, Opcode: OpClose, Payload: BuildClosePayload(code, "bye:"+reason)})
			done <- nil
			return
		case OpText, OpBinary:
			if inFrag {
				done <- fmt.Errorf("unexpected new message during fragmentation")
				return
			}
			msgOp = f.Opcode
			msgBuf.Reset()
			msgBuf.Write(f.Payload)
			if f.Fin {
				if err := WriteFrame(conn, Frame{Fin: true, Opcode: msgOp, Payload: append([]byte(nil), msgBuf.Bytes()...)}); err != nil {
					done <- err
					return
				}
			} else {
				inFrag = true
			}
		case OpCont:
			if !inFrag {
				done <- fmt.Errorf("unexpected continuation frame")
				return
			}
			msgBuf.Write(f.Payload)
			if f.Fin {
				inFrag = false
				if err := WriteFrame(conn, Frame{Fin: true, Opcode: msgOp, Payload: append([]byte(nil), msgBuf.Bytes()...)}); err != nil {
					done <- err
					return
				}
			}
		}
	}
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	cConn, sConn := net.Pipe()
	done := make(chan error, 1)
	go runServer(sConn, done)
	defer cConn.Close()

	// 1. Fragmented masked text message with interleaved Ping control frame
	assert(WriteFrame(cConn, Frame{Fin: false, Opcode: OpText, Masked: true, Payload: []byte("hello ")} ) == nil, "frag1")
	assert(WriteFrame(cConn, Frame{Fin: true, Opcode: OpPing, Masked: true, Payload: []byte("hb-1")}) == nil, "ping")
	pong, err := ReadFrame(cConn)
	assert(err == nil && pong.Opcode == OpPong && string(pong.Payload) == "hb-1", "pong response")

	assert(WriteFrame(cConn, Frame{Fin: true, Opcode: OpCont, Masked: true, Payload: []byte("websocket!")}) == nil, "frag2")
	echo, err := ReadFrame(cConn)
	assert(err == nil && echo.Opcode == OpText && string(echo.Payload) == "hello websocket!", "reassembled echo")

	// 2. Medium 16-bit extended payload (1000 bytes)
	med := bytes.Repeat([]byte{0x5A}, 1000)
	assert(WriteFrame(cConn, Frame{Fin: true, Opcode: OpBinary, Masked: true, Payload: med}) == nil, "write med")
	echo, err = ReadFrame(cConn)
	assert(err == nil && echo.Opcode == OpBinary && bytes.Equal(echo.Payload, med), "med echo")

	// 3. Large 64-bit extended payload (70000 bytes)
	big := make([]byte, 70000)
	for i := range big {
		big[i] = byte(i * 31)
	}
	assert(WriteFrame(cConn, Frame{Fin: true, Opcode: OpBinary, Masked: true, Payload: big}) == nil, "write big")
	echo, err = ReadFrame(cConn)
	assert(err == nil && echo.Opcode == OpBinary && bytes.Equal(echo.Payload, big), "big echo")

	// 4. Close handshake
	assert(WriteFrame(cConn, Frame{Fin: true, Opcode: OpClose, Masked: true, Payload: BuildClosePayload(1000, "done")}) == nil, "write close")
	cl, err := ReadFrame(cConn)
	assert(err == nil && cl.Opcode == OpClose, "read close")
	code, reason := ParseClosePayload(cl.Payload)
	assert(code == 1000 && reason == "bye:done", "close payload")

	assert(<-done == nil, "server clean exit")
	fmt.Println("OK: projects/p059_websocket_frame")
}
