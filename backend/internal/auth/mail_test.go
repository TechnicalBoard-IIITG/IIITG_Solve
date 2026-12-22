package auth

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
)

func startFakeSMTP(t *testing.T) (string, <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	msgCh := make(chan string, 1)

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		_, _ = fmt.Fprint(conn, "220 localhost SMTP ready\r\n")
		var msg strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					msgCh <- msg.String()
					_, _ = fmt.Fprint(conn, "250 ok\r\n")
					continue
				}
				msg.WriteString(line)
				continue
			}
			upper := strings.ToUpper(line)
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				_, _ = fmt.Fprint(conn, "250 localhost\r\n")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				_, _ = fmt.Fprint(conn, "250 ok\r\n")
			case strings.HasPrefix(upper, "RCPT TO:"):
				_, _ = fmt.Fprint(conn, "250 ok\r\n")
			case strings.HasPrefix(upper, "DATA"):
				inData = true
				_, _ = fmt.Fprint(conn, "354 go ahead\r\n")
			case strings.HasPrefix(upper, "QUIT"):
				_, _ = fmt.Fprint(conn, "221 bye\r\n")
				return
			default:
				_, _ = fmt.Fprint(conn, "250 ok\r\n")
			}
		}
	}()
	return ln.Addr().String(), msgCh
}

func TestMailer(t *testing.T) {
	t.Run("rejects malformed address", func(t *testing.T) {
		deliver := Mailer("not-a-host-port", true)
		if err := deliver(context.Background(), "student@iiitg.ac.in", "123456"); err == nil {
			t.Fatal("expected error for malformed SMTP address")
		}
	})

	t.Run("delivers OTP over local plain SMTP", func(t *testing.T) {
		addr, msgCh := startFakeSMTP(t)
		deliver := Mailer(addr, true)
		if err := deliver(context.Background(), "student@iiitg.ac.in", "654321"); err != nil {
			t.Fatalf("deliver: %v", err)
		}
		got := <-msgCh
		if !strings.Contains(got, "To: student@iiitg.ac.in") || !strings.Contains(got, "Subject: IIITGSolve sign-in code") || !strings.Contains(got, "654321") {
			t.Fatalf("unexpected message: %q", got)
		}
	})

	t.Run("non-local mode refuses plaintext SMTP relay", func(t *testing.T) {
		addr, _ := startFakeSMTP(t)
		deliver := Mailer(addr, false)
		if err := deliver(context.Background(), "student@iiitg.ac.in", "654321"); err == nil {
			t.Fatal("expected TLS handshake failure against plaintext relay")
		}
	})
}
