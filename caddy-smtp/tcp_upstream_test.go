package caddysmtp

import (
	"net"
	"testing"

	"github.com/pires/go-proxyproto"
	"github.com/pires/go-proxyproto/tlvparse"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func upstreamHeader(t *testing.T, tlsVersion string) *proxyproto.Header {
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	listener := &proxyproto.Listener{Listener: tcp}
	defer listener.Close()

	accepted := make(chan *proxyproto.Header, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			accepted <- nil
			return
		}
		defer conn.Close()
		accepted <- conn.(*proxyproto.Conn).ProxyHeader()
	}()

	remote := &net.TCPAddr{IP: net.ParseIP("203.0.113.1"), Port: 40000}
	local := &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 25}
	conn, err := NewTcpUpstream(listener.Addr().String()).Connect(remote, local, tlsVersion)
	require.NoError(t, err)
	defer conn.Close()

	header := <-accepted
	require.NotNil(t, header)
	assert.Equal(t, "203.0.113.1:40000", header.SourceAddr.String())
	return header
}

func TestTcpUpstream_MarksTheSenderTlsInTheProxyHeader(t *testing.T) {
	tlvs, err := upstreamHeader(t, "TLS 1.3").TLVs()
	require.NoError(t, err)
	ssl, found := tlvparse.FindSSL(tlvs)
	assert.True(t, found)
	assert.True(t, ssl.ClientSSL())
	version, found := ssl.SSLVersion()
	assert.True(t, found)
	assert.Equal(t, "TLS 1.3", version)
}

func TestTcpUpstream_LeavesACleartextSenderUnmarked(t *testing.T) {
	tlvs, err := upstreamHeader(t, "").TLVs()
	require.NoError(t, err)
	_, found := tlvparse.FindSSL(tlvs)
	assert.False(t, found)
}
