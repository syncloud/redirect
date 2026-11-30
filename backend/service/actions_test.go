package service

import (
	"github.com/stretchr/testify/assert"
	"github.com/syncloud/redirect/model"
	"testing"
	"time"
)

type ActionsDbStub struct {
	action *model.Action
}

func (db *ActionsDbStub) GetAction(_ int64, _ uint64) (*model.Action, error) {
	return db.action, nil
}
func (db *ActionsDbStub) GetActionByToken(_ string, _ uint64) (*model.Action, error) {
	return db.action, nil
}

func (db *ActionsDbStub) InsertAction(action *model.Action) error {
	db.action = action
	return nil
}

func (db *ActionsDbStub) UpdateAction(action *model.Action) error {
	if db.action != nil {
		db.action = action
	}
	return nil
}

func (db *ActionsDbStub) DeleteActions(_ int64) error {
	db.action = nil
	return nil
}

func (db *ActionsDbStub) DeleteAction(actionId uint64) error {
	db.action = nil
	return nil
}

type ClockStub struct {
	now time.Time
}

func (c *ClockStub) Now() time.Time {
	return c.now
}

func TestUpsert(t *testing.T) {

	db := &ActionsDbStub{nil}
	actions := NewActions(db, &ClockStub{now: time.Now()}, time.Hour, 24*time.Hour, 24*time.Hour)

	user := &model.User{Id: 1, Email: "test@example.com", PasswordHash: "pass", Active: true, UpdateToken: "token", Timestamp: time.Now()}
	action, err := actions.UpsertActivateAction(user.Id)

	assert.Nil(t, err)
	assert.NotNil(t, action)
	assert.NotNil(t, db.action)
}

func TestUpsert_New_CreatedNow(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{nil}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.UpsertPasswordAction(1)

	assert.NoError(t, err)
	assert.Equal(t, now, action.CreatedAt)
}

func TestUpsert_Existing_ResetsCreatedAt(t *testing.T) {
	now := time.Now()
	existing := &model.Action{
		Id:           1,
		ActionTypeId: ActionPassword,
		UserId:       1,
		Token:        "old",
		Timestamp:    now.Add(-10 * 24 * time.Hour),
		CreatedAt:    now.Add(-10 * 24 * time.Hour),
	}
	db := &ActionsDbStub{action: existing}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.UpsertPasswordAction(1)

	assert.NoError(t, err)
	assert.NotEqual(t, "old", action.Token)
	assert.Equal(t, now, action.CreatedAt)
	assert.Equal(t, now, db.action.CreatedAt)
}

func TestGetPasswordAction_Fresh(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{action: &model.Action{
		Id: 1, ActionTypeId: ActionPassword, UserId: 1, Token: "token", CreatedAt: now.Add(-30 * time.Minute),
	}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.GetPasswordAction("token")

	assert.NoError(t, err)
	assert.NotNil(t, action)
}

func TestGetPasswordAction_Expired(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{action: &model.Action{
		Id: 1, ActionTypeId: ActionPassword, UserId: 1, Token: "token", CreatedAt: now.Add(-2 * time.Hour),
	}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.GetPasswordAction("token")

	assert.Error(t, err)
	assert.Nil(t, action)
}

func TestGetActivateAction_Fresh(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{action: &model.Action{
		Id: 1, ActionTypeId: ActionActivate, UserId: 1, Token: "token", CreatedAt: now.Add(-23 * time.Hour),
	}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.GetActivateAction("token")

	assert.NoError(t, err)
	assert.NotNil(t, action)
}

func TestGetActivateAction_Expired(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{action: &model.Action{
		Id: 1, ActionTypeId: ActionActivate, UserId: 1, Token: "token", CreatedAt: now.Add(-25 * time.Hour),
	}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.GetActivateAction("token")

	assert.Error(t, err)
	assert.Nil(t, action)
}

func TestIsActivationExpired_Fresh(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{action: &model.Action{
		Id: 1, ActionTypeId: ActionActivate, UserId: 1, Token: "token", CreatedAt: now.Add(-time.Hour),
	}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	expired, err := actions.IsActivationExpired(1)

	assert.NoError(t, err)
	assert.False(t, expired)
}

func TestIsActivationExpired_Old(t *testing.T) {
	now := time.Now()
	db := &ActionsDbStub{action: &model.Action{
		Id: 1, ActionTypeId: ActionActivate, UserId: 1, Token: "token", CreatedAt: now.Add(-25 * time.Hour),
	}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	expired, err := actions.IsActivationExpired(1)

	assert.NoError(t, err)
	assert.True(t, expired)
}

func TestIsActivationExpired_NoAction(t *testing.T) {
	actions := NewActions(&ActionsDbStub{}, &ClockStub{now: time.Now()}, time.Hour, 24*time.Hour, 24*time.Hour)

	expired, err := actions.IsActivationExpired(1)

	assert.NoError(t, err)
	assert.True(t, expired)
}

func TestEmailAction_Upsert_StoresEmail(t *testing.T) {
	db := &ActionsDbStub{}
	actions := NewActions(db, &ClockStub{now: time.Now()}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.UpsertEmailAction(1, "new@example.com")

	assert.NoError(t, err)
	assert.Equal(t, uint64(ActionEmail), action.ActionTypeId)
	assert.Equal(t, "new@example.com", *db.action.Email)
}

func TestEmailAction_Get_Valid(t *testing.T) {
	now := time.Now()
	email := "new@example.com"
	db := &ActionsDbStub{action: &model.Action{Id: 1, Email: &email, CreatedAt: now.Add(-23 * time.Hour)}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.GetEmailAction("token")

	assert.NoError(t, err)
	assert.Equal(t, "new@example.com", *action.Email)
}

func TestEmailAction_Get_Expired(t *testing.T) {
	now := time.Now()
	email := "new@example.com"
	db := &ActionsDbStub{action: &model.Action{Id: 1, Email: &email, CreatedAt: now.Add(-25 * time.Hour)}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	_, err := actions.GetEmailAction("token")

	assert.ErrorContains(t, err, "expired")
}

func TestEmailAction_Get_Missing(t *testing.T) {
	actions := NewActions(&ActionsDbStub{}, &ClockStub{now: time.Now()}, time.Hour, 24*time.Hour, 24*time.Hour)

	_, err := actions.GetEmailAction("token")

	assert.ErrorContains(t, err, "invalid")
}

func TestEmailAction_Pending_ExpiredIsNone(t *testing.T) {
	now := time.Now()
	email := "new@example.com"
	db := &ActionsDbStub{action: &model.Action{Id: 1, Email: &email, CreatedAt: now.Add(-25 * time.Hour)}}
	actions := NewActions(db, &ClockStub{now: now}, time.Hour, 24*time.Hour, 24*time.Hour)

	action, err := actions.GetPendingEmailAction(1)

	assert.NoError(t, err)
	assert.Nil(t, action)
}

func TestEmailAction_Delete(t *testing.T) {
	email := "new@example.com"
	db := &ActionsDbStub{action: &model.Action{Id: 1, Email: &email}}
	actions := NewActions(db, &ClockStub{now: time.Now()}, time.Hour, 24*time.Hour, 24*time.Hour)

	err := actions.DeleteEmailAction(1)

	assert.NoError(t, err)
	assert.Nil(t, db.action)
}
