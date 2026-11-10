// Package mail sends email through an SMTP server using go-mail.
package mail

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"time"

	gomail "github.com/wneessen/go-mail"
)

const (
	_defaultPort         = 1025
	_defaultFrom         = "noreply@concertic.local"
	_defaultConnAttempts = 10
	_defaultConnTimeout  = time.Second
	_sendTimeout         = 15 * time.Second
)

// Client delivers mail through an SMTP connection.
type Client struct {
	host     string
	port     int
	from     string
	username string
	password string
	tls      bool
	attempts int
	timeout  time.Duration
}

// New creates an SMTP client and retries the first connection.
func New(host string, opts ...Option) (*Client, error) {
	if host == "" {
		return nil, fmt.Errorf("mail.New: host must not be empty")
	}

	c := &Client{
		port:     _defaultPort,
		from:     _defaultFrom,
		attempts: _defaultConnAttempts,
		timeout:  _defaultConnTimeout,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.port <= 0 {
		return nil, fmt.Errorf("mail.New: port must be greater than zero")
	}

	if c.from == "" {
		return nil, fmt.Errorf("mail.New: from address must not be empty")
	}

	if c.attempts <= 0 {
		return nil, fmt.Errorf("mail.New: connection attempts must be greater than zero")
	}

	if c.timeout <= 0 {
		return nil, fmt.Errorf("mail.New: connection timeout must be greater than zero")
	}

	if (c.username == "") != (c.password == "") {
		return nil, fmt.Errorf("mail.New: SMTP username and password must both be set or both be empty")
	}

	c.host = host

	var lastErr error

	for attempt := 1; attempt <= c.attempts; attempt++ {
		client, err := c.open()
		if err != nil {
			return nil, fmt.Errorf("mail.New: open: %w", err)
		}

		err = client.DialWithContext(context.Background())
		closeErr := client.Close()
		if err == nil {
			if closeErr != nil {
				return nil, fmt.Errorf("mail.New: client.Close: %w", closeErr)
			}

			return c, nil
		}

		lastErr = err

		log.Printf("mail.New: connection attempt failed, attempts left: %d", c.attempts-attempt)

		if attempt < c.attempts {
			time.Sleep(c.timeout)
		}
	}

	return nil, fmt.Errorf("mail.New: connection attempts exhausted: %w", lastErr)
}

// Send delivers a plain-text message from the configured sender.
func (c *Client) Send(ctx context.Context, to, subject, body string) error {
	message := gomail.NewMsg()

	if err := message.From(c.from); err != nil {
		return fmt.Errorf("mail.Client.Send: message.From: %w", err)
	}

	if err := message.To(to); err != nil {
		return fmt.Errorf("mail.Client.Send: message.To: %w", err)
	}

	message.Subject(subject)
	message.SetBodyString(gomail.TypeTextPlain, body)

	if err := c.deliver(ctx, message); err != nil {
		return fmt.Errorf("mail.Client.Send: deliver: %w", err)
	}

	return nil
}

// SendHTML delivers an HTML message. images are inline PNG files keyed by content ID.
func (c *Client) SendHTML(ctx context.Context, to, subject, body string, images map[string][]byte) error {
	message := gomail.NewMsg()

	if err := message.From(c.from); err != nil {
		return fmt.Errorf("mail.Client.SendHTML: message.From: %w", err)
	}

	if err := message.To(to); err != nil {
		return fmt.Errorf("mail.Client.SendHTML: message.To: %w", err)
	}

	message.Subject(subject)
	message.SetBodyString(gomail.TypeTextHTML, body)

	for id, png := range images {
		if err := message.EmbedReader(id+".png", bytes.NewReader(png), gomail.WithFileContentID(id)); err != nil {
			return fmt.Errorf("mail.Client.SendHTML: message.EmbedReader: %w", err)
		}
	}

	if err := c.deliver(ctx, message); err != nil {
		return fmt.Errorf("mail.Client.SendHTML: deliver: %w", err)
	}

	return nil
}

// Ping verifies that the SMTP server accepts a connection.
func (c *Client) Ping(ctx context.Context) error {
	client, err := c.open()
	if err != nil {
		return fmt.Errorf("mail.Client.Ping: open: %w", err)
	}

	if err := client.DialWithContext(ctx); err != nil {
		_ = client.Close()

		return fmt.Errorf("mail.Client.Ping: client.DialWithContext: %w", err)
	}

	if err := client.Close(); err != nil {
		return fmt.Errorf("mail.Client.Ping: client.Close: %w", err)
	}

	return nil
}

func (c *Client) deliver(ctx context.Context, message *gomail.Msg) error {
	client, err := c.open()
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer client.Close()

	sendCtx, cancel := context.WithTimeout(ctx, _sendTimeout)
	defer cancel()

	if err := client.DialAndSendWithContext(sendCtx, message); err != nil {
		return fmt.Errorf("client.DialAndSendWithContext: %w", err)
	}

	return nil
}

func (c *Client) open() (*gomail.Client, error) {
	client, err := gomail.NewClient(c.host, c.clientOptions()...)
	if err != nil {
		return nil, fmt.Errorf("gomail.NewClient: %w", err)
	}

	return client, nil
}

func (c *Client) clientOptions() []gomail.Option {
	opts := []gomail.Option{
		gomail.WithPort(c.port),
		gomail.WithTimeout(_sendTimeout),
		gomail.WithTLSPolicy(gomail.NoTLS),
		gomail.WithSMTPAuth(gomail.SMTPAuthNoAuth),
	}

	if c.tls {
		if c.port == 465 {
			opts = []gomail.Option{
				gomail.WithPort(c.port),
				gomail.WithTimeout(_sendTimeout),
				gomail.WithSSL(),
			}
		} else {
			opts = []gomail.Option{
				gomail.WithPort(c.port),
				gomail.WithTimeout(_sendTimeout),
				gomail.WithTLSPolicy(gomail.TLSMandatory),
			}
		}
	}

	if c.username != "" {
		opts = append(opts,
			gomail.WithSMTPAuth(gomail.SMTPAuthPlain),
			gomail.WithUsername(c.username),
			gomail.WithPassword(c.password),
		)
	}

	return opts
}

// Close closes the SMTP client.
func (c *Client) Close() {}
