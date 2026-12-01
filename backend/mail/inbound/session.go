package inbound

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/emersion/go-smtp"
	"github.com/syncloud/redirect/mail"
	"go.uber.org/zap"
)

var (
	ErrOverLimit     = errors.New("monthly relay limit exceeded, try again later")
	ErrUnreachable   = errors.New("device is not reachable, try again later")
	ErrNoRecipients  = errors.New("no valid recipients")
	ErrMixedDomains  = errors.New("too many recipients, send to one domain per message")
	ErrDeviceFailure = errors.New("device connection failed")
	ErrDeviceTls     = errors.New("device tls upgrade failed")
)

type Session struct {
	router      *Router
	dialer      DeviceDialer
	traffic     Traffic
	connections *mail.Connections
	inFlight    *mail.InFlight
	hostname    string
	peer        string
	helo        string
	secure      bool
	logger      *zap.Logger

	from   string
	domain string
	client *smtp.Client
}

func (s *Session) Mail(from string, _ *smtp.MailOptions) error {
	s.release()
	s.from = from
	return nil
}

func (s *Session) Rcpt(to string, _ *smtp.RcptOptions) error {
	domain, err := s.router.Route(to)
	if err != nil {
		s.logger.Info("inbound recipient rejected", zap.String("to", to), zap.Error(err))
		return routeError(err)
	}
	if s.domain == "" {
		if s.traffic.OverLimit(domain) {
			s.logger.Info("inbound over the monthly limit", zap.String("domain", domain))
			return tryAgain(ErrOverLimit, smtp.EnhancedCode{4, 5, 3})
		}
		if err := s.connect(domain); err != nil {
			return err
		}
	} else if !strings.EqualFold(domain, s.domain) {
		s.logger.Info("inbound second domain deferred",
			zap.String("bound", s.domain), zap.String("deferred", domain))
		return &smtp.SMTPError{
			Code:         452,
			EnhancedCode: smtp.EnhancedCode{4, 5, 3},
			Message:      ErrMixedDomains.Error(),
		}
	}
	if err := s.client.Rcpt(to, nil); err != nil {
		return relayError(err)
	}
	return nil
}

func (s *Session) Data(r io.Reader) error {
	if s.client == nil {
		return &smtp.SMTPError{
			Code:         503,
			EnhancedCode: smtp.EnhancedCode{5, 5, 1},
			Message:      ErrNoRecipients.Error(),
		}
	}
	if !s.inFlight.Acquire() {
		return tryAgain(mail.ErrBusy, smtp.EnhancedCode{4, 3, 2})
	}
	defer s.inFlight.Release()

	writer, err := s.client.Data()
	if err != nil {
		return relayError(err)
	}
	written, err := io.Copy(writer, r)
	s.traffic.Record(s.domain, written)
	if err != nil {
		_ = writer.Close()
		return relayError(err)
	}
	if err := writer.Close(); err != nil {
		s.logger.Info("inbound rejected by device",
			zap.String("domain", s.domain), zap.Error(err))
		return relayError(err)
	}
	s.logger.Info("inbound delivered", zap.String("domain", s.domain))
	return nil
}

func (s *Session) connect(domain string) error {
	client, err := s.open(domain, s.secure)
	if errors.Is(err, ErrDeviceTls) {
		s.logger.Info("device tls failed, relaying in cleartext",
			zap.String("domain", domain), zap.Error(err))
		client, err = s.open(domain, false)
	}
	if err != nil {
		return err
	}
	if err := client.Mail(s.from, nil); err != nil {
		_ = client.Close()
		return relayError(err)
	}
	s.client = client
	s.domain = domain
	return nil
}

func (s *Session) open(domain string, secure bool) (*smtp.Client, error) {
	connection, err := s.dialer.Dial(domain)
	if err != nil {
		s.logger.Info("cannot reach the device through the tunnel",
			zap.String("domain", domain), zap.Error(err))
		return nil, tryAgain(ErrUnreachable, smtp.EnhancedCode{4, 4, 1})
	}
	helo, err := Announce(connection, s.hostname, Client{
		Address: s.peer,
		Helo:    s.helo,
	})
	if err != nil {
		_ = connection.Close()
		s.logger.Info("cannot announce the client to the device",
			zap.String("domain", domain), zap.Error(err))
		return nil, relayError(err)
	}
	if secure {
		upgraded, err := Upgrade(connection, helo, domain, DialTimeout)
		if err != nil {
			_ = connection.Close()
			return nil, fmt.Errorf("%w: %v", ErrDeviceTls, err)
		}
		connection = upgraded
	}
	client := smtp.NewClient(connection)
	if err := client.Hello(helo); err != nil {
		_ = client.Close()
		return nil, relayError(err)
	}
	return client, nil
}

func (s *Session) Reset() {
	s.release()
	s.from = ""
}

func (s *Session) Logout() error {
	s.release()
	s.connections.Release(s.peer)
	return nil
}

func (s *Session) release() {
	if s.client != nil {
		_ = s.client.Quit()
		s.client = nil
	}
	s.domain = ""
}

func relayError(err error) error {
	var relayed *smtp.SMTPError
	if errors.As(err, &relayed) {
		return relayed
	}
	return tryAgain(ErrDeviceFailure, smtp.EnhancedCode{4, 4, 2})
}

func routeError(err error) error {
	switch {
	case errors.Is(err, ErrNoSuchDomain), errors.Is(err, ErrNotAccepted):
		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 1, 2}, Message: err.Error()}
	default:
		return tryAgain(err, smtp.EnhancedCode{4, 3, 0})
	}
}

func tryAgain(err error, code smtp.EnhancedCode) error {
	return &smtp.SMTPError{Code: 451, EnhancedCode: code, Message: err.Error()}
}
