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
