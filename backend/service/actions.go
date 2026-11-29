package service

import (
	"github.com/syncloud/redirect/model"
	"github.com/syncloud/redirect/utils"
	"time"
)

const (
	ActionActivate = 1
	ActionPassword = 2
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
}

func NewActions(db ActionsDb, clock ActionsClock, passwordTokenTtl time.Duration, activationTokenTtl time.Duration) *Actions {
	return &Actions{db: db, clock: clock, passwordTokenTtl: passwordTokenTtl, activationTokenTtl: activationTokenTtl}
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

func (a *Actions) UpsertActivateAction(userId int64) (*model.Action, error) {
	return a.upsertAction(userId, ActionActivate)
}

func (a *Actions) DeleteActions(userId int64) error {
	return a.db.DeleteActions(userId)
}

func (a *Actions) DeleteAction(actionId uint64) error {
	return a.db.DeleteAction(actionId)
}

func (a *Actions) UpsertPasswordAction(userId int64) (*model.Action, error) {
	return a.upsertAction(userId, ActionPassword)
}

func (a *Actions) upsertAction(userId int64, actionTypeId uint64) (*model.Action, error) {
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
		err = a.db.UpdateAction(action)
		if err != nil {
			return nil, err
		}
	} else {
		action = &model.Action{
			ActionTypeId: actionTypeId, UserId: userId, Token: token, Timestamp: now, CreatedAt: now,
		}
		err = a.db.InsertAction(action)
		if err != nil {
			return nil, err
		}
	}
	return action, nil
}
