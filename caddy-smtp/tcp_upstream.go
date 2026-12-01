package caddysmtp

import (
	"net"
	"time"

	"github.com/pires/go-proxyproto"
	"github.com/pires/go-proxyproto/tlvparse"
)

const dialTimeout = 30 * time.Second

type TcpUpstream struct {
	address string
}

func NewTcpUpstream(address string) *TcpUpstream {
	return &TcpUpstream{address: address}
}

func (u *TcpUpstream) Connect(remote net.Addr, local net.Addr, tlsVersion string) (net.Conn, error) {
	header := proxyproto.HeaderProxyFromAddrs(2, remote, local)
	if tlsVersion != "" {
		ssl, err := tlvparse.PP2SSL{
			Client: tlvparse.PP2_BITFIELD_CLIENT_SSL,
			TLV:    []proxyproto.TLV{{Type: proxyproto.PP2_SUBTYPE_SSL_VERSION, Value: []byte(tlsVersion)}},
		}.Marshal()
		if err != nil {
			return nil, err
		}
		if err := header.SetTLVs([]proxyproto.TLV{ssl}); err != nil {
			return nil, err
		}
	}
	conn, err := net.DialTimeout("tcp", u.address, dialTimeout)
	if err != nil {
		return nil, err
	}
	if _, err := header.WriteTo(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}
