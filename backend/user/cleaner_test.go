package user

import (
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/syncloud/redirect/log"
	"github.com/syncloud/redirect/model"
	"github.com/syncloud/redirect/service"
	"testing"
	"time"
)

type DatabaseStub struct {
	user              *model.User
	userDeleted       int64
	actionDeleted     int64
	actions           []*model.Action
	deleteActionErr   error
	expiredInactive   []int64
	expiredBefore     time.Time
	expiredActionType uint64
	usersDeleted      []int64
	actionsDeleted    []int64
}

func (d *DatabaseStub) DeleteUser(userId int64) error {
	d.userDeleted = userId
	d.usersDeleted = append(d.usersDeleted, userId)
	return nil
}

func (d *DatabaseStub) DeleteActions(userId int64) error {
	d.actionDeleted = userId
	d.actionsDeleted = append(d.actionsDeleted, userId)
	return nil
}

func (d *DatabaseStub) GetExpiredInactiveUserIds(activationActionTypeId uint64, before time.Time, _ int) ([]int64, error) {
	d.expiredActionType = activationActionTypeId
	d.expiredBefore = before
	return d.expiredInactive, nil
}

func (d *DatabaseStub) DeleteActionsCreatedBefore(actionTypeId uint64, before time.Time) (int64, error) {
	if d.deleteActionErr != nil {
		return 0, d.deleteActionErr
	}
	var kept []*model.Action
	deleted := int64(0)
	for _, action := range d.actions {
		if action.ActionTypeId == actionTypeId && action.CreatedAt.Before(before) {
			deleted++
			continue
		}
		kept = append(kept, action)
	}
	d.actions = kept
	return deleted, nil
}

func (d *DatabaseStub) UpdateUser(user *model.User) error {
	d.user = user
	return nil
}

func (d *DatabaseStub) GetUser(_ int64) (*model.User, error) {
	return d.user, nil
}

func (d *DatabaseStub) GetNextUserId(_ int64) (int64, error) {
	if d.user == nil {
		return 0, nil
	}
	return d.user.Id, nil
}

type StateStub struct {
	userId int64
}

func (s *StateStub) Get() (int64, error) {
	return s.userId, nil
}

func (s *StateStub) Set(userId int64) error {
	s.userId = userId
	return nil
}

type MailStub struct {
	welcome          bool
	planReminder     bool
	lockSoon         bool
	locked           bool
	removed          bool
	unsubscribed     bool
	planEnding       bool
	planEndingEndsAt time.Time
}

func (m *MailStub) SendPlanUnSubscribed(_ string) error {
	m.unsubscribed = true
	return nil
}

func (m *MailStub) SendAccountRemoved(_ string) error {
	m.removed = true
	return nil
}

func (m *MailStub) SendAccountLockSoon(_ string) error {
	m.lockSoon = true
	return nil
}

func (m *MailStub) SendAccountLocked(_ string) error {
	m.locked = true
	return nil
}

func (m *MailStub) SendWelcome(_ string) error {
	m.welcome = true
	return nil
}

func (m *MailStub) SendPlanReminder(_ string) error {
	m.planReminder = true
	return nil
}

func (m *MailStub) SendPlanEnding(_ string, endsAt time.Time) error {
	m.planEnding = true
	m.planEndingEndsAt = endsAt
	return nil
}

type CheckerStub struct {
	active      bool
	paidThrough time.Time
}

func (c *CheckerStub) IsActive(_ int, _ string) (bool, error) {
	return c.active, nil
}

func (c *CheckerStub) PaidThrough(_ int, _ string) (time.Time, error) {
	return c.paidThrough, nil
}

type RemoverStub struct {
	domainsRemoved       bool
	domainsRemovedUserId int64
}

func (r *RemoverStub) DeleteAllDomains(userId int64) error {
	r.domainsRemoved = true
	r.domainsRemovedUserId = userId
	return nil
}

func newTestCleaner(database Database, state State, mail Mail, remover Remover, checker SubscriptionChecker) *Cleaner {
	return NewCleaner(database, state, mail, remover, checker, service.ActionPassword, time.Hour, service.ActionActivate, 24*time.Hour, service.ActionEmail, 24*time.Hour, true, log.Default())
}

func TestCleaner_Purge_ExpiredPasswordActions(t *testing.T) {
	now := time.Now()
	expired := &model.Action{Id: 1, ActionTypeId: service.ActionPassword, CreatedAt: now.Add(-2 * time.Hour)}
	fresh := &model.Action{Id: 2, ActionTypeId: service.ActionPassword, CreatedAt: now.Add(-time.Minute)}
	activation := &model.Action{Id: 3, ActionTypeId: service.ActionActivate, CreatedAt: now.Add(-10000 * time.Hour)}
	database := &DatabaseStub{actions: []*model.Action{expired, fresh, activation}}

	cleaner := newTestCleaner(database, &StateStub{}, &MailStub{}, &RemoverStub{}, &CheckerStub{})
	err := cleaner.PurgeExpiredPasswordActions(now)

	assert.NoError(t, err)
	assert.Equal(t, []*model.Action{fresh, activation}, database.actions)
}

func TestCleaner_Purge_ExpiredEmailActions(t *testing.T) {
	now := time.Now()
	expired := &model.Action{Id: 1, ActionTypeId: service.ActionEmail, CreatedAt: now.Add(-25 * time.Hour)}
	fresh := &model.Action{Id: 2, ActionTypeId: service.ActionEmail, CreatedAt: now.Add(-time.Hour)}
	password := &model.Action{Id: 3, ActionTypeId: service.ActionPassword, CreatedAt: now.Add(-25 * time.Hour)}
	database := &DatabaseStub{actions: []*model.Action{expired, fresh, password}}

	cleaner := newTestCleaner(database, &StateStub{}, &MailStub{}, &RemoverStub{}, &CheckerStub{})
	err := cleaner.PurgeExpiredEmailActions(now)

	assert.NoError(t, err)
	assert.Equal(t, []*model.Action{fresh, password}, database.actions)
}

func TestCleaner_PurgeExpiredActivations_RemovesSilently(t *testing.T) {
	now := time.Now()
	database := &DatabaseStub{expiredInactive: []int64{3, 7}}
	mail := &MailStub{}
	remover := &RemoverStub{}

	cleaner := newTestCleaner(database, &StateStub{}, mail, remover, &CheckerStub{})
	err := cleaner.PurgeExpiredActivations(now)

	assert.NoError(t, err)
	assert.Equal(t, uint64(service.ActionActivate), database.expiredActionType)
	assert.Equal(t, now.Add(-24*time.Hour), database.expiredBefore)
	assert.Equal(t, []int64{3, 7}, database.actionsDeleted)
	assert.Equal(t, []int64{3, 7}, database.usersDeleted)
	assert.True(t, remover.domainsRemoved)
	assert.False(t, mail.removed)
}

func TestCleaner_PurgeExpiredActivations_Nothing(t *testing.T) {
	database := &DatabaseStub{}
	remover := &RemoverStub{}

	cleaner := newTestCleaner(database, &StateStub{}, &MailStub{}, remover, &CheckerStub{})
	err := cleaner.PurgeExpiredActivations(time.Now())

	assert.NoError(t, err)
	assert.Empty(t, database.usersDeleted)
	assert.False(t, remover.domainsRemoved)
}

func TestCleaner_Clean_Inactive_NoEmails(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: false, RegisteredAt: now}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	cleaner := newTestCleaner(database, state, mail, &RemoverStub{}, &CheckerStub{})

	err := cleaner.Clean(now)

	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsStatusCreated())
	assert.False(t, mail.welcome)
}

func TestCleaner_Purge_Error_DoesNotStopTheUserCursor(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	database := &DatabaseStub{
		user:            &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId},
		deleteActionErr: errors.New("db is down"),
	}
	state := &StateStub{userId: 1}

	cleaner := newTestCleaner(database, state, &MailStub{}, &RemoverStub{}, &CheckerStub{active: true})
	purgeErr := cleaner.PurgeExpiredPasswordActions(now)
	cleanErr := cleaner.Clean(now)

	assert.Error(t, purgeErr)
	assert.NoError(t, cleanErr)
	assert.Equal(t, int64(2), state.userId)
}

func TestCleaner_Clean_Subscribed_Skip(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	database := &DatabaseStub{user: &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId}}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: true}
	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_Locked_Skip(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.Lock(now)
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_StatusCreated_SendWelcome(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true, RegisteredAt: now}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsWelcomeEmailSent())
	assert.True(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_StatusCreated_SendWelcome_Once(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true, RegisteredAt: now}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsWelcomeEmailSent())
	assert.True(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)

	mail.welcome = false
	err = cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_StatusWelcomeSent_LessThan7Days_Skip(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true, RegisteredAt: now.AddDate(0, 0, -6)}
	user.WelcomeEmailSent(now)
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsWelcomeEmailSent())
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_StatusWelcomeSent_MoreThan7Days_SendPlanReminder(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.WelcomeEmailSent(now.AddDate(0, 0, -8))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsPlanEmailSent())
	assert.True(t, mail.planReminder)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_StatusPlanSent_LessThan13Days_Skip(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.PlanEmailSent(now.AddDate(0, 0, -12))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, user.IsPlanEmailSent())
	assert.False(t, mail.lockSoon)
}

func TestCleaner_Clean_StatusPlanSent_MoreThan13Days_SendLockEmail(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.PlanEmailSent(now.AddDate(0, 0, -14))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, user.IsLockEmailSent())
	assert.True(t, mail.lockSoon)
	assert.False(t, mail.locked)
}

func TestCleaner_Clean_Welcome_DoesNotAlsoSendPlanReminder(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, mail.welcome)
	assert.False(t, mail.planReminder)
}

func TestCleaner_Clean_StatusLockSoonSent_LessThan10Days_Skip(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.LockEmailSent(now.AddDate(0, 0, -9))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsLockEmailSent())
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.False(t, mail.locked)
	assert.False(t, remover.domainsRemoved)
}

func TestCleaner_Clean_StatusLockSoonSent_MoreThan10Days_Lock(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.LockEmailSent(now.AddDate(0, 0, -11))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.True(t, user.IsLocked())
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.True(t, mail.locked)
	assert.True(t, remover.domainsRemoved)
	assert.Equal(t, int64(2), remover.domainsRemovedUserId)
}

func TestCleaner_Clean_StatusLocked_MoreThan10Days_Remove(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.Lock(now.AddDate(0, 0, -11))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, remover.domainsRemoved)
	assert.Equal(t, int64(2), remover.domainsRemovedUserId)
	assert.Equal(t, int64(2), database.actionDeleted)
	assert.Equal(t, int64(2), database.userDeleted)
}

func TestCleaner_Clean_StatusLocked_LessThan10Days_NotRemove(t *testing.T) {
	now := time.Now()
	user := &model.User{Id: 2, Active: true}
	user.Lock(now.AddDate(0, 0, -9))
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.False(t, remover.domainsRemoved)
	assert.Equal(t, int64(0), remover.domainsRemovedUserId)
	assert.Equal(t, int64(0), database.actionDeleted)
	assert.Equal(t, int64(0), database.userDeleted)
}

func TestCleaner_Clean_Crypto_SkipForNow(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeCrypto
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.False(t, mail.locked)
	assert.False(t, mail.unsubscribed)
	assert.False(t, remover.domainsRemoved)
	assert.Equal(t, int64(0), remover.domainsRemovedUserId)
	assert.Equal(t, int64(0), database.actionDeleted)
	assert.Equal(t, int64(0), database.userDeleted)
}

func TestCleaner_Clean_PayPalUnsubscribe_Lock(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypePayPal
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, user.IsLocked())
	assert.False(t, mail.welcome)
	assert.False(t, mail.lockSoon)
	assert.True(t, mail.unsubscribed)
	assert.True(t, remover.domainsRemoved)
	assert.Equal(t, int64(2), remover.domainsRemovedUserId)
}

func TestCleaner_Clean_StripeInactive_Lock(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeStripe
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: false}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, user.IsLocked())
	assert.True(t, mail.unsubscribed)
	assert.True(t, remover.domainsRemoved)
	assert.Equal(t, int64(2), remover.domainsRemovedUserId)
}

func TestCleaner_Clean_Inactive_PaidPeriodNotEnded_KeepsDomain(t *testing.T) {
	now := time.Now()
	paidThrough := now.Add(24 * time.Hour)
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeStripe
	user := &model.User{Id: 2, Active: true, Status: model.StatusSubscribed,
		SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: false, paidThrough: paidThrough}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.False(t, remover.domainsRemoved)
	assert.False(t, user.IsLocked())
	assert.True(t, user.IsSubscribed())
	assert.False(t, mail.unsubscribed)
	assert.True(t, mail.planEnding)
	assert.Equal(t, paidThrough, mail.planEndingEndsAt)
	assert.True(t, user.IsPlanEndingEmailSent())
}

func TestCleaner_Clean_Inactive_PaidPeriodNotEnded_EmailSentOnce(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeStripe
	user := &model.User{Id: 2, Active: true, Status: model.StatusPlanEndingEmailSent,
		SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: false, paidThrough: now.Add(24 * time.Hour)}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.False(t, mail.planEnding)
	assert.False(t, remover.domainsRemoved)
	assert.True(t, user.IsSubscribed())
}

func TestCleaner_Clean_Inactive_PaidPeriodEnded_DeletesDomain(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeStripe
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: false, paidThrough: now.Add(-time.Second)}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.True(t, user.IsLocked())
	assert.True(t, mail.unsubscribed)
	assert.False(t, mail.planEnding)
	assert.True(t, remover.domainsRemoved)
	assert.Equal(t, int64(2), remover.domainsRemovedUserId)
}

func TestCleaner_Clean_StripeActive_Skip(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeStripe
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: true}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(2), state.userId)
	assert.False(t, user.IsLocked())
	assert.False(t, mail.unsubscribed)
	assert.False(t, remover.domainsRemoved)
}

func TestCleaner_Clean_Last_ResetToZero(t *testing.T) {
	now := time.Now()
	database := &DatabaseStub{user: nil}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	cleaner := newTestCleaner(database, state, mail, remover, &CheckerStub{})
	err := cleaner.Clean(now)
	assert.NoError(t, err)
	assert.Equal(t, int64(0), state.userId)
}

func TestCleaner_Clean_GrantEnding_WarnsAndKeepsTheDomains(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeGrant
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: false, paidThrough: now.AddDate(0, 0, 10)}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)

	assert.NoError(t, err)
	assert.True(t, mail.planEnding, "a device buyer is told before the included year runs out")
	assert.False(t, remover.domainsRemoved)
	assert.False(t, mail.unsubscribed)
}

func TestCleaner_Clean_GrantOver_TakesTheDomainsBack(t *testing.T) {
	now := time.Now()
	subscriptionId := "1"
	subscriptionType := model.SubscriptionTypeGrant
	user := &model.User{Id: 2, Active: true, SubscriptionId: &subscriptionId, SubscriptionType: &subscriptionType}
	database := &DatabaseStub{user: user}
	state := &StateStub{userId: 1}
	mail := &MailStub{}
	remover := &RemoverStub{}
	checker := &CheckerStub{active: false, paidThrough: now.AddDate(0, 0, -1)}

	cleaner := newTestCleaner(database, state, mail, remover, checker)
	err := cleaner.Clean(now)

	assert.NoError(t, err)
	assert.True(t, mail.unsubscribed)
	assert.True(t, remover.domainsRemoved)
	assert.Equal(t, int64(2), remover.domainsRemovedUserId)
}
