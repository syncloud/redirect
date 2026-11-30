package user

import (
	"github.com/syncloud/redirect/model"
	"go.uber.org/zap"
	"time"
)

type Database interface {
	GetNextUserId(after int64) (int64, error)
	GetUser(id int64) (*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUser(userId int64) error
	DeleteActions(userId int64) error
	DeleteActionsCreatedBefore(actionTypeId uint64, before time.Time) (int64, error)
	GetExpiredInactiveUserIds(activationActionTypeId uint64, before time.Time, limit int) ([]int64, error)
}

const expiredActivationBatchSize = 100

type State interface {
	Get() (int64, error)
	Set(userId int64) error
}

type Mail interface {
	SendWelcome(to string) error
	SendPlanEnding(to string, endsAt time.Time) error
	SendPlanReminder(to string) error
	SendAccountLockSoon(to string) error
	SendAccountLocked(to string) error
	SendAccountRemoved(to string) error
	SendPlanUnSubscribed(to string) error
}

type Remover interface {
	DeleteAllDomains(userId int64) error
}

type SubscriptionChecker interface {
	IsActive(subscriptionType int, id string) (bool, error)
	PaidThrough(subscriptionType int, id string) (time.Time, error)
}

type Cleaner struct {
	database               Database
	state                  State
	mail                   Mail
	remover                Remover
	checker                SubscriptionChecker
	passwordActionTypeId   uint64
	passwordTokenTtl       time.Duration
	activationActionTypeId uint64
	activationTokenTtl     time.Duration
	emailActionTypeId      uint64
	emailTokenTtl          time.Duration
	enabled                bool
	logger                 *zap.Logger
}

func NewCleaner(
	database Database,
	state State,
	mail Mail,
	remover Remover,
	checker SubscriptionChecker,
	passwordActionTypeId uint64,
	passwordTokenTtl time.Duration,
	activationActionTypeId uint64,
	activationTokenTtl time.Duration,
	emailActionTypeId uint64,
	emailTokenTtl time.Duration,
	enabled bool,
	logger *zap.Logger) *Cleaner {
	return &Cleaner{
		database:               database,
		state:                  state,
		mail:                   mail,
		remover:                remover,
		checker:                checker,
		passwordActionTypeId:   passwordActionTypeId,
		passwordTokenTtl:       passwordTokenTtl,
		activationActionTypeId: activationActionTypeId,
		activationTokenTtl:     activationTokenTtl,
		emailActionTypeId:      emailActionTypeId,
		emailTokenTtl:          emailTokenTtl,
		enabled:                enabled,
		logger:                 logger,
	}
}

func (c *Cleaner) Start() error {
	if !c.enabled {
		c.logger.Warn("user cleaner is disabled")
		return nil
	}

	go func() {
		for {
			now := time.Now()
			err := c.PurgeExpiredPasswordActions(now)
			if err != nil {
				c.logger.Error("unable to purge expired password actions", zap.Error(err))
			}
			err = c.PurgeExpiredEmailActions(now)
			if err != nil {
				c.logger.Error("unable to purge expired email actions", zap.Error(err))
			}
			err = c.PurgeExpiredActivations(now)
			if err != nil {
				c.logger.Error("unable to purge expired activations", zap.Error(err))
			}
			err = c.Clean(now)
			if err != nil {
				c.logger.Error("unable to clean users", zap.Error(err))
			}
			time.Sleep(60 * time.Second)
		}
	}()
	return nil
}

func (c *Cleaner) PurgeExpiredPasswordActions(now time.Time) error {
	deleted, err := c.database.DeleteActionsCreatedBefore(c.passwordActionTypeId, now.Add(-c.passwordTokenTtl))
	if err != nil {
		return err
	}
	if deleted > 0 {
		c.logger.Info("purged expired password actions", zap.Int64("count", deleted))
	}
	return nil
}

func (c *Cleaner) PurgeExpiredEmailActions(now time.Time) error {
	deleted, err := c.database.DeleteActionsCreatedBefore(c.emailActionTypeId, now.Add(-c.emailTokenTtl))
	if err != nil {
		return err
	}
	if deleted > 0 {
		c.logger.Info("purged expired email actions", zap.Int64("count", deleted))
	}
	return nil
}

func (c *Cleaner) PurgeExpiredActivations(now time.Time) error {
	ids, err := c.database.GetExpiredInactiveUserIds(c.activationActionTypeId, now.Add(-c.activationTokenTtl), expiredActivationBatchSize)
	if err != nil {
		return err
	}
	for _, id := range ids {
		err = c.remover.DeleteAllDomains(id)
		if err != nil {
			return err
		}
		err = c.database.DeleteActions(id)
		if err != nil {
			return err
		}
		err = c.database.DeleteUser(id)
		if err != nil {
			return err
		}
	}
	if len(ids) > 0 {
		c.logger.Info("purged expired unactivated users", zap.Int("count", len(ids)))
	}
	return nil
}

func (c *Cleaner) Clean(now time.Time) error {
	userId, err := c.state.Get()
	if err != nil {
		return err
	}

	id, err := c.database.GetNextUserId(userId)
	if err != nil {
		return err
	}
	c.logger.Info("cleaner", zap.Int64("user id", id))

	if id == 0 {
		return c.state.Set(id)
	}
	user, err := c.database.GetUser(id)
	if err != nil {
		return err
	}
	if !user.Active {
		return c.state.Set(id)
	}
	if user.IsSubscribed() {
		c.logger.Info("cleaner user subscribed")

		if !user.IsAutoManaged() {
			c.logger.Info("cleaner subscription type is not auto-managed")

			return c.state.Set(id)
		}

		active, err := c.checker.IsActive(*user.SubscriptionType, *user.SubscriptionId)
		if err != nil {
			return err
		}
		if active {
			return c.state.Set(id)
		}

		paidThrough, err := c.checker.PaidThrough(*user.SubscriptionType, *user.SubscriptionId)
		if err != nil {
			return err
		}
		if now.Before(paidThrough) {
			c.logger.Info("subscription is not active but the paid period has not ended",
				zap.Int("type", *user.SubscriptionType),
				zap.Time("paid through", paidThrough))

			if user.IsPlanEndingEmailSent() {
				return c.state.Set(id)
			}
			user.PlanEndingEmailSent(now)
			err = c.database.UpdateUser(user)
			if err != nil {
				return err
			}
			err = c.mail.SendPlanEnding(user.Email, paidThrough)
			if err != nil {
				return err
			}

			return c.state.Set(id)
		}

		c.logger.Info("subscription is not active", zap.Int("type", *user.SubscriptionType))
		user.UnSubscribe(now)
		err = c.database.UpdateUser(user)
		if err != nil {
			return err
		}
		err = c.remover.DeleteAllDomains(id)
		if err != nil {
			return err
		}
		return c.mail.SendPlanUnSubscribed(user.Email)

	}
	if user.IsStatusCreated() {
		user.WelcomeEmailSent(now)
		err = c.database.UpdateUser(user)
		if err != nil {
			return err
		}
		err = c.mail.SendWelcome(user.Email)
		if err != nil {
			return err
		}
	}
	if user.IsReadyForPlanEmail(now) {
		user.PlanEmailSent(now)
		err = c.database.UpdateUser(user)
		if err != nil {
			return err
		}
		err = c.mail.SendPlanReminder(user.Email)
		if err != nil {
			return err
		}
	}
	if user.IsReadyForLockEmail(now) {
		user.LockEmailSent(now)
		err = c.database.UpdateUser(user)
		if err != nil {
			return err
		}
		err = c.mail.SendAccountLockSoon(user.Email)
		if err != nil {
			return err
		}
	}
	if user.IsReadyForAccountLock(now) {
		user.Lock(now)
		err = c.remover.DeleteAllDomains(id)
		if err != nil {
			return err
		}
		err = c.database.UpdateUser(user)
		if err != nil {
			return err
		}
		err = c.mail.SendAccountLocked(user.Email)
		if err != nil {
			return err
		}
	}
	if user.IsReadyForAccountRemove(now) {
		err = c.remover.DeleteAllDomains(id)
		if err != nil {
			return err
		}
		err = c.database.DeleteActions(user.Id)
		if err != nil {
			return err
		}
		err = c.database.DeleteUser(user.Id)
		if err != nil {
			return err
		}
		err = c.mail.SendAccountRemoved(user.Email)
		if err != nil {
			return err
		}
	}
	return c.state.Set(id)
}
