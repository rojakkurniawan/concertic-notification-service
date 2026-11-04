package mail

// Option configures an SMTP client.
type Option func(*Client)

// Port sets the SMTP server port.
func Port(port int) Option {
	return func(c *Client) {
		c.port = port
	}
}

// From sets the default sender address.
func From(address string) Option {
	return func(c *Client) {
		c.from = address
	}
}

// Auth sets the SMTP username and password. Both empty keeps the connection unauthenticated.
func Auth(username, password string) Option {
	return func(c *Client) {
		c.username = username
		c.password = password
	}
}

// TLS requires STARTTLS, or implicit TLS when the port is 465.
func TLS(enabled bool) Option {
	return func(c *Client) {
		c.tls = enabled
	}
}
