package inbound

import (
	"bufio"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"strings"
	"time"
)

var ErrPipelinedUpgrade = errors.New("device sent data before the tls handshake")

func Upgrade(connection net.Conn, helo string, serverName string, timeout time.Duration) (net.Conn, error) {
	if err := connection.SetDeadline(time.Now().Add(timeout)); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(connection)
	text := textproto.NewReader(reader)
	_, greeting, err := text.ReadResponse(220)
	if err != nil {
		return nil, err
	}
	greeting = strings.SplitN(greeting, "\n", 2)[0]
	if _, err := fmt.Fprintf(connection, "EHLO %s\r\n", helo); err != nil {
		return nil, err
	}
	_, capabilities, err := text.ReadResponse(250)
	if err != nil {
		return nil, err
	}
	if !offersStartTls(capabilities) {
		if err := connection.SetDeadline(time.Time{}); err != nil {
			return nil, err
		}
		return NewGreetedConn(connection, reader, greeting), nil
	}
	if _, err := fmt.Fprint(connection, "STARTTLS\r\n"); err != nil {
		return nil, err
	}
	if _, _, err := text.ReadResponse(220); err != nil {
		return nil, err
	}
	if reader.Buffered() > 0 {
		return nil, ErrPipelinedUpgrade
	}
	secure := tls.Client(connection, &tls.Config{ServerName: serverName, InsecureSkipVerify: true})
	if err := secure.Handshake(); err != nil {
		return nil, err
	}
	if err := connection.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	return NewGreetedConn(secure, secure, greeting), nil
}

func offersStartTls(capabilities string) bool {
	for _, line := range strings.Split(capabilities, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && strings.EqualFold(fields[0], "STARTTLS") {
			return true
		}
	}
	return false
}
