package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
)

type RespType byte

const (
	RespSimple RespType = '+'
	RespError  RespType = '-'
	RespInt    RespType = ':'
	RespBulk   RespType = '$'
	RespArray  RespType = '*'
)

type RespValue struct {
	Type  RespType
	Str   string
	Int   int64
	Null  bool
	Array []RespValue
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}

func ReadRESP(r *bufio.Reader) (RespValue, error) {
	prefix, err := r.ReadByte()
	if err != nil {
		return RespValue{}, err
	}
	line, err := readLine(r)
	if err != nil {
		return RespValue{}, err
	}
	switch RespType(prefix) {
	case RespSimple, RespError:
		return RespValue{Type: RespType(prefix), Str: line}, nil
	case RespInt:
		n, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return RespValue{}, err
		}
		return RespValue{Type: RespInt, Int: n}, nil
	case RespBulk:
		n, err := strconv.Atoi(line)
		if err != nil {
			return RespValue{}, err
		}
		if n < 0 {
			return RespValue{Type: RespBulk, Null: true}, nil
		}
		buf := make([]byte, n+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return RespValue{}, err
		}
		return RespValue{Type: RespBulk, Str: string(buf[:n])}, nil
	case RespArray:
		n, err := strconv.Atoi(line)
		if err != nil {
			return RespValue{}, err
		}
		if n < 0 {
			return RespValue{Type: RespArray, Null: true}, nil
		}
		arr := make([]RespValue, n)
		for i := 0; i < n; i++ {
			v, err := ReadRESP(r)
			if err != nil {
				return RespValue{}, err
			}
			arr[i] = v
		}
		return RespValue{Type: RespArray, Array: arr}, nil
	default:
		return RespValue{}, fmt.Errorf("unknown RESP prefix: %q", prefix)
	}
}

func WriteRESP(w *bufio.Writer, v RespValue) error {
	switch v.Type {
	case RespSimple:
		_, err := fmt.Fprintf(w, "+%s\r\n", v.Str)
		return err
	case RespError:
		_, err := fmt.Fprintf(w, "-%s\r\n", v.Str)
		return err
	case RespInt:
		_, err := fmt.Fprintf(w, ":%d\r\n", v.Int)
		return err
	case RespBulk:
		if v.Null {
			_, err := w.WriteString("$-1\r\n")
			return err
		}
		_, err := fmt.Fprintf(w, "$%d\r\n%s\r\n", len(v.Str), v.Str)
		return err
	case RespArray:
		if v.Null {
			_, err := w.WriteString("*-1\r\n")
			return err
		}
		if _, err := fmt.Fprintf(w, "*%d\r\n", len(v.Array)); err != nil {
			return err
		}
		for _, item := range v.Array {
			if err := WriteRESP(w, item); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("invalid RESP type")
	}
}

type RedisServer struct {
	mu    sync.RWMutex
	kv    map[string]string
	lists map[string][]string
	ln    net.Listener
	wg    sync.WaitGroup
}

func NewRedisServer() (*RedisServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &RedisServer{
		kv:    make(map[string]string),
		lists: make(map[string][]string),
		ln:    ln,
	}
	s.wg.Add(1)
	go s.acceptLoop()
	return s, nil
}

func (s *RedisServer) Addr() string { return s.ln.Addr().String() }

func (s *RedisServer) Close() {
	_ = s.ln.Close()
	s.wg.Wait()
}

func (s *RedisServer) acceptLoop() {
	defer s.wg.Done()
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.wg.Add(1)
		go s.handleConn(conn)
	}
}

func (s *RedisServer) handleConn(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	for {
		req, err := ReadRESP(r)
		if err != nil {
			return
		}
		resp := s.exec(req)
		if err := WriteRESP(w, resp); err != nil {
			return
		}
		if err := w.Flush(); err != nil {
			return
		}
	}
}

func (s *RedisServer) exec(req RespValue) RespValue {
	if req.Type != RespArray || len(req.Array) == 0 {
		return RespValue{Type: RespError, Str: "ERR invalid command"}
	}
	cmd := strings.ToUpper(req.Array[0].Str)
	args := req.Array[1:]

	switch cmd {
	case "PING":
		if len(args) == 1 {
			return RespValue{Type: RespBulk, Str: args[0].Str}
		}
		return RespValue{Type: RespSimple, Str: "PONG"}
	case "SET":
		if len(args) != 2 {
			return RespValue{Type: RespError, Str: "ERR wrong number of arguments for SET"}
		}
		s.mu.Lock()
		delete(s.lists, args[0].Str)
		s.kv[args[0].Str] = args[1].Str
		s.mu.Unlock()
		return RespValue{Type: RespSimple, Str: "OK"}
	case "GET":
		if len(args) != 1 {
			return RespValue{Type: RespError, Str: "ERR wrong number of arguments for GET"}
		}
		s.mu.RLock()
		v, ok := s.kv[args[0].Str]
		s.mu.RUnlock()
		if !ok {
			return RespValue{Type: RespBulk, Null: true}
		}
		return RespValue{Type: RespBulk, Str: v}
	case "INCR":
		if len(args) != 1 {
			return RespValue{Type: RespError, Str: "ERR wrong number of arguments for INCR"}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		var n int64
		if cur, ok := s.kv[args[0].Str]; ok {
			var err error
			n, err = strconv.ParseInt(cur, 10, 64)
			if err != nil {
				return RespValue{Type: RespError, Str: "ERR value is not an integer"}
			}
		}
		n++
		s.kv[args[0].Str] = strconv.FormatInt(n, 10)
		return RespValue{Type: RespInt, Int: n}
	case "LPUSH":
		if len(args) < 2 {
			return RespValue{Type: RespError, Str: "ERR wrong number of arguments for LPUSH"}
		}
		s.mu.Lock()
		key := args[0].Str
		delete(s.kv, key)
		lst := s.lists[key]
		for _, a := range args[1:] {
			lst = append([]string{a.Str}, lst...)
		}
		s.lists[key] = lst
		n := len(lst)
		s.mu.Unlock()
		return RespValue{Type: RespInt, Int: int64(n)}
	case "LRANGE":
		if len(args) != 3 {
			return RespValue{Type: RespError, Str: "ERR wrong number of arguments for LRANGE"}
		}
		start, err1 := strconv.Atoi(args[1].Str)
		stop, err2 := strconv.Atoi(args[2].Str)
		if err1 != nil || err2 != nil {
			return RespValue{Type: RespError, Str: "ERR invalid range"}
		}
		s.mu.RLock()
		lst := s.lists[args[0].Str]
		n := len(lst)
		if start < 0 {
			start = n + start
		}
		if stop < 0 {
			stop = n + stop
		}
		if start < 0 {
			start = 0
		}
		if stop >= n {
			stop = n - 1
		}
		var out []RespValue
		if start <= stop && start < n {
			for i := start; i <= stop; i++ {
				out = append(out, RespValue{Type: RespBulk, Str: lst[i]})
			}
		}
		s.mu.RUnlock()
		return RespValue{Type: RespArray, Array: out}
	case "DEL":
		s.mu.Lock()
		var deleted int64
		for _, a := range args {
			if _, ok := s.kv[a.Str]; ok {
				delete(s.kv, a.Str)
				deleted++
			}
			if _, ok := s.lists[a.Str]; ok {
				delete(s.lists, a.Str)
				deleted++
			}
		}
		s.mu.Unlock()
		return RespValue{Type: RespInt, Int: deleted}
	default:
		return RespValue{Type: RespError, Str: "ERR unknown command " + cmd}
	}
}

type RedisClient struct {
	conn net.Conn
	r    *bufio.Reader
	w    *bufio.Writer
}

func DialRedis(addr string) (*RedisClient, error) {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &RedisClient{conn: c, r: bufio.NewReader(c), w: bufio.NewWriter(c)}, nil
}

func (c *RedisClient) Do(parts ...string) (RespValue, error) {
	arr := make([]RespValue, len(parts))
	for i, p := range parts {
		arr[i] = RespValue{Type: RespBulk, Str: p}
	}
	if err := WriteRESP(c.w, RespValue{Type: RespArray, Array: arr}); err != nil {
		return RespValue{}, err
	}
	if err := c.w.Flush(); err != nil {
		return RespValue{}, err
	}
	return ReadRESP(c.r)
}

func (c *RedisClient) Close() { _ = c.conn.Close() }

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	srv, err := NewRedisServer()
	assert(err == nil, "start server")

	cli, err := DialRedis(srv.Addr())
	assert(err == nil, "dial server")

	v, err := cli.Do("PING")
	assert(err == nil && v.Type == RespSimple && v.Str == "PONG", "PING")

	v, err = cli.Do("SET", "greeting", "hello\r\nworld")
	assert(err == nil && v.Type == RespSimple && v.Str == "OK", "SET")

	v, err = cli.Do("GET", "greeting")
	assert(err == nil && v.Type == RespBulk && !v.Null && v.Str == "hello\r\nworld", "GET binary safe")

	v, err = cli.Do("GET", "missing")
	assert(err == nil && v.Type == RespBulk && v.Null, "GET missing nil")

	for i := int64(1); i <= 5; i++ {
		v, err = cli.Do("INCR", "counter")
		assert(err == nil && v.Type == RespInt && v.Int == i, "INCR")
	}

	v, err = cli.Do("LPUSH", "items", "a", "b", "c")
	assert(err == nil && v.Type == RespInt && v.Int == 3, "LPUSH")

	v, err = cli.Do("LRANGE", "items", "0", "-1")
	assert(err == nil && v.Type == RespArray && len(v.Array) == 3, "LRANGE len")
	assert(v.Array[0].Str == "c" && v.Array[1].Str == "b" && v.Array[2].Str == "a", "LRANGE order")

	v, err = cli.Do("DEL", "greeting", "items", "nonexistent")
	assert(err == nil && v.Type == RespInt && v.Int == 2, "DEL count")

	v, err = cli.Do("GET", "greeting")
	assert(err == nil && v.Null, "GET after DEL")

	cli.Close()
	srv.Close()
	fmt.Println("OK: projects/p057_resp_redis_srv")
}
