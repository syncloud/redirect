package service

import (
	"encoding/base64"
	"github.com/gorilla/securecookie"
	"github.com/stretchr/testify/assert"
	"github.com/syncloud/redirect/model"
	"testing"
	"time"
)

type UsersDbStub struct {
	user          *model.User
	action        *model.Action
	deletedUserId int64
	emailOwners   map[string]*model.User
}

func (db *UsersDbStub) GetUserByUpdateToken(updateToken string) (*model.User, error) {
	panic("implement me")
}

func (db *UsersDbStub) GetUserByEmail(email string) (*model.User, error) {
	if db.emailOwners != nil {
		return db.emailOwners[email], nil
	}
	return db.user, nil

}

func (db *UsersDbStub) GetUser(_ int64) (*model.User, error) {
	user := db.user
	if user != nil {
		//copy
		user = &model.User{
			Id:                  db.user.Id,
			Email:               db.user.Email,
			PasswordHash:        db.user.PasswordHash,
			Active:              db.user.Active,
			UpdateToken:         db.user.UpdateToken,
			NotificationEnabled: db.user.NotificationEnabled,
			Timestamp:           db.user.Timestamp,
		}
	}
	return user, nil
}

func (db *UsersDbStub) UpdateUser(user *model.User) error {
	db.user = user
	return nil
}

func (db *UsersDbStub) InsertUser(user *model.User) (int64, error) {
	db.user = user
	return user.Id, nil
}

func (db *UsersDbStub) DeleteUser(userId int64) error {
	db.deletedUserId = userId
	return nil
}

type UsersActionsStub struct {
	action            *model.Action
	activationExpired bool
	emailAction       *model.Action
	emailActionErr    error
}

func (a *UsersActionsStub) GetEmailAction(_ string) (*model.Action, error) {
	return a.emailAction, a.emailActionErr
}

func (a *UsersActionsStub) GetPendingEmailAction(_ int64) (*model.Action, error) {
	return a.emailAction, nil
}

func (a *UsersActionsStub) UpsertEmailAction(userId int64, email string) (*model.Action, error) {
	a.emailAction = &model.Action{Id: 2, ActionTypeId: ActionEmail, UserId: userId, Token: "email-token", Email: &email}
	return a.emailAction, nil
}

func (a *UsersActionsStub) DeleteEmailAction(_ int64) error {
	a.emailAction = nil
	return nil
}

func (a *UsersActionsStub) IsActivationExpired(_ int64) (bool, error) {
	return a.activationExpired, nil
}

func (a *UsersActionsStub) GetActivateAction(_ string) (*model.Action, error) {
	return a.action, nil
}
func (a *UsersActionsStub) UpsertActivateAction(userId int64) (*model.Action, error) {
	a.action = &model.Action{Id: 1, ActionTypeId: ActionActivate, UserId: userId, Token: "token", Timestamp: time.Now()}
	return a.action, nil
}
func (a *UsersActionsStub) DeleteActions(_ int64) error {
	a.action = nil
	return nil
}

func (a *UsersActionsStub) SendSetPassword(to string) error {
	panic("implement me")
}

func (a *UsersActionsStub) GetPasswordAction(token string) (*model.Action, error) {
	return a.action, nil
}

func (a *UsersActionsStub) DeleteAction(actionId uint64) error {
	if a.emailAction != nil && a.emailAction.Id == actionId {
		a.emailAction = nil
		return nil
	}
	a.action = nil
	return nil
}

func (a *UsersActionsStub) UpsertPasswordAction(userId int64) (*model.Action, error) {
	a.action = &model.Action{Id: 1, ActionTypeId: ActionPassword, UserId: userId, Token: "token", Timestamp: time.Now()}
	return a.action, nil
}

type UsersMailStub struct {
	sentEmail    *string
	sentToken    *string
	changedEmail *string
}

func (a *UsersMailStub) SendEmailChangeConfirm(to string, token string) error {
	a.sentEmail = &to
	a.sentToken = &token
	return nil
}

func (a *UsersMailStub) SendEmailChanged(to string, email string) error {
	a.sentEmail = &to
	a.changedEmail = &email
	return nil
}

func (a *UsersMailStub) SendPlanUnSubscribed(to string) error {
	//TODO implement me
	panic("implement me")
}

func (a *UsersMailStub) SendSetPassword(to string) error {
	return nil
}

func (a *UsersMailStub) SendActivate(to string, token string) error {
	a.sentEmail = &to
	a.sentToken = &token
	return nil
}

func (a *UsersMailStub) SendPlanSubscribed(to string) error {
	a.sentEmail = &to
	return nil
}

func (a *UsersMailStub) SendResetPassword(to string, token string) error {
	return nil
}

func (a *UsersMailStub) SendPasswordChanged(to string) error {
	a.sentEmail = &to
	return nil
}

type SubscriptionsStub struct {
}

func (s *SubscriptionsStub) Unsubscribe(subscriptionType int, id string) error {
	//TODO implement me
	panic("implement me")
}

func TestActivateSuccess(t *testing.T) {
	db := &UsersDbStub{}
	user := &model.User{Email: "test@example.com", PasswordHash: "password", Active: false, UpdateToken: "update token", Timestamp: time.Now()}
	actions := &UsersActionsStub{}
	action, _ := actions.UpsertActivateAction(user.Id)
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	_ = users.Save(user)

	err := users.Activate(action.Token)
	assert.Nil(t, err)
	assert.True(t, db.user.Active)
}

func TestActivateAlreadyActive(t *testing.T) {
	db := &UsersDbStub{}
	user := &model.User{Email: "test@example.com", PasswordHash: "password", Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	actions := &UsersActionsStub{}
	action, _ := actions.UpsertActivateAction(user.Id)
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	_ = users.Save(user)

	err := users.Activate(action.Token)
	assert.NotNil(t, err)
}

func TestActivateWrongToken(t *testing.T) {
	db := &UsersDbStub{}
	base64.StdEncoding.EncodeToString(securecookie.GenerateRandomKey(32))
	user := &model.User{Email: "test@example.com", PasswordHash: "password", Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	actions := &UsersActionsStub{}
	action, _ := actions.UpsertActivateAction(user.Id)
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	_ = users.Save(user)

	err := users.Activate(action.Token)
	assert.NotNil(t, err)
}

func TestActivateMissingUser(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	action, _ := actions.UpsertActivateAction(1)
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}

	err := users.Activate(action.Token)
	assert.NotNil(t, err)
}

func TestUserCreate(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, true, actions, mail, &SubscriptionsStub{}}

	email := "test@example.com"
	password := "password"
	user, err := users.CreateNewUser(model.UserCreateRequest{Email: &email, Password: &password})
	assert.Nil(t, err)
	assert.Equal(t, email, user.Email)
	assert.NotEqual(t, password, user.PasswordHash)
	assert.Equal(t, email, user.Email)
	assert.False(t, user.Active)
	assert.NotNil(t, actions.action)
	assert.Equal(t, uint64(ActionActivate), actions.action.ActionTypeId)
	assert.Nil(t, mail.sentEmail)
	assert.Nil(t, mail.sentToken)
}

func TestUserCreateQueuesActivationWhenMailIsDown(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, true, actions, mail, &SubscriptionsStub{}}

	email := "test@example.com"
	password := "password"
	user, err := users.CreateNewUser(model.UserCreateRequest{Email: &email, Password: &password})

	assert.Nil(t, err)
	assert.NotNil(t, user)
	assert.NotNil(t, actions.action)
}

func TestUserCreateSuccessNoActivation(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}

	email := "test@example.com"
	password := "password"
	user, err := users.CreateNewUser(model.UserCreateRequest{Email: &email, Password: &password})
	assert.Nil(t, err)
	assert.Equal(t, email, user.Email)
	assert.NotEqual(t, password, user.PasswordHash)
	assert.Equal(t, email, user.Email)

}

func TestUserCreateExistingEmail(t *testing.T) {
	db := &UsersDbStub{}
	user := &model.User{Email: "test@example.com", PasswordHash: "password", Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	_ = users.Save(user)
	password := "password"
	user, err := users.CreateNewUser(model.UserCreateRequest{Email: &user.Email, Password: &password})
	assert.NotNil(t, err)
}

func TestUserCreate_ExistingInactive_ActivationPending_Rejected(t *testing.T) {
	db := &UsersDbStub{user: &model.User{Id: 5, Email: "test@example.com", Active: false}}
	actions := &UsersActionsStub{activationExpired: false}
	users := &Users{db, true, actions, &UsersMailStub{}, &SubscriptionsStub{}}

	email := "test@example.com"
	password := "password"
	_, err := users.CreateNewUser(model.UserCreateRequest{Email: &email, Password: &password})

	assert.Error(t, err)
	assert.Equal(t, int64(0), db.deletedUserId)
}

func TestUserCreate_ExistingInactive_ActivationExpired_StartsOver(t *testing.T) {
	db := &UsersDbStub{user: &model.User{Id: 5, Email: "test@example.com", PasswordHash: Hash("old"), Active: false}}
	actions := &UsersActionsStub{activationExpired: true}
	users := &Users{db, true, actions, &UsersMailStub{}, &SubscriptionsStub{}}

	email := "test@example.com"
	password := "password"
	user, err := users.CreateNewUser(model.UserCreateRequest{Email: &email, Password: &password})

	assert.NoError(t, err)
	assert.Equal(t, int64(5), db.deletedUserId)
	assert.Equal(t, Hash(password), user.PasswordHash)
	assert.False(t, user.Active)
	assert.NotNil(t, actions.action)
	assert.Equal(t, uint64(ActionActivate), actions.action.ActionTypeId)
}

func TestUserCreate_ExistingActive_ActivationExpired_Rejected(t *testing.T) {
	db := &UsersDbStub{user: &model.User{Id: 5, Email: "test@example.com", Active: true}}
	actions := &UsersActionsStub{activationExpired: true}
	users := &Users{db, true, actions, &UsersMailStub{}, &SubscriptionsStub{}}

	email := "test@example.com"
	password := "password"
	_, err := users.CreateNewUser(model.UserCreateRequest{Email: &email, Password: &password})

	assert.Error(t, err)
	assert.Equal(t, int64(0), db.deletedUserId)
}

func TestUserMissingEmail(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}

	password := "password"
	_, err := users.CreateNewUser(model.UserCreateRequest{Email: nil, Password: &password})
	assert.NotNil(t, err)
	paramError := err.(*model.ParameterError)
	assert.NotNil(t, (*paramError.ParameterErrors)[0].Messages)

}

func TestUsers_PlanSubscribe_Good(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	user := &model.User{Email: "test@example.com", PasswordHash: "password", Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	_ = users.Save(user)
	err := users.Subscribe(user, "123", model.SubscriptionTypePayPal, model.PlanPro)
	assert.Nil(t, err)
	assert.Equal(t, "123", *user.SubscriptionId)
	assert.Equal(t, user.Email, *mail.sentEmail)
}

func TestUsers_PlanSubscribe_AlreadySubscribed(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	subscriptionId := "123"
	user := &model.User{Email: "test@example.com", PasswordHash: "password", Active: true, UpdateToken: "update token", SubscriptionId: &subscriptionId, Timestamp: time.Now()}
	_ = users.Save(user)
	err := users.Subscribe(user, "123", model.SubscriptionTypePayPal, model.PlanPro)
	assert.NotNil(t, err)
	assert.Equal(t, "123", *user.SubscriptionId)
	assert.Nil(t, mail.sentEmail)
}

func TestUserAuthenticateSuccess(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	email := "test@example.com"
	password := "password"
	user := &model.User{Email: email, PasswordHash: Hash(password), Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	_ = users.Save(user)
	authenticatedUser, err := users.Authenticate(&email, &password)

	assert.Nil(t, err)
	assert.NotNil(t, authenticatedUser)
}

func TestUserAuthenticateWrongPassword(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	email := "test@example.com"
	user := &model.User{Email: email, PasswordHash: Hash("otherpassword"), Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	_ = users.Save(user)
	password := "password"
	_, err := users.Authenticate(&email, &password)

	assert.NotNil(t, err)
}

func TestUserAuthenticateNotExisting(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	email := "test@example.com"
	password := "password"
	_, err := users.Authenticate(&email, &password)

	assert.NotNil(t, err)

}

func TestUserAuthenticateNonActive(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	email := "test@example.com"
	user := &model.User{Email: email, PasswordHash: Hash("otherpassword"), Active: false, UpdateToken: "update token", Timestamp: time.Now()}
	_ = users.Save(user)
	password := "password"
	_, err := users.Authenticate(&email, &password)

	assert.NotNil(t, err)
}

func TestUserAuthenticateMissingPassword(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	email := "test@example.com"
	user := &model.User{Email: email, PasswordHash: Hash("otherpassword"), Active: false, UpdateToken: "update token", Timestamp: time.Now()}
	_ = users.Save(user)
	_, err := users.Authenticate(&email, nil)

	assert.NotNil(t, err)
}

func TestPasswordReset(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	email := "test@example.com"
	password1 := "password1"
	user := &model.User{Email: email, PasswordHash: Hash(password1), Active: true, UpdateToken: "update token", Timestamp: time.Now()}
	_ = users.Save(user)
	_, err := users.Authenticate(&email, &password1)
	assert.Nil(t, err)
	token, err := users.RequestPasswordReset(email)
	assert.Nil(t, err)
	password2 := "password2"
	request := &model.UserPasswordSetRequest{Token: token, Password: &password2}
	err = users.UserSetPassword(request)
	assert.Nil(t, err)
	_, err = users.Authenticate(&email, &password2)
	assert.Nil(t, err)
}

func TestChangePassword_Success(t *testing.T) {
	db := &UsersDbStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, &UsersActionsStub{}, mail, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "test@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "password1"
	password := "password2"

	err := users.ChangePassword(user, &model.UserPasswordChangeRequest{CurrentPassword: &current, Password: &password})

	assert.NoError(t, err)
	assert.Equal(t, Hash(password), db.user.PasswordHash)
	assert.Equal(t, "test@example.com", *mail.sentEmail)
}

func TestChangePassword_WrongCurrent(t *testing.T) {
	db := &UsersDbStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, &UsersActionsStub{}, mail, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "test@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "wrong"
	password := "password2"

	err := users.ChangePassword(user, &model.UserPasswordChangeRequest{CurrentPassword: &current, Password: &password})

	paramError, ok := err.(*model.ParameterError)
	assert.True(t, ok)
	assert.Equal(t, "current_password", (*paramError.ParameterErrors)[0].Parameter)
	assert.Nil(t, db.user)
	assert.Nil(t, mail.sentEmail)
}

func TestChangePassword_MissingCurrent(t *testing.T) {
	db := &UsersDbStub{}
	users := &Users{db, false, &UsersActionsStub{}, &UsersMailStub{}, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "test@example.com", PasswordHash: Hash("password1"), Active: true}
	password := "password2"

	err := users.ChangePassword(user, &model.UserPasswordChangeRequest{Password: &password})

	assert.Error(t, err)
	assert.Nil(t, db.user)
}

func TestChangePassword_NewTooShort(t *testing.T) {
	db := &UsersDbStub{}
	users := &Users{db, false, &UsersActionsStub{}, &UsersMailStub{}, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "test@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "password1"
	password := "short"

	err := users.ChangePassword(user, &model.UserPasswordChangeRequest{CurrentPassword: &current, Password: &password})

	paramError, ok := err.(*model.ParameterError)
	assert.True(t, ok)
	assert.Equal(t, "password", (*paramError.ParameterErrors)[0].Parameter)
	assert.Nil(t, db.user)
}

func TestRequestEmailChange_Success(t *testing.T) {
	db := &UsersDbStub{emailOwners: map[string]*model.User{}}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "old@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "password1"
	email := "New@Example.com"

	err := users.RequestEmailChange(user, &model.UserEmailChangeRequest{CurrentPassword: &current, Email: &email})

	assert.NoError(t, err)
	assert.Equal(t, "new@example.com", *actions.emailAction.Email)
	assert.Equal(t, "new@example.com", *mail.sentEmail)
	assert.Equal(t, "email-token", *mail.sentToken)
	assert.Equal(t, "old@example.com", user.Email)
	assert.Nil(t, db.user)
}

func TestRequestEmailChange_WrongPassword(t *testing.T) {
	db := &UsersDbStub{emailOwners: map[string]*model.User{}}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "old@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "wrong"
	email := "new@example.com"

	err := users.RequestEmailChange(user, &model.UserEmailChangeRequest{CurrentPassword: &current, Email: &email})

	paramError, ok := err.(*model.ParameterError)
	assert.True(t, ok)
	assert.Equal(t, "current_password", (*paramError.ParameterErrors)[0].Parameter)
	assert.Nil(t, actions.emailAction)
	assert.Nil(t, mail.sentEmail)
}

func TestRequestEmailChange_SameEmail(t *testing.T) {
	db := &UsersDbStub{emailOwners: map[string]*model.User{}}
	actions := &UsersActionsStub{}
	users := &Users{db, false, actions, &UsersMailStub{}, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "old@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "password1"
	email := "Old@example.com"

	err := users.RequestEmailChange(user, &model.UserEmailChangeRequest{CurrentPassword: &current, Email: &email})

	paramError, ok := err.(*model.ParameterError)
	assert.True(t, ok)
	assert.Equal(t, "email", (*paramError.ParameterErrors)[0].Parameter)
	assert.Nil(t, actions.emailAction)
}

func TestRequestEmailChange_Taken(t *testing.T) {
	other := &model.User{Id: 2, Email: "taken@example.com"}
	db := &UsersDbStub{emailOwners: map[string]*model.User{"taken@example.com": other}}
	actions := &UsersActionsStub{}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "old@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "password1"
	email := "taken@example.com"

	err := users.RequestEmailChange(user, &model.UserEmailChangeRequest{CurrentPassword: &current, Email: &email})

	paramError, ok := err.(*model.ParameterError)
	assert.True(t, ok)
	assert.Equal(t, "email", (*paramError.ParameterErrors)[0].Parameter)
	assert.Nil(t, actions.emailAction)
	assert.Nil(t, mail.sentEmail)
}

func TestRequestEmailChange_InvalidEmail(t *testing.T) {
	db := &UsersDbStub{emailOwners: map[string]*model.User{}}
	actions := &UsersActionsStub{}
	users := &Users{db, false, actions, &UsersMailStub{}, &SubscriptionsStub{}}
	user := &model.User{Id: 1, Email: "old@example.com", PasswordHash: Hash("password1"), Active: true}
	current := "password1"
	email := "not-an-email"

	err := users.RequestEmailChange(user, &model.UserEmailChangeRequest{CurrentPassword: &current, Email: &email})

	paramError, ok := err.(*model.ParameterError)
	assert.True(t, ok)
	assert.Equal(t, "email", (*paramError.ParameterErrors)[0].Parameter)
	assert.Nil(t, actions.emailAction)
}

func TestGetEmail_Pending(t *testing.T) {
	pending := "new@example.com"
	actions := &UsersActionsStub{emailAction: &model.Action{Id: 2, Email: &pending}}
	users := &Users{&UsersDbStub{}, false, actions, &UsersMailStub{}, &SubscriptionsStub{}}

	response, err := users.GetEmail(&model.User{Id: 1, Email: "old@example.com"})

	assert.NoError(t, err)
	assert.Equal(t, "old@example.com", response.Email)
	assert.Equal(t, "new@example.com", *response.PendingEmail)
}

func TestGetEmail_NoPending(t *testing.T) {
	users := &Users{&UsersDbStub{}, false, &UsersActionsStub{}, &UsersMailStub{}, &SubscriptionsStub{}}

	response, err := users.GetEmail(&model.User{Id: 1, Email: "old@example.com"})

	assert.NoError(t, err)
	assert.Nil(t, response.PendingEmail)
}

func TestConfirmEmailChange_Success(t *testing.T) {
	user := &model.User{Id: 1, Email: "old@example.com", Active: true}
	pending := "new@example.com"
	db := &UsersDbStub{user: user, emailOwners: map[string]*model.User{"old@example.com": user}}
	actions := &UsersActionsStub{emailAction: &model.Action{Id: 2, UserId: 1, Email: &pending}}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	token := "email-token"

	err := users.ConfirmEmailChange(&model.UserEmailConfirmRequest{Token: &token})

	assert.NoError(t, err)
	assert.Equal(t, "new@example.com", db.user.Email)
	assert.Nil(t, actions.emailAction)
	assert.Equal(t, "old@example.com", *mail.sentEmail)
	assert.Equal(t, "new@example.com", *mail.changedEmail)
}

func TestConfirmEmailChange_TakenMeanwhile(t *testing.T) {
	user := &model.User{Id: 1, Email: "old@example.com", Active: true}
	pending := "new@example.com"
	db := &UsersDbStub{user: user, emailOwners: map[string]*model.User{"new@example.com": {Id: 2}}}
	actions := &UsersActionsStub{emailAction: &model.Action{Id: 2, UserId: 1, Email: &pending}}
	mail := &UsersMailStub{}
	users := &Users{db, false, actions, mail, &SubscriptionsStub{}}
	token := "email-token"

	err := users.ConfirmEmailChange(&model.UserEmailConfirmRequest{Token: &token})

	assert.Error(t, err)
	assert.Equal(t, "old@example.com", db.user.Email)
	assert.Nil(t, mail.sentEmail)
}

func TestConfirmEmailChange_InvalidToken(t *testing.T) {
	db := &UsersDbStub{}
	actions := &UsersActionsStub{emailActionErr: model.NewServiceError("invalid email confirmation link")}
	users := &Users{db, false, actions, &UsersMailStub{}, &SubscriptionsStub{}}
	token := "bad"

	err := users.ConfirmEmailChange(&model.UserEmailConfirmRequest{Token: &token})

	assert.Error(t, err)
	assert.Nil(t, db.user)
}

func TestCancelEmailChange(t *testing.T) {
	pending := "new@example.com"
	actions := &UsersActionsStub{emailAction: &model.Action{Id: 2, Email: &pending}}
	users := &Users{&UsersDbStub{}, false, actions, &UsersMailStub{}, &SubscriptionsStub{}}

	err := users.CancelEmailChange(&model.User{Id: 1})

	assert.NoError(t, err)
	assert.Nil(t, actions.emailAction)
}

func TestHashNotEmpty(t *testing.T) {
	hash := Hash("non empty string")
	assert.NotEmpty(t, hash)
}

func TestEqualInput(t *testing.T) {
	h1 := Hash("some string")
	h2 := Hash("some string")
	assert.Equal(t, h1, h2)
}

func testNotEqualInput(t *testing.T) {
	h1 := Hash("some string")
	h2 := Hash("some other string")
	assert.NotEqual(t, h1, h2)
}
