package inbound

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/syncloud/redirect/model"
)

func selfSigned(t *testing.T) *tls.Config {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "device.syncloud.it"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"device.syncloud.it"},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
}

func brokenTls() *tls.Config {
	return &tls.Config{GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
		return nil, errors.New("no certificate")
	}}
}

func deliverToDevice(t *testing.T, device *fakeDevice, secure bool) *fakeDevice {
	device, stopDevice, err := startDevice(device)
	require.NoError(t, err)
	t.Cleanup(stopDevice)
	address, stop, err := relayed(tunnelTo("alice.syncloud.it", device), map[string]*model.Domain{
		"alice.syncloud.it": relayDomain("alice.syncloud.it")})
	require.NoError(t, err)
	t.Cleanup(stop)

	require.NoError(t, deliverAs(address, secure, "user@alice.syncloud.it"))
	recipients, body := device.got()
	assert.Equal(t, []string{"user@alice.syncloud.it"}, recipients)
	assert.Contains(t, body, "body")
	return device
}

func TestInbound_TlsSenderReachesTheDeviceOverTls(t *testing.T) {
	device := deliverToDevice(t, &fakeDevice{tls: selfSigned(t)}, true)
	assert.True(t, device.wasSecured())
}

func TestInbound_CleartextSenderStaysCleartextToTheDevice(t *testing.T) {
	device := deliverToDevice(t, &fakeDevice{tls: selfSigned(t)}, false)
	assert.False(t, device.wasSecured())
}

func TestInbound_TlsSenderReachesADeviceWithoutStartTls(t *testing.T) {
	device := deliverToDevice(t, &fakeDevice{}, true)
	assert.False(t, device.wasSecured())
}

func TestInbound_DeviceTlsFailureFallsBackToCleartext(t *testing.T) {
	device := deliverToDevice(t, &fakeDevice{tls: brokenTls()}, true)
	assert.False(t, device.wasSecured())
}
