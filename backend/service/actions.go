package service

import (
	"github.com/syncloud/redirect/model"
	"github.com/syncloud/redirect/utils"
	"time"
)

const (
	ActionActivate = 1
	ActionPassword = 2
	ActionEmail    = 3
)

type ActionsDb interface {
	GetAction(userId int64, actionTypeId uint64) (*model.Action, error)
	GetActionByToken(token string, actionTypeId uint64) (*model.Action, error)
	InsertAction(action *model.Action) error
	UpdateAction(action *model.Action) error
	DeleteActions(userId int64) error
	DeleteAction(actionId uint64) error
}

type ActionsClock interface {
	Now() time.Time
}

type Actions struct {
	db                 ActionsDb
	clock              ActionsClock
	passwordTokenTtl   time.Duration
	activationTokenTtl time.Duration
	emailTokenTtl      time.Duration
}

func NewActions(db ActionsDb, clock ActionsClock, passwordTokenTtl time.Duration, activationTokenTtl time.Duration, emailTokenTtl time.Duration) *Actions {
	return &Actions{db: db, clock: clock, passwordTokenTtl: passwordTokenTtl, activationTokenTtl: activationTokenTtl, emailTokenTtl: emailTokenTtl}
}

func (a *Actions) GetActivateAction(token string) (*model.Action, error) {
	action, err := a.db.GetActionByToken(token, ActionActivate)
	if err != nil {
		return nil, err
	}
	if action == nil {
		return nil, model.NewServiceError("invalid activation token")
	}
	if a.isActivationExpired(action) {
		return nil, model.NewServiceError("activation link has expired, please register again")
	}
	return action, err
}

func (a *Actions) IsActivationExpired(userId int64) (bool, error) {
	action, err := a.db.GetAction(userId, ActionActivate)
	if err != nil {
		return false, err
	}
	if action == nil {
		return true, nil
	}
	return a.isActivationExpired(action), nil
}

func (a *Actions) isActivationExpired(action *model.Action) bool {
	return a.clock.Now().Sub(action.CreatedAt) > a.activationTokenTtl
}

func (a *Actions) GetPasswordAction(token string) (*model.Action, error) {
	action, err := a.db.GetActionByToken(token, ActionPassword)
	if err != nil {
		return nil, err
	}
	if action == nil {
		return nil, model.NewServiceError("invalid password token")
	}
	if a.clock.Now().Sub(action.CreatedAt) > a.passwordTokenTtl {
		return nil, model.NewServiceError("password token has expired")
	}
	return action, err
}

func (a *Actions) GetEmailAction(token string) (*model.Action, error) {
	action, err := a.db.GetActionByToken(token, ActionEmail)
	if err != nil {
		return nil, err
	}
	if action == nil || action.Email == nil {
		return nil, model.NewServiceError("invalid email confirmation link")
	}
	if a.isEmailExpired(action) {
		return nil, model.NewServiceError("email confirmation link has expired, please request the change again")
	}
	return action, nil
}

func (a *Actions) GetPendingEmailAction(userId int64) (*model.Action, error) {
	action, err := a.db.GetAction(userId, ActionEmail)
	if err != nil {
		return nil, err
	}
	if action == nil || action.Email == nil || a.isEmailExpired(action) {
		return nil, nil
	}
	return action, nil
}

func (a *Actions) isEmailExpired(action *model.Action) bool {
	return a.clock.Now().Sub(action.CreatedAt) > a.emailTokenTtl
}

func (a *Actions) UpsertEmailAction(userId int64, email string) (*model.Action, error) {
	return a.upsertAction(userId, ActionEmail, &email)
}

func (a *Actions) DeleteEmailAction(userId int64) error {
	action, err := a.db.GetAction(userId, ActionEmail)
	if err != nil {
		return err
	}
	if action == nil {
		return nil
	}
	return a.db.DeleteAction(action.Id)
}

func (a *Actions) UpsertActivateAction(userId int64) (*model.Action, error) {
	return a.upsertAction(userId, ActionActivate, nil)
}

func (a *Actions) DeleteActions(userId int64) error {
	return a.db.DeleteActions(userId)
}

func (a *Actions) DeleteAction(actionId uint64) error {
	return a.db.DeleteAction(actionId)
}

func (a *Actions) UpsertPasswordAction(userId int64) (*model.Action, error) {
	return a.upsertAction(userId, ActionPassword, nil)
}

func (a *Actions) upsertAction(userId int64, actionTypeId uint64, email *string) (*model.Action, error) {
	token := utils.Uuid()
	now := a.clock.Now()
	action, err := a.db.GetAction(userId, actionTypeId)
	if err != nil {
		return nil, err
	}
	if action != nil {
		action.Token = token
		action.Timestamp = now
		action.CreatedAt = now
		action.Email = email
		err = a.db.UpdateAction(action)
		if err != nil {
			return nil, err
		}
	} else {
		action = &model.Action{
			ActionTypeId: actionTypeId, UserId: userId, Token: token, Timestamp: now, CreatedAt: now, Email: email,
		}
		err = a.db.InsertAction(action)
		if err != nil {
			return nil, err
		}
	}
	return action, nil
}
