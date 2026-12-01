package inbound

import (
	"io"
	"net"
	"strings"
)

type GreetedConn struct {
	net.Conn
	reader io.Reader
}

func NewGreetedConn(conn net.Conn, rest io.Reader, greeting string) *GreetedConn {
	return &GreetedConn{Conn: conn, reader: io.MultiReader(strings.NewReader("220 "+greeting+"\r\n"), rest)}
}

func (c *GreetedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}
