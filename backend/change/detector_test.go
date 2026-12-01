package change

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNotChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	newIp := "1"
	newIpv6 := "1"
	newDkim := "1"
	newLocalIp := "1"
	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &newIp, &newIpv6, &newDkim, &newLocalIp, false, &dmarc)

	assert.False(t, changed)
}

func TestIpChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	newIp := "2"
	newIpv6 := "1"
	newDkim := "1"
	newLocalIp := "1"
	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &newIp, &newIpv6, &newDkim, &newLocalIp, false, &dmarc)

	assert.True(t, changed)
}

func TestIpv6Changed(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	newIp := "1"
	newIpv6 := "2"
	newDkim := "1"
	newLocalIp := "1"
	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &newIp, &newIpv6, &newDkim, &newLocalIp, false, &dmarc)

	assert.True(t, changed)
}

func TestDkimChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	newIp := "1"
	newIpv6 := "1"
	newDkim := "2"
	newLocalIp := "1"
	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &newIp, &newIpv6, &newDkim, &newLocalIp, false, &dmarc)

	assert.True(t, changed)
}

func TestLocalIpChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	newIp := "1"
	newIpv6 := "1"
	newDkim := "1"
	newLocalIp := "2"
	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &newIp, &newIpv6, &newDkim, &newLocalIp, false, &dmarc)

	assert.True(t, changed)
}

func TestMapLocalAddressChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	newIp := "1"
	newIpv6 := "1"
	newDkim := "1"
	newLocalIp := "1"
	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		false, &newIp, &newIpv6, &newDkim, &newLocalIp, false, &dmarc)

	assert.True(t, changed)
}

func TestEquals(t *testing.T) {
	ip := "127.0.0.1"
	ip1 := "127.0.0.1"

	assert.True(t, Equals(&ip, &ip1))
	assert.True(t, Equals(nil, nil))
	assert.False(t, Equals(&ip, nil))
	assert.False(t, Equals(nil, &ip))
}

func TestRelayChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &ip, &ipv6, &dkim, &localIp, true, &dmarc)

	assert.True(t, changed)
}

func TestDmarcNeverPublished(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"

	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, nil,
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc)

	assert.True(t, changed)
}

func TestDmarcPolicyChanged(t *testing.T) {
	ip := "1"
	ipv6 := "1"
	dkim := "1"
	localIp := "1"
	dmarc := "v=DMARC1; p=none"
	newDmarc := "v=DMARC1; p=quarantine"

	detector := New()
	changed := detector.Changed(
		true, &ip, &ipv6, &dkim, &localIp, false, &dmarc,
		true, &ip, &ipv6, &dkim, &localIp, false, &newDmarc)

	assert.True(t, changed)
}
