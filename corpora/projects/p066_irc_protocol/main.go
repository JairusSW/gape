package main

import (
	"fmt"
	"sort"
	"strings"
)

type IRCMessage struct {
	Prefix  string
	Command string
	Params  []string
}

func ParseIRC(line string) IRCMessage {
	line = strings.TrimRight(line, "\r\n")
	var msg IRCMessage
	if strings.HasPrefix(line, ":") {
		idx := strings.IndexByte(line, ' ')
		if idx < 0 {
			msg.Prefix = line[1:]
			return msg
		}
		msg.Prefix = line[1:idx]
		line = strings.TrimLeft(line[idx+1:], " ")
	}
	var trailing string
	hasTrailing := false
	if idx := strings.Index(line, " :"); idx >= 0 {
		trailing = line[idx+2:]
		hasTrailing = true
		line = line[:idx]
	}
	fields := strings.Fields(line)
	if len(fields) > 0 {
		msg.Command = strings.ToUpper(fields[0])
		msg.Params = append(msg.Params, fields[1:]...)
	}
	if hasTrailing {
		msg.Params = append(msg.Params, trailing)
	}
	return msg
}

func (m IRCMessage) Format() string {
	var b strings.Builder
	if m.Prefix != "" {
		b.WriteByte(':')
		b.WriteString(m.Prefix)
		b.WriteByte(' ')
	}
	b.WriteString(m.Command)
	for i, p := range m.Params {
		b.WriteByte(' ')
		if i == len(m.Params)-1 && (strings.Contains(p, " ") || strings.HasPrefix(p, ":") || p == "") {
			b.WriteByte(':')
		}
		b.WriteString(p)
	}
	return b.String()
}

type Client struct {
	ID    string
	Nick  string
	Inbox []string
}

type Channel struct {
	Name      string
	Topic     string
	Moderated bool
	Members   map[*Client]bool
	Ops       map[*Client]bool
	Voiced    map[*Client]bool
}

type IRCServer struct {
	Name     string
	Clients  map[string]*Client // by nick (lowercase)
	Channels map[string]*Channel
}

func NewIRCServer(name string) *IRCServer {
	return &IRCServer{
		Name:     name,
		Clients:  make(map[string]*Client),
		Channels: make(map[string]*Channel),
	}
}

func (s *IRCServer) send(c *Client, msg IRCMessage) {
	c.Inbox = append(c.Inbox, msg.Format())
}

func (s *IRCServer) broadcast(ch *Channel, exclude *Client, msg IRCMessage) {
	raw := msg.Format()
	for m := range ch.Members {
		if m != exclude {
			m.Inbox = append(m.Inbox, raw)
		}
	}
}

func (s *IRCServer) Handle(c *Client, rawLine string) {
	m := ParseIRC(rawLine)
	switch m.Command {
	case "NICK":
		if len(m.Params) < 1 {
			return
		}
		newNick := m.Params[0]
		key := strings.ToLower(newNick)
		if existing, ok := s.Clients[key]; ok && existing != c {
			s.send(c, IRCMessage{Prefix: s.Name, Command: "433", Params: []string{"*", newNick, "Nickname is already in use"}})
			return
		}
		if c.Nick != "" {
			delete(s.Clients, strings.ToLower(c.Nick))
		}
		c.Nick = newNick
		s.Clients[key] = c
		s.send(c, IRCMessage{Prefix: s.Name, Command: "001", Params: []string{c.Nick, "Welcome to " + s.Name}})

	case "JOIN":
		if len(m.Params) < 1 || c.Nick == "" {
			return
		}
		chName := m.Params[0]
		ch, ok := s.Channels[chName]
		if !ok {
			ch = &Channel{
				Name:    chName,
				Members: make(map[*Client]bool),
				Ops:     make(map[*Client]bool),
				Voiced:  make(map[*Client]bool),
			}
			s.Channels[chName] = ch
			ch.Ops[c] = true // creator gets +o
		}
		ch.Members[c] = true
		s.broadcast(ch, nil, IRCMessage{Prefix: c.Nick, Command: "JOIN", Params: []string{chName}})

	case "MODE":
		if len(m.Params) < 2 {
			return
		}
		ch := s.Channels[m.Params[0]]
		if ch == nil {
			return
		}
		if !ch.Ops[c] {
			s.send(c, IRCMessage{Prefix: s.Name, Command: "482", Params: []string{c.Nick, ch.Name, "You're not channel operator"}})
			return
		}
		flag := m.Params[1]
		switch flag {
		case "+m":
			ch.Moderated = true
		case "-m":
			ch.Moderated = false
		case "+v", "-v", "+o", "-o":
			if len(m.Params) < 3 {
				return
			}
			target := s.Clients[strings.ToLower(m.Params[2])]
			if target == nil || !ch.Members[target] {
				return
			}
			if flag == "+v" {
				ch.Voiced[target] = true
			} else if flag == "-v" {
				delete(ch.Voiced, target)
			} else if flag == "+o" {
				ch.Ops[target] = true
			} else {
				delete(ch.Ops, target)
			}
		}
		s.broadcast(ch, nil, IRCMessage{Prefix: c.Nick, Command: "MODE", Params: m.Params})

	case "PRIVMSG":
		if len(m.Params) < 2 {
			return
		}
		target, text := m.Params[0], m.Params[1]
		if strings.HasPrefix(target, "#") {
			ch := s.Channels[target]
			if ch == nil || !ch.Members[c] {
				return
			}
			if ch.Moderated && !ch.Ops[c] && !ch.Voiced[c] {
				s.send(c, IRCMessage{Prefix: s.Name, Command: "404", Params: []string{c.Nick, ch.Name, "Cannot send to channel (+m)"}})
				return
			}
			s.broadcast(ch, c, IRCMessage{Prefix: c.Nick, Command: "PRIVMSG", Params: []string{target, text}})
		} else {
			if dst, ok := s.Clients[strings.ToLower(target)]; ok {
				s.send(dst, IRCMessage{Prefix: c.Nick, Command: "PRIVMSG", Params: []string{target, text}})
			}
		}

	case "PART":
		if len(m.Params) < 1 {
			return
		}
		if ch := s.Channels[m.Params[0]]; ch != nil && ch.Members[c] {
			s.broadcast(ch, nil, IRCMessage{Prefix: c.Nick, Command: "PART", Params: m.Params})
			delete(ch.Members, c)
			delete(ch.Ops, c)
			delete(ch.Voiced, c)
		}
	}
}

func (s *IRCServer) ChannelMembers(name string) []string {
	ch := s.Channels[name]
	if ch == nil {
		return nil
	}
	var out []string
	for c := range ch.Members {
		out = append(out, c.Nick)
	}
	sort.Strings(out)
	return out
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	// Parser/formatter round-trip
	raw := ":alice!u@host PRIVMSG #go :hello world :smile"
	parsed := ParseIRC(raw)
	assert(parsed.Prefix == "alice!u@host" && parsed.Command == "PRIVMSG", "parse prefix/cmd")
	assert(len(parsed.Params) == 2 && parsed.Params[0] == "#go" && parsed.Params[1] == "hello world :smile", "parse params")
	assert(parsed.Format() == raw, "format round-trip")

	srv := NewIRCServer("irc.local")
	alice := &Client{ID: "1"}
	bob := &Client{ID: "2"}
	carol := &Client{ID: "3"}

	srv.Handle(alice, "NICK alice")
	srv.Handle(bob, "NICK alice") // collision
	assert(strings.Contains(bob.Inbox[len(bob.Inbox)-1], " 433 "), "nick collision 433")

	srv.Handle(bob, "NICK bob")
	srv.Handle(carol, "NICK carol")

	srv.Handle(alice, "JOIN #dev")
	srv.Handle(bob, "JOIN #dev")
	srv.Handle(carol, "JOIN #dev")
	assert(strings.Join(srv.ChannelMembers("#dev"), ",") == "alice,bob,carol", "members")

	// Bob tries MODE without op -> 482
	srv.Handle(bob, "MODE #dev +m")
	assert(strings.Contains(bob.Inbox[len(bob.Inbox)-1], " 482 "), "non-op mode denied")

	// Alice sets +m and voices bob
	srv.Handle(alice, "MODE #dev +m")
	srv.Handle(alice, "MODE #dev +v bob")

	// Carol cannot speak in +m
	srv.Handle(carol, "PRIVMSG #dev :can I speak?")
	assert(strings.Contains(carol.Inbox[len(carol.Inbox)-1], " 404 "), "moderated blocks carol")

	// Bob can speak (+v), delivered to alice and carol
	beforeA, beforeC := len(alice.Inbox), len(carol.Inbox)
	srv.Handle(bob, "PRIVMSG #dev :hello team")
	assert(len(alice.Inbox) == beforeA+1 && strings.Contains(alice.Inbox[beforeA], ":hello team"), "alice got msg")
	assert(len(carol.Inbox) == beforeC+1 && strings.Contains(carol.Inbox[beforeC], ":hello team"), "carol got msg")

	srv.Handle(carol, "PART #dev :leaving")
	assert(strings.Join(srv.ChannelMembers("#dev"), ",") == "alice,bob", "after part")

	fmt.Println("OK: projects/p066_irc_protocol")
}
