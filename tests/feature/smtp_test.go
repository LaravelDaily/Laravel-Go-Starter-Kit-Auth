package feature_test

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"

	"app/mails"
	"app/tests"
)

type smtpSession struct {
	commands []string
	message  string
}

// fakeSMTP serves one SMTP session, answering commands that start with a
// key of replies with its value, and returns the port and the session.
func fakeSMTP(t *testing.T, replies map[string]string) (int, <-chan smtpSession) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	sessions := make(chan smtpSession, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		var session smtpSession
		defer func() { sessions <- session }()

		fmt.Fprint(conn, "220 ready\r\n")
		lines := bufio.NewScanner(conn)
		for lines.Scan() {
			command := lines.Text()
			session.commands = append(session.commands, command)

			reply := "250 OK"
			switch verb, _, _ := strings.Cut(command, " "); verb {
			case "EHLO":
				reply = "250-fake\r\n250 AUTH PLAIN"
			case "AUTH":
				reply = "235 OK"
			case "DATA":
				reply = "354 go ahead"
			case "QUIT":
				reply = "221 bye"
			}
			for prefix, override := range replies {
				if strings.HasPrefix(command, prefix) {
					reply = override
				}
			}
			fmt.Fprint(conn, reply+"\r\n")

			if strings.HasPrefix(reply, "354") {
				for lines.Scan() && lines.Text() != "." {
					session.message += lines.Text() + "\n"
				}
				fmt.Fprint(conn, "250 accepted\r\n")
			}
		}
	}()

	return listener.Addr().(*net.TCPAddr).Port, sessions
}

func smtpClient(t *testing.T, port int) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{
		"MAIL_MAILER":   "smtp",
		"MAIL_HOST":     "127.0.0.1",
		"MAIL_PORT":     strconv.Itoa(port),
		"MAIL_USERNAME": "user",
		"MAIL_PASSWORD": "secret",
	}))
}

func TestSMTPDeliversToEveryRecipientWithoutRevealingBCC(t *testing.T) {
	port, sessions := fakeSMTP(t, nil)
	client := smtpClient(t, port)

	err := mail.To(mail.Addr("to@example.com")).Send(client.Context(), mail.Message{
		From:    mail.Addr("sender@example.com", "Sender"),
		CC:      []mail.Address{mail.Addr("cc@example.com")},
		BCC:     []mail.Address{mail.Addr("bcc@example.com")},
		Subject: "Hello",
		Text:    "It works.",
	})
	if err != nil {
		t.Fatal(err)
	}

	session := <-sessions
	for _, want := range []string{
		"AUTH PLAIN AHVzZXIAc2VjcmV0",
		"RCPT TO:<to@example.com>",
		"RCPT TO:<cc@example.com>",
		"RCPT TO:<bcc@example.com>",
	} {
		if !slices.Contains(session.commands, want) {
			t.Errorf("commands %q don't include %q", session.commands, want)
		}
	}
	if !strings.Contains(session.message, "Subject: Hello\n") || !strings.Contains(session.message, "It works.") {
		t.Errorf("message = %q", session.message)
	}
	if strings.Contains(session.message, "bcc@example.com") {
		t.Errorf("the message reveals the BCC recipient: %q", session.message)
	}
}

func TestSMTPFailuresArePermanentOnlyFor5xxReplies(t *testing.T) {
	for name, test := range map[string]struct {
		command, reply string
		permanent      bool
	}{
		"wrong password":      {"AUTH", "535 authentication failed", true},
		"refused recipient":   {"RCPT", "550 no such user", true},
		"temporarily refused": {"RCPT", "451 try again later", false},
	} {
		t.Run(name, func(t *testing.T) {
			port, _ := fakeSMTP(t, map[string]string{test.command: test.reply})
			client := smtpClient(t, port)

			err := mail.To(mail.Addr("to@example.com")).Send(client.Context(), mail.Message{Subject: "Hello", Text: "Hi"})
			if err == nil {
				t.Fatal("Send succeeded, want an error")
			}

			rejection, ok := errors.AsType[*mails.SMTPRejection](err)
			if permanent := ok && rejection.Permanent(); permanent != test.permanent {
				t.Errorf("permanent = %t, want %t: %v", permanent, test.permanent, err)
			}
		})
	}
}
