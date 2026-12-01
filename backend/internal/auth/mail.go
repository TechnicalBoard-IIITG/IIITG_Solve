package auth

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"time"
)

// Mailer connects to a trusted relay. Plain SMTP is reserved for the local catcher.
func Mailer(address string, local bool) func(context.Context, string, string) error {
	return func(ctx context.Context, email, code string) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return err
		}
		conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", address)
		if err != nil {
			return err
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(8 * time.Second))
		if !local {
			conn = tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		}
		c, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer c.Close()
		const sender = "iiitgsolve@iiitg.ac.in"
		if err = c.Mail(sender); err != nil {
			return err
		}
		if err = c.Rcpt(email); err != nil {
			return err
		}
		w, err := c.Data()
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: IIITGSolve sign-in code\r\n\r\nYour sign-in code is %s. It expires in 10 minutes.\r\n", sender, email, code); err != nil {
			return err
		}
		return w.Close()
	}
}
