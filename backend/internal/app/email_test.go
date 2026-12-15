package app

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
)

func TestSendSMTPMessageLoopbackWithoutAuth(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	received := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = fmt.Fprint(conn, "220 localhost ESMTP Postfix\r\n")
		reader := bufio.NewReader(conn)
		var captured strings.Builder
		inData := false
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					_, _ = fmt.Fprint(conn, "250 2.0.0 Ok: queued\r\n")
					continue
				}
				captured.WriteString(line)
				continue
			}
			upper := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				_, _ = fmt.Fprint(conn, "250-localhost\r\n250 SIZE 10240000\r\n")
			case strings.HasPrefix(upper, "AUTH"):
				_, _ = fmt.Fprint(conn, "503 5.5.1 Error: authentication not permitted\r\n")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				captured.WriteString("ENVELOPE_FROM:" + line)
				_, _ = fmt.Fprint(conn, "250 2.1.0 Ok\r\n")
			case strings.HasPrefix(upper, "RCPT TO:"):
				captured.WriteString("ENVELOPE_TO:" + line)
				_, _ = fmt.Fprint(conn, "250 2.1.5 Ok\r\n")
			case upper == "DATA":
				_, _ = fmt.Fprint(conn, "354 End data with <CR><LF>.<CR><LF>\r\n")
				inData = true
			case upper == "QUIT":
				_, _ = fmt.Fprint(conn, "221 2.0.0 Bye\r\n")
				received <- captured.String()
				return
			default:
				_, _ = fmt.Fprint(conn, "500 Unknown command\r\n")
			}
		}
	}()

	err = sendSMTPMessage(
		context.Background(),
		"127.0.0.1",
		port,
		"",
		"",
		"no-reply@example.com",
		"user@example.org",
		"Verify your account",
		"Hello from Postfix loopback",
	)
	if err != nil {
		t.Fatalf("sendSMTPMessage failed without auth on loopback: %v", err)
	}

	got := <-received
	for _, want := range []string{
		"ENVELOPE_FROM:MAIL FROM:<no-reply@example.com>",
		"ENVELOPE_TO:RCPT TO:<user@example.org>",
		"From: no-reply@example.com",
		"Subject: Verify your account",
		"Message-ID: <",
		"@example.com>",
		"Hello from Postfix loopback",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in captured SMTP payload, got:\n%s", want, got)
		}
	}
}

func TestSendSMTPMessageReturnsErrorOnRejectedData(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = fmt.Fprint(conn, "220 localhost ESMTP Postfix\r\n")
		reader := bufio.NewReader(conn)
		inData := false
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					_, _ = fmt.Fprint(conn, "550 5.7.1 Message rejected\r\n")
					return
				}
				continue
			}
			upper := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				_, _ = fmt.Fprint(conn, "250 localhost\r\n")
			case strings.HasPrefix(upper, "MAIL FROM:"), strings.HasPrefix(upper, "RCPT TO:"):
				_, _ = fmt.Fprint(conn, "250 Ok\r\n")
			case upper == "DATA":
				_, _ = fmt.Fprint(conn, "354 End data with <CR><LF>.<CR><LF>\r\n")
				inData = true
			case upper == "QUIT":
				_, _ = fmt.Fprint(conn, "221 Bye\r\n")
				return
			}
		}
	}()

	err = sendSMTPMessage(
		context.Background(),
		"127.0.0.1",
		port,
		"",
		"",
		"no-reply@example.com",
		"user@example.org",
		"Test reject",
		"Body",
	)
	if err == nil {
		t.Fatal("expected error when SMTP server rejects DATA completion")
	}
}
