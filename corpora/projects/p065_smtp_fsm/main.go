package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type MailMessage struct {
	From string
	To   []string
	Body string
}

type smtpState int

const (
	stateInit smtpState = iota
	stateGreeted
	stateMail
	stateRcpt
)

func ServeSMTP(conn net.Conn, out chan<- MailMessage) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	send := func(line string) {
		_, _ = w.WriteString(line + "\r\n")
		_ = w.Flush()
	}

	send("220 mail.local ESMTP ready")
	state := stateInit
	var cur MailMessage

	for {
		raw, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line := strings.TrimRight(raw, "\r\n")
		upper := strings.ToUpper(line)

		switch {
		case strings.HasPrefix(upper, "EHLO "):
			host := strings.TrimSpace(line[5:])
			state = stateGreeted
			cur = MailMessage{}
			send("250-mail.local greets " + host)
			send("250-SIZE 10485760")
			send("250 8BITMIME")

		case strings.HasPrefix(upper, "MAIL FROM:"):
			if state < stateGreeted {
				send("503 Bad sequence of commands")
				continue
			}
			cur = MailMessage{From: strings.Trim(strings.TrimSpace(line[10:]), "<>")}
			state = stateMail
			send("250 OK")

		case strings.HasPrefix(upper, "RCPT TO:"):
			if state != stateMail && state != stateRcpt {
				send("503 Bad sequence of commands")
				continue
			}
			cur.To = append(cur.To, strings.Trim(strings.TrimSpace(line[8:]), "<>"))
			state = stateRcpt
			send("250 OK")

		case upper == "DATA":
			if state != stateRcpt {
				send("503 Bad sequence of commands")
				continue
			}
			send("354 Start mail input; end with <CRLF>.<CRLF>")
			var bodyLines []string
			for {
				dl, err := r.ReadString('\n')
				if err != nil {
					return
				}
				dl = strings.TrimRight(dl, "\r\n")
				if dl == "." {
					break
				}
				// RFC 5321 dot-unstuffing
				if strings.HasPrefix(dl, "..") {
					dl = dl[1:]
				}
				bodyLines = append(bodyLines, dl)
			}
			cur.Body = strings.Join(bodyLines, "\r\n")
			out <- cur
			cur = MailMessage{}
			state = stateGreeted
			send("250 Message accepted")

		case upper == "RSET":
			cur = MailMessage{}
			if state > stateGreeted {
				state = stateGreeted
			}
			send("250 Reset OK")

		case upper == "QUIT":
			send("221 Bye")
			return

		default:
			send("500 Command not recognized")
		}
	}
}

type SMTPClient struct {
	r *bufio.Reader
	w *bufio.Writer
}

func NewSMTPClient(conn net.Conn) (*SMTPClient, string, error) {
	c := &SMTPClient{r: bufio.NewReader(conn), w: bufio.NewWriter(conn)}
	resp, err := c.readReply()
	return c, resp, err
}

func (c *SMTPClient) readReply() (string, error) {
	var lines []string
	for {
		line, err := c.r.ReadString('\n')
		if err != nil {
			return "", err
		}
		line = strings.TrimRight(line, "\r\n")
		lines = append(lines, line)
		if len(line) < 4 || line[3] == ' ' {
			break
		}
	}
	return strings.Join(lines, "\n"), nil
}

func (c *SMTPClient) Cmd(cmd string) (string, error) {
	if _, err := c.w.WriteString(cmd + "\r\n"); err != nil {
		return "", err
	}
	if err := c.w.Flush(); err != nil {
		return "", err
	}
	return c.readReply()
}

func (c *SMTPClient) SendData(body string) (string, error) {
	lines := strings.Split(body, "\n")
	for _, l := range lines {
		l = strings.TrimRight(l, "\r")
		if strings.HasPrefix(l, ".") {
			l = "." + l
		}
		if _, err := c.w.WriteString(l + "\r\n"); err != nil {
			return "", err
		}
	}
	if _, err := c.w.WriteString(".\r\n"); err != nil {
		return "", err
	}
	if err := c.w.Flush(); err != nil {
		return "", err
	}
	return c.readReply()
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	cConn, sConn := net.Pipe()
	inbox := make(chan MailMessage, 2)
	done := make(chan struct{})
	go func() {
		ServeSMTP(sConn, inbox)
		close(done)
	}()
	defer cConn.Close()

	cli, greet, err := NewSMTPClient(cConn)
	assert(err == nil && strings.HasPrefix(greet, "220 "), "greeting")

	// Out-of-order command before EHLO must fail with 503
	resp, err := cli.Cmd("MAIL FROM:<a@b.com>")
	assert(err == nil && strings.HasPrefix(resp, "503 "), "503 before EHLO")

	resp, err = cli.Cmd("EHLO client.local")
	assert(err == nil && strings.Contains(resp, "250 8BITMIME"), "EHLO multiline")

	// DATA before RCPT must fail
	resp, err = cli.Cmd("DATA")
	assert(err == nil && strings.HasPrefix(resp, "503 "), "503 before RCPT")

	// Start a transaction, then RSET
	resp, err = cli.Cmd("MAIL FROM:<temp@local>")
	assert(err == nil && strings.HasPrefix(resp, "250 "), "MAIL temp")
	resp, err = cli.Cmd("RSET")
	assert(err == nil && strings.HasPrefix(resp, "250 "), "RSET")

	// Real transaction with dot-stuffing
	resp, err = cli.Cmd("MAIL FROM:<alice@example.com>")
	assert(err == nil && strings.HasPrefix(resp, "250 "), "MAIL FROM")
	resp, err = cli.Cmd("RCPT TO:<bob@example.com>")
	assert(err == nil && strings.HasPrefix(resp, "250 "), "RCPT 1")
	resp, err = cli.Cmd("RCPT TO:<carol@example.com>")
	assert(err == nil && strings.HasPrefix(resp, "250 "), "RCPT 2")
	resp, err = cli.Cmd("DATA")
	assert(err == nil && strings.HasPrefix(resp, "354 "), "DATA 354")

	body := "Subject: Test\n\nHello!\n.leading dot line\n..double dot\nEnd."
	resp, err = cli.SendData(body)
	assert(err == nil && strings.HasPrefix(resp, "250 "), "DATA accepted")

	resp, err = cli.Cmd("QUIT")
	assert(err == nil && strings.HasPrefix(resp, "221 "), "QUIT 221")
	<-done

	msg := <-inbox
	assert(msg.From == "alice@example.com", "from")
	assert(len(msg.To) == 2 && msg.To[0] == "bob@example.com" && msg.To[1] == "carol@example.com", "recipients")
	assert(msg.Body == "Subject: Test\r\n\r\nHello!\r\n.leading dot line\r\n..double dot\r\nEnd.", "dot-unstuffed body")

	fmt.Println("OK: projects/p065_smtp_fsm")
}
