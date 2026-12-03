package event

const (
	HomeSignedOut  = "home.signedout"
	HomeRegister   = "home.register"
	RegisterView   = "register.view"
	RegisterSubmit = "register.submit"
	RegisterFailed = "register.failed"
	RegisterSent   = "register.sent"
	LoginView      = "login.view"
	ActivateOpened = "activate.opened"
	ActivateFailed = "activate.failed"
)

func Account() []string {
	return []string{
		HomeSignedOut,
		HomeRegister,
		RegisterView,
		RegisterSubmit,
		RegisterFailed,
		RegisterSent,
		LoginView,
		ActivateOpened,
		ActivateFailed,
	}
}
