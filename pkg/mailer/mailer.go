package mailer

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"

	"github.com/angel/vapt-management-system/config"
)

type Client struct {
	host      string
	port      string
	username  string
	password  string
	from      string
	enableSSL bool
	defaultTo string
}

func NewClient(cfg *config.Config) *Client {
	if cfg == nil {
		return &Client{}
	}
	return &Client{
		host:      cfg.SMTP.Host,
		port:      cfg.SMTP.Port,
		username:  cfg.SMTP.Username,
		password:  cfg.SMTP.Password,
		from:      cfg.SMTP.From,
		enableSSL: cfg.SMTP.EnableSSL,
		defaultTo: cfg.SMTP.DefaultTo,
	}
}

func (c *Client) Send(to, subject, body string) error {
	recipient := strings.TrimSpace(to)
	if recipient == "" {
		recipient = strings.TrimSpace(c.defaultTo)
	}
	if recipient == "" {
		return fmt.Errorf("no recipient configured")
	}
	if c.host == "" || c.port == "" {
		return fmt.Errorf("smtp host or port not configured")
	}
	msg := []byte("To: " + recipient + "\r\nSubject: " + subject + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body + "\r\n")
	addr := net.JoinHostPort(c.host, c.port)
	if c.username != "" || c.password != "" {
		auth := smtp.PlainAuth("", c.username, c.password, c.host)
		if c.enableSSL {
			conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: c.host})
			if err != nil {
				return fmt.Errorf("dial smtp tls: %w", err)
			}
			client, err := smtp.NewClient(conn, c.host)
			if err != nil {
				return fmt.Errorf("create smtp client: %w", err)
			}
			defer client.Close()
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("smtp auth: %w", err)
			}
			if err := client.Mail(c.from); err != nil {
				return fmt.Errorf("smtp mail from: %w", err)
			}
			if err := client.Rcpt(recipient); err != nil {
				return fmt.Errorf("smtp rcpt to: %w", err)
			}
			writer, err := client.Data()
			if err != nil {
				return fmt.Errorf("smtp data: %w", err)
			}
			if _, err := writer.Write(msg); err != nil {
				return fmt.Errorf("smtp write: %w", err)
			}
			if err := writer.Close(); err != nil {
				return fmt.Errorf("smtp close: %w", err)
			}
			return nil
		}
		return smtp.SendMail(addr, auth, c.from, []string{recipient}, msg)
	}
	if c.enableSSL {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: c.host})
		if err != nil {
			return fmt.Errorf("dial smtp tls: %w", err)
		}
		client, err := smtp.NewClient(conn, c.host)
		if err != nil {
			return fmt.Errorf("create smtp client: %w", err)
		}
		defer client.Close()
		if err := client.Mail(c.from); err != nil {
			return fmt.Errorf("smtp mail from: %w", err)
		}
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("smtp rcpt to: %w", err)
		}
		writer, err := client.Data()
		if err != nil {
			return fmt.Errorf("smtp data: %w", err)
		}
		if _, err := writer.Write(msg); err != nil {
			return fmt.Errorf("smtp write: %w", err)
		}
		if err := writer.Close(); err != nil {
			return fmt.Errorf("smtp close: %w", err)
		}
		return nil
	}
	return smtp.SendMail(addr, nil, c.from, []string{recipient}, msg)
}
