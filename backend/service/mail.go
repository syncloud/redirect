package service

import (
	"fmt"
	"github.com/syncloud/redirect/model"
	"github.com/syncloud/redirect/product"
	"github.com/syncloud/redirect/smtp"
	"go.uber.org/zap"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

type Mail struct {
	smtp                        *smtp.Smtp
	resetPasswordTemplatePath   string
	setPasswordTemplatePath     string
	passwordChangedPath         string
	emailChangeConfirmPath      string
	emailChangedPath            string
	activateTemplatePath        string
	planSubscribeTemplatePath   string
	planUnSubscribeTemplatePath string
	planEndingTemplatePath      string
	releaseAnnouncementPath     string
	dnsCleanPath                string
	welcomePath                 string
	planReminderPath            string
	accountLockSoonPath         string
	accountLockedPath           string
	accountRemovedPath          string
	relayLimitWarningPath       string
	mailRelayLimitWarningPath   string
	deviceOrderPath             string
	deviceOrderCustomerPath     string
	deviceOrderStatusPath       string
	deviceOrderStuckPath        string
	from                        string
	subjectPrefix               string
	deviceErrorTo               string
	mainDomain                  string
	siteDomain                  string
	logger                      *zap.Logger
}

func NewMail(smtp *smtp.Smtp,
	mailPath string,
	from string,
	subjectPrefix string,
	deviceErrorTo string,
	mainDomain string,
	siteDomain string,
	logger *zap.Logger,
) *Mail {

	return &Mail{
		smtp:                        smtp,
		subjectPrefix:               subjectPrefix,
		resetPasswordTemplatePath:   mailPath + "/reset_password.txt",
		setPasswordTemplatePath:     mailPath + "/set_password.txt",
		passwordChangedPath:         mailPath + "/password_changed.txt",
		emailChangeConfirmPath:      mailPath + "/email_change_confirm.txt",
		emailChangedPath:            mailPath + "/email_changed.txt",
		activateTemplatePath:        mailPath + "/activate.txt",
		planSubscribeTemplatePath:   mailPath + "/plan_subscribe.txt",
		planUnSubscribeTemplatePath: mailPath + "/plan_unsubscribe.txt",
		planEndingTemplatePath:      mailPath + "/plan_ending.txt",
		releaseAnnouncementPath:     mailPath + "/release_announcement.txt",
		dnsCleanPath:                mailPath + "/dns_clean.txt",
		welcomePath:                 mailPath + "/welcome.txt",
		planReminderPath:            mailPath + "/plan_reminder.txt",
		accountLockSoonPath:         mailPath + "/account_lock_soon.txt",
		accountLockedPath:           mailPath + "/account_locked.txt",
		accountRemovedPath:          mailPath + "/account_removed.txt",
		relayLimitWarningPath:       mailPath + "/relay_limit_warning.txt",
		mailRelayLimitWarningPath:   mailPath + "/mail_relay_limit_warning.txt",
		deviceOrderPath:             mailPath + "/device_order.txt",
		deviceOrderCustomerPath:     mailPath + "/device_order_customer.txt",
		deviceOrderStatusPath:       mailPath + "/device_order_status.txt",
		deviceOrderStuckPath:        mailPath + "/device_order_stuck.txt",
		from:                        from,
		deviceErrorTo:               deviceErrorTo,
		mainDomain:                  mainDomain,
		siteDomain:                  siteDomain,
		logger:                      logger,
	}
}

func (m *Mail) SendResetPassword(to string, token string) error {
	return m.SendNotification(m.resetPasswordTemplatePath, map[string]string{
		"token":  token,
		"domain": m.mainDomain,
	}, to)
}

func (m *Mail) SendSetPassword(to string) error {
	return m.SendNotification(m.setPasswordTemplatePath, map[string]string{}, to)
}

func (m *Mail) SendPasswordChanged(to string) error {
	return m.SendNotification(m.passwordChangedPath, map[string]string{
		"domain": m.mainDomain,
	}, to)
}

func (m *Mail) SendEmailChangeConfirm(to string, token string) error {
	return m.SendNotification(m.emailChangeConfirmPath, map[string]string{
		"token":  token,
		"domain": m.mainDomain,
	}, to)
}

func (m *Mail) SendEmailChanged(to string, email string) error {
	return m.SendNotification(m.emailChangedPath, map[string]string{
		"email": email,
	}, to)
}

func (m *Mail) SendActivate(to string, token string) error {
	return m.SendNotification(m.activateTemplatePath, map[string]string{
		"token":  token,
		"domain": m.mainDomain,
	}, to)
}

func (m *Mail) SendPlanSubscribed(to string) error {
	return m.SendNotification(m.planSubscribeTemplatePath, map[string]string{
		"domain": m.mainDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendDeviceOrderStuck(order *product.Order, reason string) error {
	return m.SendNotification(m.deviceOrderStuckPath, map[string]string{
		"number":             strconv.FormatInt(order.Id, 10),
		"reason":             reason,
		"provider":           order.Provider,
		"provider_reference": order.ProviderReference,
	}, m.deviceErrorTo)
}

func (m *Mail) SendDeviceOrderStatus(order *product.Order, device, option, message string) error {
	to := []string{m.deviceErrorTo}
	if order.Email != "" {
		to = append([]string{order.Email}, to...)
	}
	return m.SendNotification(m.deviceOrderStatusPath, map[string]string{
		"number":  strconv.FormatInt(order.Id, 10),
		"device":  device,
		"option":  option,
		"status":  order.Status,
		"ordered": order.CreatedAt.Format("2006-01-02"),
		"message": message,
	}, to...)
}

func (m *Mail) SendDeviceOrderCustomer(order *product.Order, device, option, code string) error {
	return m.SendNotification(m.deviceOrderCustomerPath, map[string]string{
		"code":      code,
		"number":    strconv.FormatInt(order.Id, 10),
		"name":      order.Name,
		"device":    device,
		"option":    option,
		"total":     product.Money(order.Total),
		"paid_with": order.Provider,
		"address":   order.Address,
		"city":      order.City,
		"postcode":  order.Postcode,
		"country":   order.Country,
	}, order.Email)
}

func (m *Mail) SendDeviceOrder(order *product.Order, device, option string) error {
	account := "no"
	if order.UserId != 0 {
		account = "yes"
	}
	return m.SendNotification(m.deviceOrderPath, map[string]string{
		"account":   account,
		"number":    strconv.FormatInt(order.Id, 10),
		"name":      order.Name,
		"device":    device,
		"option":    option,
		"total":     product.Money(order.Total),
		"paid_with": order.Provider,
		"address":   order.Address,
		"city":      order.City,
		"postcode":  order.Postcode,
		"country":   order.Country,
		"email":     order.Email,
	}, m.deviceErrorTo, m.from)
}

func (m *Mail) SendRelayLimitWarning(to string, usedBytes int64, limitBytes int64) error {
	return m.SendNotification(m.relayLimitWarningPath, map[string]string{
		"domain": m.mainDomain,
		"used":   relayGigabytes(usedBytes),
		"limit":  relayGigabytes(limitBytes),
	}, to)
}

func (m *Mail) SendMailRelayLimitWarning(to string, used int64, limit int64) error {
	warning := model.MailRelayLimitWarning{Domain: m.mainDomain, Used: used, Limit: limit}
	return m.SendNotification(m.mailRelayLimitWarningPath, warning.Subs(), to)
}

func relayGigabytes(bytes int64) string {
	return fmt.Sprintf("%.1f GB", float64(bytes)/(1024*1024*1024))
}

func (m *Mail) SendPlanUnSubscribed(to string) error {
	return m.SendNotification(m.planUnSubscribeTemplatePath, map[string]string{
		"domain": m.mainDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendPlanEnding(to string, endsAt time.Time) error {
	return m.SendNotification(m.planEndingTemplatePath, map[string]string{
		"main_domain": m.mainDomain,
		"ends_at":     endsAt.Format("2 January 2006"),
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendReleaseAnnouncement(to string) error {
	return m.SendNotification(m.releaseAnnouncementPath, map[string]string{
		"domain": m.mainDomain,
	}, to)
}

func (m *Mail) SendDnsCleanNotification(to string, userDomain string) error {
	return m.SendNotification(m.dnsCleanPath, map[string]string{
		"main_domain": m.mainDomain,
		"user_domain": userDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendWelcome(to string) error {
	return m.SendNotification(m.welcomePath, map[string]string{
		"site_domain": m.siteDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendPlanReminder(to string) error {
	return m.SendNotification(m.planReminderPath, map[string]string{
		"main_domain": m.mainDomain,
		"site_domain": m.siteDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendAccountLockSoon(to string) error {
	return m.SendNotification(m.accountLockSoonPath, map[string]string{
		"main_domain": m.mainDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendAccountLocked(to string) error {
	return m.SendNotification(m.accountLockedPath, map[string]string{
		"main_domain": m.mainDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) SendAccountRemoved(to string) error {
	return m.SendNotification(m.accountRemovedPath, map[string]string{
		"main_domain": m.mainDomain,
	}, to, m.deviceErrorTo)
}

func (m *Mail) subject(subject string) string {
	if m.subjectPrefix == "" {
		return subject
	}
	return "[" + m.subjectPrefix + "] " + subject
}

func (m *Mail) SendNotification(template string, subs map[string]string, to ...string) error {
	m.logger.Info("send email notification", zap.String("template", template), zap.Strings("to", to))
	buf, err := os.ReadFile(template)
	if err != nil {
		m.logger.Error("unable to read email template", zap.String("template", template), zap.Error(err))
		return err
	}
	subject, body, err := ParseBody(string(buf), subs)
	if err != nil {
		m.logger.Error("unable to parse email template", zap.String("template", template), zap.Error(err))
		return err
	}
	err = m.smtp.Send(m.from, "text/plain", body, m.subject(subject), to...)
	if err != nil {
		m.logger.Error("unable to send email", zap.Strings("to", to), zap.Error(err))
		return err
	}
	return nil
}

func (m *Mail) SendLogs(to string, data string, includeSupport bool) error {
	body := "Thank you for sharing Syncloud device error info, Syncloud support will get back to you shortly.\n"
	body += "If you need to add more details just reply to this email.\n\n"
	body += data

	log.Printf("sending logs, include support: %v\n", includeSupport)
	recipients := []string{to}
	if includeSupport {
		recipients = append(recipients, m.deviceErrorTo)
	}
	return m.smtp.Send(m.from, "text/plain", body, m.subject("Device error report"), recipients...)
}

func ParseBody(template string, substitution map[string]string) (string, string, error) {
	for k, v := range substitution {
		template = strings.ReplaceAll(template, "{"+k+"}", v)
	}
	parts := strings.SplitN(template, "\n", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("cannot parse template")
	}
	subjectLine := parts[0]
	subject := strings.ReplaceAll(subjectLine, "Subject: ", "")
	return subject, parts[1], nil
}
