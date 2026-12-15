package service

import (
	"fmt"
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/route53"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/syncloud/redirect/change"
	"github.com/syncloud/redirect/metrics"
	"github.com/syncloud/redirect/model"
	"strings"
	"testing"
)

type DnsStub struct {
	hostedZoneDeleted bool
	recordsDeleted    bool
	certbotDeleted    bool
	updated           bool
	error             error
}

func (dns *DnsStub) GetHostedZoneNameServers(_ string) ([]*string, error) {
	return []*string{aws.String("ns1.example.com")}, nil
}

func (dns *DnsStub) DeleteHostedZone(_ string) error {
	if dns.error != nil {
		return dns.error
	}
	dns.hostedZoneDeleted = true
	return nil
}

func (dns *DnsStub) CreateHostedZone(_ string) (*string, error) {
	if dns.error != nil {
		return nil, dns.error
	}
	id := "123"
	return &id, nil
}

func (dns *DnsStub) UpdateDomainRecords(_ *model.Domain) error {
	if dns.error != nil {
		return dns.error
	}
	dns.updated = true
	return nil
}

func (dns *DnsStub) DeleteDomainRecords(_ *model.Domain) error {
	if dns.error != nil {
		return dns.error
	}
	dns.recordsDeleted = true
	return nil
}

func (dns *DnsStub) DeleteCertbotRecord(_ string, _ string) error {
	if dns.error != nil {
		return dns.error
	}
	dns.certbotDeleted = true
	return nil
}

type DomainsDbStub struct {
	userId       int64
	found        bool
	updated      bool
	inserted     bool
	deleted      bool
	hostedZoneId string
	userStatus   int64
	relay        bool
	ip           *string
	dmarc           *string
	osUpgradeStatus *string
	saved           *model.Domain
}

func (db *DomainsDbStub) GetDomainByToken(_ string) (*model.Domain, error) {
	if db.found {
		return &model.Domain{
			Name: "name", UserId: db.userId, HostedZoneId: db.hostedZoneId,
			Relay: db.relay, Ip: db.ip, Dmarc: db.dmarc, OsUpgradeStatus: db.osUpgradeStatus}, nil
	}
	return nil, nil
}

func (db *DomainsDbStub) GetUserDomains(_ int64) ([]*model.Domain, error) {
	if db.found {
		return []*model.Domain{{Name: "name", UserId: db.userId, HostedZoneId: db.hostedZoneId}}, nil
	}
	return nil, nil
}

func (db *DomainsDbStub) GetUser(_ int64) (*model.User, error) {
	if db.found {
		return &model.User{Id: db.userId, Active: true, Status: db.userStatus}, nil
	}
	return nil, nil
}

func (db *DomainsDbStub) DeleteAllDomains(_ int64) error {
	return nil
}

func (db *DomainsDbStub) DeleteDomain(_ uint64) error {
	db.deleted = true
	return nil
}

func (db *DomainsDbStub) GetDomainByName(value string) (*model.Domain, error) {
	if db.found {
		return &model.Domain{Name: value, UserId: db.userId, HostedZoneId: db.hostedZoneId}, nil
	}
	return nil, nil
}
func (db *DomainsDbStub) InsertDomain(_ *model.Domain) error {
	db.inserted = true
	return nil

}
func (db *DomainsDbStub) UpdateDomain(domain *model.Domain) error {
	db.updated = true
	db.saved = domain
	return nil

}

type DomainsUsersStub struct {
	userId         int64
	authenticated  bool
	subscriptionId *string
	status         int64
}

func (users *DomainsUsersStub) Authenticate(email *string, _ *string) (*model.User, error) {
	if users.authenticated {
		return &model.User{Id: users.userId, Email: *email, Active: true, SubscriptionId: users.subscriptionId, Status: users.status}, nil
	}
	return nil, fmt.Errorf("authentication failed")
}

type DetectorStub struct {
	changed bool
}

func (d *DetectorStub) Changed(
	_ bool,
	_ *string,
	_ *string,
	_ *string,
	_ *string,
	_ bool,
	_ *string,
	_ bool,
	_ *string,
	_ *string,
	_ *string,
	_ *string,
	_ bool,
	_ *string) bool {
	return d.changed
}

func TestAcquireFreeDomain_ExistingMine(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "test123.syncloud.it"
	password := "password"
	email := "test@example.com"
	mac := "11:22:33:44:55:66"
	deviceName := "name"
	deviceTitle := "title"
	request := model.DomainAcquireRequest{Email: &email, Password: &password, Domain: &domain, DeviceMacAddress: &mac, DeviceName: &deviceName, DeviceTitle: &deviceTitle}
	_, err := domains.DomainAcquire(request, "")

	assert.Nil(t, err)
	assert.True(t, db.updated)
	assert.False(t, db.inserted)
}

func TestAcquireFreeDomain_ExistingNotMine(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 2}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	userDomain := "test.syncloud.it"
	password := "password"
	email := "test@example.com"
	mac := "11:22:33:44:55:66"
	deviceName := "name"
	deviceTitle := "title"
	request := model.DomainAcquireRequest{Email: &email, Password: &password, DeprecatedUserDomain: &userDomain, DeviceMacAddress: &mac, DeviceName: &deviceName, DeviceTitle: &deviceTitle}
	_, err := domains.DomainAcquire(request, "")

	assert.NotNil(t, err)
	assert.False(t, db.updated)
	assert.False(t, db.inserted)

}

func TestAcquireFreeDomain_Available(t *testing.T) {
	db := &DomainsDbStub{found: false}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "test123.syncloud.it"
	password := "password"
	email := "test@example.com"
	mac := "11:22:33:44:55:66"
	deviceName := "name"
	deviceTitle := "title"
	request := model.DomainAcquireRequest{Email: &email, Password: &password, Domain: &domain, DeviceMacAddress: &mac, DeviceName: &deviceName, DeviceTitle: &deviceTitle}
	_, err := domains.DomainAcquire(request, "")

	assert.Nil(t, err)
	assert.False(t, db.updated)
	assert.True(t, db.inserted)

}

func TestAcquirePremiumDomain_FreeUser_NotAvailable(t *testing.T) {
	db := &DomainsDbStub{found: false}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "example.com"
	password := "password"
	email := "test@example.com"
	mac := "11:22:33:44:55:66"
	deviceName := "name"
	deviceTitle := "title"
	request := model.DomainAcquireRequest{Email: &email, Password: &password, Domain: &domain, DeviceMacAddress: &mac, DeviceName: &deviceName, DeviceTitle: &deviceTitle}
	_, err := domains.DomainAcquire(request, "")

	assert.NotNil(t, err)

}

func TestAcquirePremiumDomain_PremiumUser_Available(t *testing.T) {
	db := &DomainsDbStub{found: false}
	dnsStub := &DnsStub{}
	subscriptionId := "1"
	users := &DomainsUsersStub{authenticated: true, userId: 1, subscriptionId: &subscriptionId}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "example.com"
	password := "password"
	email := "test@example.com"
	mac := "11:22:33:44:55:66"
	deviceName := "name"
	deviceTitle := "title"
	request := model.DomainAcquireRequest{Email: &email, Password: &password, Domain: &domain, DeviceMacAddress: &mac, DeviceName: &deviceName, DeviceTitle: &deviceTitle}
	_, err := domains.DomainAcquire(request, "")

	assert.Nil(t, err)
	assert.False(t, db.updated)
	assert.True(t, db.inserted)

}

func TestFreeAvailability_SameUser(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "test123.syncloud.it"
	password := "password"
	email := "test@example.com"
	request := model.DomainAvailabilityRequest{Email: &email, Password: &password, Domain: &domain}
	result, err := domains.Availability(request)

	assert.Nil(t, err)
	assert.NotNil(t, result)

}

func TestFreeAvailability_OtherUser(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 2}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "test.syncloud.it"
	password := "password"
	email := "test@example.com"
	request := model.DomainAvailabilityRequest{Email: &email, Password: &password, Domain: &domain}
	result, err := domains.Availability(request)

	assert.NotNil(t, err)
	assert.Nil(t, result)

}

func TestFreeAvailability_Available(t *testing.T) {
	db := &DomainsDbStub{found: false}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "test123.syncloud.it"
	password := "password"
	email := "test@example.com"
	request := model.DomainAvailabilityRequest{Email: &email, Password: &password, Domain: &domain}
	result, err := domains.Availability(request)

	assert.Nil(t, err)
	assert.Nil(t, result)

}

func TestPremiumAvailability_FreeUser_NotAvailable(t *testing.T) {
	db := &DomainsDbStub{found: false}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "example.com"
	password := "password"
	email := "test@example.com"
	request := model.DomainAvailabilityRequest{Email: &email, Password: &password, Domain: &domain}
	result, err := domains.Availability(request)

	assert.NotNil(t, err)
	assert.Nil(t, result)

}

func TestPremiumAvailability_PremiumUser_NotAvailable(t *testing.T) {
	db := &DomainsDbStub{found: false}
	dnsStub := &DnsStub{}
	subscriptionId := "1"
	users := &DomainsUsersStub{authenticated: true, userId: 1, subscriptionId: &subscriptionId}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "", &DetectorStub{}, "")
	domain := "example.com"
	password := "password"
	email := "test@example.com"
	request := model.DomainAvailabilityRequest{Email: &email, Password: &password, Domain: &domain}
	result, err := domains.Availability(request)

	assert.Nil(t, err)
	assert.Nil(t, result)

}

func TestDeleteDomain_Free_DeleteRecords(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	err := domains.DeleteDomain(1, "test.syncloud.it")

	assert.Nil(t, err)
	assert.False(t, dnsStub.hostedZoneDeleted)
	assert.True(t, dnsStub.recordsDeleted)
	assert.False(t, dnsStub.certbotDeleted)
	assert.True(t, db.deleted)

}

func TestDeleteDomain_Premium_DeleteRecordsAndHostedZone(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "2", &DetectorStub{}, "")
	err := domains.DeleteDomain(1, "test.com")

	assert.Nil(t, err)
	assert.True(t, dnsStub.hostedZoneDeleted)
	assert.True(t, dnsStub.recordsDeleted)
	assert.True(t, dnsStub.certbotDeleted)
	assert.True(t, db.deleted)

}

func TestDeleteDomain_Premium_DeleteRecordsAndHostedZone_IgnoreNoSuchHostedZoneError(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	dnsStub := &DnsStub{error: awserr.New(route53.ErrCodeNoSuchHostedZone, "not found", nil)}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "2", &DetectorStub{}, "")
	err := domains.DeleteDomain(1, "test.com")

	assert.Nil(t, err)
	assert.False(t, dnsStub.hostedZoneDeleted)
	assert.False(t, dnsStub.recordsDeleted)
	assert.False(t, dnsStub.certbotDeleted)
	assert.True(t, db.deleted)

}

func TestGetDomains_Free_NoNameServers(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domainService := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	domains, err := domainService.GetDomains(&model.User{Id: 1})

	assert.Nil(t, err)
	assert.Empty(t, domains[0].NameServers)
}

func TestGetDomains_Premium_NameServers(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domainService := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "2", &DetectorStub{}, "")
	domains, err := domainService.GetDomains(&model.User{Id: 1})

	assert.Nil(t, err)
	assert.NotEmpty(t, domains[0].NameServers)
}

func TestDomains_Update_Ipv6_Changed(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	ipv6 := "fe80::0000:0000:0000:0000"
	requestIp := "fe80::1111:1111:1111:1111"
	webLocalPort := 443
	webProtocol := "https"
	detector := &DetectorStub{changed: true}
	domainService := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "2", detector, "")
	domain, err := domainService.Update(model.DomainUpdateRequest{
		MapLocalAddress: false,
		WebLocalPort:    &webLocalPort,
		WebProtocol:     &webProtocol,
		Token:           &token,
		Ipv6:            &ipv6,
		Ipv4Enabled:     false,
		Ipv6Enabled:     true,
	}, &requestIp)

	assert.Nil(t, err)
	assert.Equal(t, "fe80::0000:0000:0000:0000", *domain.Ipv6)
	assert.True(t, db.updated)
	assert.True(t, dnsStub.updated)
}

func TestDomains_Update_Os(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	os := "buster"
	domainService := NewDomains(&DnsStub{}, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	_, err := domainService.Update(model.DomainUpdateRequest{
		WebLocalPort: &webLocalPort,
		WebProtocol:  &webProtocol,
		Token:        &token,
		Ipv4Enabled:  true,
		Os:           &os,
	}, &requestIp)

	assert.Nil(t, err)
	assert.Equal(t, "buster", *db.saved.Os)
}

func TestDomains_Update_Kernel(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	kernel := "5.11.0-odroid-arm64"
	domainService := NewDomains(&DnsStub{}, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	_, err := domainService.Update(model.DomainUpdateRequest{
		WebLocalPort: &webLocalPort,
		WebProtocol:  &webProtocol,
		Token:        &token,
		Ipv4Enabled:  true,
		Kernel:       &kernel,
	}, &requestIp)

	assert.Nil(t, err)
	assert.Equal(t, "5.11.0-odroid-arm64", *db.saved.Kernel)
}

func TestDomains_Update_OsUpgradeStatus(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	status := "waiting for snapd 678, installed 671"
	domainService := NewDomains(&DnsStub{}, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	_, err := domainService.Update(model.DomainUpdateRequest{
		WebLocalPort:    &webLocalPort,
		WebProtocol:     &webProtocol,
		Token:           &token,
		Ipv4Enabled:     true,
		OsUpgradeStatus: &status,
	}, &requestIp)

	assert.Nil(t, err)
	assert.Equal(t, "waiting for snapd 678, installed 671", *db.saved.OsUpgradeStatus)
}

func TestDomains_Update_OsUpgradeStatus_KeptWhenNotReported(t *testing.T) {
	previous := "waiting for snapd 678, installed 671"
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1", osUpgradeStatus: &previous}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	domainService := NewDomains(&DnsStub{}, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	_, err := domainService.Update(model.DomainUpdateRequest{
		WebLocalPort: &webLocalPort,
		WebProtocol:  &webProtocol,
		Token:        &token,
		Ipv4Enabled:  true,
	}, &requestIp)

	assert.Nil(t, err)
	assert.Equal(t, "waiting for snapd 678, installed 671", *db.saved.OsUpgradeStatus)
}

func TestDomains_Update_OsUpgradeStatus_Truncated(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	status := strings.Repeat("é", 300)
	domainService := NewDomains(&DnsStub{}, db, users, metrics.New(), "syncloud.it", "1", &DetectorStub{}, "")
	_, err := domainService.Update(model.DomainUpdateRequest{
		WebLocalPort:    &webLocalPort,
		WebProtocol:     &webProtocol,
		Token:           &token,
		Ipv4Enabled:     true,
		OsUpgradeStatus: &status,
	}, &requestIp)

	assert.Nil(t, err)
	assert.Equal(t, strings.Repeat("é", 255), *db.saved.OsUpgradeStatus)
}

func TestDomains_Update_LockedUser_Error(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1", userStatus: model.StatusLocked}
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	ipv6 := "fe80::0000:0000:0000:0000"
	requestIp := "fe80::1111:1111:1111:1111"
	webLocalPort := 443
	webProtocol := "https"
	detector := &DetectorStub{changed: true}
	domainService := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "2", detector, "")
	_, err := domainService.Update(model.DomainUpdateRequest{
		MapLocalAddress: false,
		WebLocalPort:    &webLocalPort,
		WebProtocol:     &webProtocol,
		Token:           &token,
		Ipv6:            &ipv6,
		Ipv4Enabled:     false,
		Ipv6Enabled:     true,
	}, &requestIp)

	assert.Error(t, err)
}

func updateWithMailRelay(db *DomainsDbStub, mailRelay bool) (*model.Domain, error) {
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	detector := &DetectorStub{changed: true}
	domainService := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "1", detector, "")
	return domainService.Update(model.DomainUpdateRequest{
		WebLocalPort: &webLocalPort,
		WebProtocol:  &webProtocol,
		Token:        &token,
		Ipv4Enabled:  true,
		MailRelay:    mailRelay,
	}, &requestIp)
}

func updateRelayWithoutAddressChange(db *DomainsDbStub, relay bool) *DnsStub {
	dnsStub := &DnsStub{}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	token := "123"
	requestIp := "10.0.0.1"
	webLocalPort := 443
	webProtocol := "https"
	db.ip = &requestIp
	domainService := NewDomains(dnsStub, db, users, metrics.New(), "syncloud.it", "1", change.New(), "")
	_, _ = domainService.Update(model.DomainUpdateRequest{
		WebLocalPort: &webLocalPort,
		WebProtocol:  &webProtocol,
		Token:        &token,
		Ipv4Enabled:  true,
		Relay:        relay,
	}, &requestIp)
	return dnsStub
}

func TestDomains_Update_RelayTurnedOnRewritesDns(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}

	dnsStub := updateRelayWithoutAddressChange(db, true)

	assert.True(t, dnsStub.updated, "turning the relay on must move the mx record")
}

func TestDomains_Update_RelayTurnedOffRewritesDns(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1", relay: true}

	dnsStub := updateRelayWithoutAddressChange(db, false)

	assert.True(t, dnsStub.updated, "turning the relay off must move the mx record back")
}

func TestDomains_Update_UnchangedRelayLeavesDnsAlone(t *testing.T) {
	dmarc := model.DmarcPolicy
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1", dmarc: &dmarc}

	dnsStub := updateRelayWithoutAddressChange(db, false)

	assert.False(t, dnsStub.updated)
}

func acquireCounts(t *testing.T, m *metrics.Metrics) map[string]float64 {
	registry := prometheus.NewPedanticRegistry()
	assert.Nil(t, registry.Register(m))
	families, err := registry.Gather()
	assert.Nil(t, err)
	counts := map[string]float64{}
	for _, family := range families {
		if family.GetName() != "redirect_domain_acquire_total" {
			continue
		}
		for _, metric := range family.GetMetric() {
			key := ""
			for _, pair := range metric.GetLabel() {
				if key != "" {
					key += ","
				}
				key += pair.GetName() + "=" + pair.GetValue()
			}
			counts[key] = metric.GetCounter().GetValue()
		}
	}
	return counts
}

func acquireRequest(domain string) model.DomainAcquireRequest {
	password := "password"
	email := "test@example.com"
	mac := "11:22:33:44:55:66"
	deviceName := "name"
	deviceTitle := "title"
	return model.DomainAcquireRequest{
		Email:            &email,
		Password:         &password,
		Domain:           &domain,
		DeviceMacAddress: &mac,
		DeviceName:       &deviceName,
		DeviceTitle:      &deviceTitle,
	}
}

func TestDomainAcquire_CountsAFirstTimeDeviceOfANonPayingUser(t *testing.T) {
	m := metrics.New()
	db := &DomainsDbStub{found: false}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(&DnsStub{}, db, users, m, "syncloud.it", "", &DetectorStub{}, "")

	_, err := domains.DomainAcquire(acquireRequest("test123.syncloud.it"), "")

	assert.Nil(t, err)
	assert.True(t, db.inserted)
	assert.Equal(t, map[string]float64{"domain=new,owner=free": 1}, acquireCounts(t, m))
}

func TestDomainAcquire_CountsAReinstallSeparatelyAndNotesTheOwnerPays(t *testing.T) {
	m := metrics.New()
	db := &DomainsDbStub{found: true, userId: 1}
	users := &DomainsUsersStub{authenticated: true, userId: 1, status: model.StatusSubscribed}
	domains := NewDomains(&DnsStub{}, db, users, m, "syncloud.it", "", &DetectorStub{}, "")

	_, err := domains.DomainAcquire(acquireRequest("test123.syncloud.it"), "")

	assert.Nil(t, err)
	assert.True(t, db.updated)
	assert.False(t, db.inserted)
	assert.Equal(t, map[string]float64{"domain=existing,owner=subscriber": 1}, acquireCounts(t, m))
}

func TestDomainAcquire_CountsNothingWhenTheDomainIsSomeoneElses(t *testing.T) {
	m := metrics.New()
	db := &DomainsDbStub{found: true, userId: 2}
	users := &DomainsUsersStub{authenticated: true, userId: 1}
	domains := NewDomains(&DnsStub{}, db, users, m, "syncloud.it", "", &DetectorStub{}, "")

	_, err := domains.DomainAcquire(acquireRequest("test123.syncloud.it"), "")

	assert.NotNil(t, err)
	assert.Empty(t, acquireCounts(t, m))
}

func TestDomains_Update_PublishesDmarcForADomainThatNeverHadIt(t *testing.T) {
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1"}

	dnsStub := updateRelayWithoutAddressChange(db, false)

	assert.True(t, dnsStub.updated, "a domain without dmarc must get its records rewritten")
	assert.Equal(t, model.DmarcPolicy, *db.saved.Dmarc)
}

func TestDomains_Update_KeepsDmarcWhenNothingChanged(t *testing.T) {
	dmarc := model.DmarcPolicy
	db := &DomainsDbStub{found: true, userId: 1, hostedZoneId: "1", dmarc: &dmarc}

	dnsStub := updateRelayWithoutAddressChange(db, false)

	assert.False(t, dnsStub.updated)
	assert.Equal(t, model.DmarcPolicy, *db.saved.Dmarc)
}
