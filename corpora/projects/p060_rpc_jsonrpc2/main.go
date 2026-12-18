package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"sync"
)

const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603
)

type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
	ID      json.RawMessage `json:"id,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
	ID      json.RawMessage `json:"id"`
}

type HandlerFunc func(params json.RawMessage) (any, *RPCError)

type Server struct {
	mu       sync.RWMutex
	handlers map[string]HandlerFunc
}

func NewServer() *Server {
	return &Server{handlers: make(map[string]HandlerFunc)}
}

func (s *Server) Register(method string, h HandlerFunc) {
	s.mu.Lock()
	s.handlers[method] = h
	s.mu.Unlock()
}

func (s *Server) handleOne(req RPCRequest) (RPCResponse, bool) {
	isNotify := len(req.ID) == 0
	if req.JSONRPC != "2.0" || req.Method == "" {
		if isNotify {
			return RPCResponse{}, false
		}
		return RPCResponse{JSONRPC: "2.0", Error: &RPCError{Code: CodeInvalidRequest, Message: "invalid request"}, ID: req.ID}, true
	}
	s.mu.RLock()
	h, ok := s.handlers[req.Method]
	s.mu.RUnlock()
	if !ok {
		if isNotify {
			return RPCResponse{}, false
		}
		return RPCResponse{JSONRPC: "2.0", Error: &RPCError{Code: CodeMethodNotFound, Message: "method not found"}, ID: req.ID}, true
	}
	res, rpcErr := h(req.Params)
	if isNotify {
		return RPCResponse{}, false
	}
	if rpcErr != nil {
		return RPCResponse{JSONRPC: "2.0", Error: rpcErr, ID: req.ID}, true
	}
	return RPCResponse{JSONRPC: "2.0", Result: res, ID: req.ID}, true
}

func (s *Server) ServeConn(conn net.Conn) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	w := bufio.NewWriter(conn)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		if line[0] == '[' {
			var batch []RPCRequest
			if err := json.Unmarshal(line, &batch); err != nil {
				resp := RPCResponse{JSONRPC: "2.0", Error: &RPCError{Code: CodeParseError, Message: "parse error"}, ID: json.RawMessage("null")}
				b, _ := json.Marshal(resp)
				_, _ = w.Write(append(b, '\n'))
				_ = w.Flush()
				continue
			}
			if len(batch) == 0 {
				resp := RPCResponse{JSONRPC: "2.0", Error: &RPCError{Code: CodeInvalidRequest, Message: "empty batch"}, ID: json.RawMessage("null")}
				b, _ := json.Marshal(resp)
				_, _ = w.Write(append(b, '\n'))
				_ = w.Flush()
				continue
			}
			var responses []RPCResponse
			for _, req := range batch {
				if resp, send := s.handleOne(req); send {
					responses = append(responses, resp)
				}
			}
			if len(responses) > 0 {
				b, _ := json.Marshal(responses)
				_, _ = w.Write(append(b, '\n'))
				_ = w.Flush()
			}
			continue
		}

		var req RPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			resp := RPCResponse{JSONRPC: "2.0", Error: &RPCError{Code: CodeParseError, Message: "parse error"}, ID: json.RawMessage("null")}
			b, _ := json.Marshal(resp)
			_, _ = w.Write(append(b, '\n'))
			_ = w.Flush()
			continue
		}
		if resp, send := s.handleOne(req); send {
			b, _ := json.Marshal(resp)
			_, _ = w.Write(append(b, '\n'))
			_ = w.Flush()
		}
	}
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	srv := NewServer()
	var notifyCount int
	var mu sync.Mutex

	srv.Register("math.add", func(params json.RawMessage) (any, *RPCError) {
		var nums []int
		if err := json.Unmarshal(params, &nums); err != nil || len(nums) != 2 {
			return nil, &RPCError{Code: CodeInvalidParams, Message: "expected 2 ints"}
		}
		return nums[0] + nums[1], nil
	})
	srv.Register("math.div", func(params json.RawMessage) (any, *RPCError) {
		var p struct {
			A int `json:"a"`
			B int `json:"b"`
		}
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &RPCError{Code: CodeInvalidParams, Message: "invalid params"}
		}
		if p.B == 0 {
			return nil, &RPCError{Code: CodeInternalError, Message: "division by zero"}
		}
		return p.A / p.B, nil
	})
	srv.Register("event.ping", func(params json.RawMessage) (any, *RPCError) {
		mu.Lock()
		notifyCount++
		mu.Unlock()
		return "ok", nil
	})

	cConn, sConn := net.Pipe()
	done := make(chan struct{})
	go func() {
		srv.ServeConn(sConn)
		close(done)
	}()

	r := bufio.NewReader(cConn)
	sendRaw := func(s string) {
		_, err := cConn.Write([]byte(s + "\n"))
		assert(err == nil, "write raw")
	}
	readLine := func() []byte {
		line, err := r.ReadBytes('\n')
		assert(err == nil, "read line")
		return bytes.TrimSpace(line)
	}

	// 1. Single call
	sendRaw(`{"jsonrpc":"2.0","method":"math.add","params":[17,25],"id":1}`)
	var resp RPCResponse
	assert(json.Unmarshal(readLine(), &resp) == nil, "unmarshal single")
	assert(resp.Error == nil && resp.Result.(float64) == 42 && string(resp.ID) == "1", "add result")

	// 2. Notification (produces no response) followed by error call
	sendRaw(`{"jsonrpc":"2.0","method":"event.ping"}`)
	sendRaw(`{"jsonrpc":"2.0","method":"math.div","params":{"a":10,"b":0},"id":"d1"}`)
	assert(json.Unmarshal(readLine(), &resp) == nil, "unmarshal div err")
	assert(resp.Error != nil && resp.Error.Code == CodeInternalError && string(resp.ID) == `"d1"`, "div zero err")

	// 3. Parse error
	sendRaw(`{"jsonrpc": broken`)
	assert(json.Unmarshal(readLine(), &resp) == nil, "unmarshal parse err")
	assert(resp.Error != nil && resp.Error.Code == CodeParseError, "parse error code")

	// 4. Batch request (2 calls, 1 notification, 1 unknown method)
	sendRaw(`[{"jsonrpc":"2.0","method":"math.add","params":[1,2],"id":10},{"jsonrpc":"2.0","method":"event.ping"},{"jsonrpc":"2.0","method":"no.such","id":11},{"jsonrpc":"2.0","method":"math.div","params":{"a":20,"b":4},"id":12}]`)
	var batchResp []RPCResponse
	assert(json.Unmarshal(readLine(), &batchResp) == nil, "unmarshal batch")
	assert(len(batchResp) == 3, "batch excludes notification")
	assert(batchResp[0].Result.(float64) == 3, "batch[0]")
	assert(batchResp[1].Error != nil && batchResp[1].Error.Code == CodeMethodNotFound, "batch[1] not found")
	assert(batchResp[2].Result.(float64) == 5, "batch[2]")

	_ = cConn.Close()
	<-done

	mu.Lock()
	assert(notifyCount == 2, "two notifications processed")
	mu.Unlock()

	fmt.Println("OK: projects/p060_rpc_jsonrpc2")
}
