package mails

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"net/textproto"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

const smtpTimeout = 30 * time.Second

// SMTP is a mail transport that delivers through an SMTP server.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
}

func (m SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, smtpTimeout)
	defer cancel()

	if err := m.deliver(ctx, email, message); err != nil {
		if reply, ok := errors.AsType[*textproto.Error](err); ok && reply.Code >= 500 {
			return &SMTPRejection{Err: err}
		}

		return fmt.Errorf("smtp: %w", cmp.Or(ctx.Err(), err))
	}

	return nil
}

func (m SMTP) deliver(ctx context.Context, email *mail.Email, message []byte) error {
	conn, err := new(net.Dialer).DialContext(ctx, "tcp", net.JoinHostPort(m.Host, strconv.Itoa(m.Port)))
	if err != nil {
		return err
	}
	defer conn.Close()

	// net/smtp doesn't take a context, so closing the connection interrupts it.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	client, err := smtp.NewClient(conn, m.Host)
	if err != nil {
		return err
	}

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: m.Host}); err != nil {
			return err
		}
	}

	// PlainAuth refuses to send the password unencrypted, except to localhost.
	if err := client.Auth(smtp.PlainAuth("", m.Username, m.Password, m.Host)); err != nil {
		return err
	}

	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, recipient := range slices.Concat(email.To, email.CC, email.BCC) {
		if err := client.Rcpt(recipient.Email); err != nil {
			return err
		}
	}

	body, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := body.Write(message); err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return err
	}

	// The server has accepted the email, so a failed goodbye mustn't cause a resend.
	_ = client.Quit()

	return nil
}

// SMTPRejection reports a permanent (5xx) SMTP reply, such as a wrong
// password or a refused recipient.
type SMTPRejection struct {
	Err error
}

func (e *SMTPRejection) Error() string {
	return "smtp: the server rejected the email: " + e.Err.Error()
}

func (e *SMTPRejection) Unwrap() error { return e.Err }

// Permanent tells queue workers not to retry the email.
func (e *SMTPRejection) Permanent() bool { return true }
