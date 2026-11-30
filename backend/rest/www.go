package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"github.com/syncloud/redirect/event"
	"github.com/syncloud/redirect/grant"
	"github.com/syncloud/redirect/label"
	"github.com/syncloud/redirect/metrics"
	"github.com/syncloud/redirect/model"
	"github.com/syncloud/redirect/product"
	"github.com/syncloud/redirect/validation"
	"go.uber.org/zap"
	"golang.org/x/net/netutil"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type WwwDomains interface {
	DeleteDomain(userId int64, domainName string) error
	GetDomains(user *model.User) ([]*model.Domain, error)
	DeleteAllDomains(userId int64) error
}

type WwwNsChecker interface {
	Check(userId int64, domainName string) (*model.NameServerCheckResult, error)
}

type WwwUsers interface {
	GetUser(id int64) (*model.User, error)
	GetUserByEmail(userEmail string) (*model.User, error)
	CreateNewUser(request model.UserCreateRequest) (*model.User, error)
	Authenticate(email *string, password *string) (*model.User, error)
	UserSetPassword(request *model.UserPasswordSetRequest) error
	ChangePassword(user *model.User, request *model.UserPasswordChangeRequest) error
	RequestEmailChange(user *model.User, request *model.UserEmailChangeRequest) error
	GetEmail(user *model.User) (*model.UserEmailResponse, error)
	CancelEmailChange(user *model.User) error
	ConfirmEmailChange(request *model.UserEmailConfirmRequest) error
	Save(user *model.User) error
	Subscribe(user *model.User, subscriptionId string, subscriptionType int, plan string) error
	Unsubscribe(user *model.User) error
	Activate(token string) error
	Delete(userId int64) error
}

type WwwActions interface {
	UpsertPasswordAction(userId int64) (*model.Action, error)
}

type WwwMail interface {
	SendResetPassword(to string, token string) error
}

type WwwStripe interface {
	CreateCheckout(plan string) (string, error)
	GetCheckoutSubscription(sessionId string) (string, string, error)
	MaxEnabled() bool
	PlanInfo(subscriptionId string) (string, string, error)
	Switch(subscriptionId string) (string, error)
}

type WwwRelay interface {
	UsedBytes(userId int64) (int64, error)
	LimitBytes(userId int64) int64
	Enabled(userId int64) (bool, error)
}

type WwwMailRelay interface {
	UsedMessages(userId int64) (int64, error)
	LimitMessages(userId int64) int64
	Enabled(userId int64) (bool, error)
}

type WwwPayPal interface {
	Plans() model.PlanResponse
	PlanInfo(subscriptionId string) (string, string, error)
	SwitchToAnnual(subscriptionId string) (string, error)
}

const writeTimeout = 30 * time.Second

type Www struct {
	domains        WwwDomains
	nsChecker      WwwNsChecker
	users          WwwUsers
	actions        WwwActions
	mail           WwwMail
	stripe         WwwStripe
	relay          WwwRelay
	mailRelay      WwwMailRelay
	paypal         WwwPayPal
	orders         WwwOrders
	grants         WwwGrants
	metrics        *metrics.Metrics
	events         *event.Events
	languages      *label.Allowed
	domain         string
	store          *sessions.CookieStore
	count404       int64
	socket         string
	logger         *zap.Logger
	burstLimit     *RateLimiter
	sustainedLimit *RateLimiter
	orderBurst     *RateLimiter
	orderSustained *RateLimiter
}

func NewWww(
	domains WwwDomains,
	nsChecker WwwNsChecker,
	users WwwUsers,
	actions WwwActions,
	mail WwwMail,
	stripe WwwStripe,
	orders WwwOrders,
	grants WwwGrants,
	relay WwwRelay,
	mailRelay WwwMailRelay,
	paypal WwwPayPal,
	metrics *metrics.Metrics,
	domain string,
	authSecretSey []byte,
	socket string,
	rateLimitPerMinute int,
	rateLimitPerHour int,
	orderRateLimitPerMinute int,
	orderRateLimitPerHour int,
	logger *zap.Logger,
) *Www {
	return &Www{
		domains:        domains,
		nsChecker:      nsChecker,
		users:          users,
		actions:        actions,
		mail:           mail,
		stripe:         stripe,
		orders:         orders,
		grants:         grants,
		relay:          relay,
		mailRelay:      mailRelay,
		paypal:         paypal,
		metrics:        metrics,
		events:         event.NewEvents(event.Site()),
		languages:      label.NewAllowed(label.Languages()),
		domain:         domain,
		store:          sessions.NewCookieStore(authSecretSey),
		socket:         socket,
		logger:         logger,
		burstLimit:     NewRateLimiter(rateLimitPerMinute, time.Minute),
		sustainedLimit: NewRateLimiter(rateLimitPerHour, time.Hour),
		orderBurst:     NewRateLimiter(orderRateLimitPerMinute, time.Minute),
		orderSustained: NewRateLimiter(orderRateLimitPerHour, time.Hour),
	}
}

func (w *Www) limitedBy(burst, sustained *RateLimiter, next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return func(writer http.ResponseWriter, req *http.Request) {
		ip, err := w.requestIp(req)
		if err != nil {
			fail(writer, err)
			return
		}
		now := time.Now()
		if !burst.Allow(*ip, now) || !sustained.Allow(*ip, now) {
			w.logger.Info("rate limit exceeded", zap.String("path", req.URL.Path))
			fail(writer, model.NewServiceErrorWithCode("too many requests", http.StatusTooManyRequests))
			return
		}
		next(writer, req)
	}
}

func (w *Www) Limited(next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return w.limitedBy(w.burstLimit, w.sustainedLimit, next)
}

func (w *Www) LimitedOrders(next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return w.limitedBy(w.orderBurst, w.orderSustained, next)
}

func (w *Www) Start() error {

	r := mux.NewRouter()
	r.HandleFunc("/user/reset_password", w.Limited(Handle(w.WebUserPasswordReset))).Methods("POST")
	r.HandleFunc("/user/set_password", Handle(w.UserSetPassword)).Methods("POST")
	r.HandleFunc("/user/activate", Handle(w.WebUserActivate)).Methods("POST")
	r.HandleFunc("/user/create", w.Limited(Handle(w.UserCreateV2))).Methods("POST")
	r.HandleFunc("/user/login", w.Limited(Handle(w.UserLogin))).Methods("POST")

	r.HandleFunc("/logout", w.Secured(HandleUser(w.UserLogout))).Methods("POST")
	r.HandleFunc("/notification/enable", w.Secured(HandleUser(w.WebNotificationEnable))).Methods("POST")
	r.HandleFunc("/notification/disable", w.Secured(HandleUser(w.WebNotificationDisable))).Methods("POST")
	r.HandleFunc("/user", w.Secured(HandleUser(w.WebUserDelete))).Methods("DELETE")
	r.HandleFunc("/user/password", w.Limited(w.Secured(HandleUser(w.UserChangePassword)))).Methods("POST")
	r.HandleFunc("/user/email", w.Secured(HandleUser(w.UserEmail))).Methods("GET")
	r.HandleFunc("/user/email", w.Limited(w.Secured(HandleUser(w.UserChangeEmail)))).Methods("POST")
	r.HandleFunc("/user/email", w.Secured(HandleUser(w.UserCancelEmailChange))).Methods("DELETE")
	r.HandleFunc("/user/email/confirm", w.Limited(Handle(w.UserConfirmEmail))).Methods("POST")
	r.HandleFunc("/user", w.Secured(HandleUser(w.WebUser))).Methods("GET")
	r.HandleFunc("/domains", w.Secured(HandleUser(w.WebDomains))).Methods("GET")
	r.HandleFunc("/relay/usage", w.Secured(HandleUser(w.WebRelayUsage))).Methods("GET")
	r.HandleFunc("/mail/usage", w.Secured(HandleUser(w.WebMailRelayUsage))).Methods("GET")
	r.HandleFunc("/plan", w.Secured(HandleUser(w.Subscription))).Methods("GET")
	r.HandleFunc("/plan", w.Secured(HandleUser(w.Unsubscribe))).Methods("DELETE")
	r.HandleFunc("/plan/subscribe/paypal", w.Secured(HandleUser(w.SubscribePayPal))).Methods("POST")
	r.HandleFunc("/plan/subscribe/crypto", w.Secured(HandleUser(w.SubscribeCrypto))).Methods("POST")
	r.HandleFunc("/plan/subscribe/stripe/checkout", w.Secured(HandleUser(w.StripeCheckout))).Methods("POST")
	r.HandleFunc("/plan/subscribe/stripe", w.Secured(HandleUser(w.SubscribeStripe))).Methods("POST")
	r.HandleFunc("/plan/switch", w.Secured(HandleUser(w.PlanSwitch))).Methods("POST")
	r.HandleFunc("/plan/redeem", w.Limited(w.Secured(HandleUser(w.PlanRedeem)))).Methods("POST")
	r.HandleFunc("/event", w.SiteEvent).Methods("POST")
	r.HandleFunc("/device/catalog", Handle(w.DeviceCatalog)).Methods("GET")
	r.HandleFunc("/device/order", w.LimitedOrders(w.Optional(HandleUser(w.DeviceOrder)))).Methods("POST")
	r.HandleFunc("/device/order/complete", w.Optional(HandleUser(w.DeviceOrderComplete))).Methods("POST")
	r.HandleFunc("/device/orders", w.Secured(HandleUser(w.DeviceOrders))).Methods("GET")
	r.HandleFunc("/device/order", w.Secured(HandleUser(w.DeviceOrderDetail))).Methods("GET")
	r.HandleFunc("/device/orders/unfinished", w.Secured(HandleUser(w.DeviceOrdersUnfinished))).Methods("GET")
	r.HandleFunc("/device/order/retry", w.Secured(HandleUser(w.DeviceOrderRetry))).Methods("POST")
	r.HandleFunc("/device/orders/all", w.SecuredAdmin(HandleUser(w.DeviceOrdersAll))).Methods("GET")
	r.HandleFunc("/device/order/status", w.SecuredAdmin(HandleUser(w.DeviceOrderStatus))).Methods("POST")
	r.HandleFunc("/domain", w.Secured(HandleUser(w.DomainDelete))).Methods("DELETE")
	r.HandleFunc("/domain/check_nameservers", w.Secured(HandleUser(w.WebDomainCheckNameServers))).Methods("GET")
	r.NotFoundHandler = http.HandlerFunc(w.notFoundHandler)

	r.Use(headers)

	var listener net.Listener
	if strings.HasPrefix(w.socket, "tcp://") {
		address := strings.TrimPrefix(w.socket, "tcp://")
		tcpListener, err := net.Listen("tcp", address)
		if err != nil {
			return err
		}
		listener = tcpListener
	} else {
		if _, err := os.Stat(w.socket); err == nil {
			err := os.Remove(w.socket)
			if err != nil {
				return err
			}
		}
		unixListener, err := net.Listen("unix", w.socket)
		if err != nil {
			return err
		}
		if err := os.Chmod(w.socket, 0777); err != nil {
			return err
		}
		listener = unixListener
	}

	srv := &http.Server{
		Handler:      r,
		WriteTimeout: writeTimeout,
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	l := netutil.LimitListener(listener, 1000)
	w.logger.Info("Started backend", zap.String("socket", w.socket))
	return srv.Serve(l)
}

func (w *Www) getSession(r *http.Request) (*sessions.Session, error) {
	get, err := w.store.Get(r, "session")
	if err != nil {
		w.logger.Error("unable to get session", zap.Error(err))
	}
	return get, err
}

func (w *Www) setSessionUser(resp http.ResponseWriter, r *http.Request, userId int64) error {
	session, err := w.getSession(r)
	if err != nil {
		return err
	}
	session.Values["user_id"] = userId
	return session.Save(r, resp)
}

func (w *Www) clearSession(resp http.ResponseWriter, r *http.Request) error {
	r.Header.Del("Cookie")
	session, err := w.getSession(r)
	if err != nil {
		return err
	}
	delete(session.Values, "user_id")
	delete(session.Values, "email")
	return session.Save(r, resp)
}

func (w *Www) getSessionUserId(r *http.Request) (int64, error) {
	session, err := w.getSession(r)
	if err != nil {
		return 0, err
	}
	value, found := session.Values["user_id"]
	if !found {
		w.logger.Info("no session found")
		return 0, fmt.Errorf("no session found")
	}
	userId, ok := value.(int64)
	if !ok {
		w.logger.Info("session is not usable")
		return 0, fmt.Errorf("no session found")
	}
	return userId, nil
}

func (w *Www) getSessionUser(r *http.Request) (*model.User, error) {
	userId, err := w.getSessionUserId(r)
	if err != nil {
		return nil, err
	}
	user, err := w.users.GetUser(userId)
	if err != nil {
		w.logger.Error("unable to get a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (w *Www) Secured(handle func(_ http.ResponseWriter, r *http.Request, user model.User)) func(w http.ResponseWriter, r *http.Request) {
	return func(resp http.ResponseWriter, r *http.Request) {
		user, err := w.getSessionUser(r)
		if err != nil {
			fail(resp, model.NewServiceErrorWithCode("Unauthorized", 401))
			return
		}
		handle(resp, r, *user)
	}
}

func (w *Www) DeviceOrdersUnfinished(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("device_orders_unfinished")
	orders, err := w.orders.Unfinished(user.Id)
	if err != nil {
		w.logger.Error("unable to list unfinished orders", zap.Error(err))
		return nil, err
	}
	return w.orderViews(orders, false), nil
}

func (w *Www) DeviceOrderRetry(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("device_order_retry")
	request := model.DeviceOrderRetryRequest{}
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	order, err := w.orders.Retry(user.Id, request.Number, request.Provider)
	if err != nil {
		w.logger.Error("unable to retry the order", zap.Error(err))
		return nil, err
	}
	return model.DeviceOrderResponse{
		Number:            order.Id,
		Reference:         order.Reference,
		ProviderReference: order.ProviderReference,
		Url:               order.Url,
		Total:             order.Total,
	}, nil
}

func (w *Www) DeviceOrderDetail(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("device_order_detail")
	number, err := strconv.ParseInt(req.URL.Query().Get("number"), 10, 64)
	if err != nil {
		return nil, product.ErrNoOrder
	}
	order, events, err := w.orders.Detail(number, user.Id, user.Admin)
	if err != nil {
		w.logger.Error("unable to read the order", zap.Error(err))
		return nil, err
	}
	views := w.orderViews([]*product.Order{order}, user.Admin)
	history := []model.DeviceOrderEventView{}
	for _, event := range events {
		history = append(history, model.DeviceOrderEventView{
			Status:  event.Status,
			Comment: event.Comment,
			At:      event.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	return model.DeviceOrderDetailView{Order: views[0], History: history}, nil
}

func (w *Www) orderViews(orders []*product.Order, withAccount bool) []model.DeviceOrderView {
	views := []model.DeviceOrderView{}
	for _, order := range orders {
		device, option, err := w.orders.Describe(order.Device, order.Option)
		if err != nil {
			device, option = order.Device, order.Option
		}
		view := model.DeviceOrderView{
			Number:  order.Id,
			Device:  device,
			Option:  option,
			Total:   product.Money(order.Total),
			Status:  order.Status,
			Ordered: order.CreatedAt.Format("2006-01-02"),
		}
		if withAccount {
			view.Email = order.Email
			view.Name = order.Name
			view.Address = order.Address
			view.City = order.City
			view.Postcode = order.Postcode
			view.Country = order.Country
		}
		views = append(views, view)
	}
	return views
}

func (w *Www) Optional(handle func(_ http.ResponseWriter, r *http.Request, user model.User)) func(w http.ResponseWriter, r *http.Request) {
	return func(resp http.ResponseWriter, r *http.Request) {
		user, err := w.getSessionUser(r)
		if err != nil {
			handle(resp, r, model.User{})
			return
		}
		handle(resp, r, *user)
	}
}

func (w *Www) SecuredAdmin(handle func(_ http.ResponseWriter, r *http.Request, user model.User)) func(w http.ResponseWriter, r *http.Request) {
	return w.Secured(func(resp http.ResponseWriter, r *http.Request, user model.User) {
		if !user.Admin {
			w.logger.Error("admin only endpoint refused",
				zap.String("path", r.URL.Path), zap.Int64("user", user.Id))
			fail(resp, model.NewServiceErrorWithCode("Forbidden", 403))
			return
		}
		handle(resp, r, user)
	})
}

func (w *Www) DeviceOrders(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("device_orders")
	orders, err := w.orders.Mine(user.Id)
	if err != nil {
		w.logger.Error("unable to list orders", zap.Error(err))
		return nil, err
	}
	return w.orderViews(orders, false), nil
}

func (w *Www) DeviceOrdersAll(_ http.ResponseWriter, _ *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("device_orders_all")
	orders, err := w.orders.All()
	if err != nil {
		w.logger.Error("unable to list all orders", zap.Error(err))
		return nil, err
	}
	return w.orderViews(orders, true), nil
}

func (w *Www) DeviceOrderStatus(_ http.ResponseWriter, req *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("device_order_status")
	request := model.DeviceOrderStatusRequest{}
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	if err := w.orders.SetStatus(request.Number, request.Status, request.Comment); err != nil {
		w.logger.Error("unable to set the order status", zap.Error(err))
		return nil, err
	}
	return "OK", nil
}

func (w *Www) WebNotificationEnable(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("notification_enable")
	user.NotificationEnabled = true
	return "OK", w.users.Save(&user)
}

func (w *Www) WebNotificationDisable(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("notification_disable")
	user.NotificationEnabled = false
	return "OK", w.users.Save(&user)
}

func (w *Www) WebUserDelete(resp http.ResponseWriter, r *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("user_delete")
	err := w.domains.DeleteAllDomains(user.Id)
	if err != nil {
		w.logger.Error("unable to delete domains for a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.orders.Redact(user.Id)
	if err != nil {
		w.logger.Error("unable to redact orders for a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.Delete(user.Id)
	if err != nil {
		w.logger.Error("unable to delete a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	http.SetCookie(resp, &http.Cookie{Name: "session", Value: "", MaxAge: -1})
	err = w.clearSession(resp, r)
	if err != nil {
		w.logger.Error("unable to clear session after deleting a user", zap.Error(err))
	}

	return "OK", nil
}

func (w *Www) WebUser(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("user_get")
	return user, nil
}

func (w *Www) WebDomains(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("domains")
	domains, err := w.domains.GetDomains(&user)
	if err != nil {
		w.logger.Error("unable to get domains for a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	return domains, nil
}

func (w *Www) WebRelayUsage(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	used, err := w.relay.UsedBytes(user.Id)
	if err != nil {
		w.logger.Error("unable to get relay usage for a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	enabled, err := w.relay.Enabled(user.Id)
	if err != nil {
		return nil, errors.New("invalid request")
	}
	return &model.RelayUsageResponse{
		Enabled:    enabled,
		UsedBytes:  used,
		LimitBytes: w.relay.LimitBytes(user.Id),
	}, nil
}

func (w *Www) WebMailRelayUsage(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	used, err := w.mailRelay.UsedMessages(user.Id)
	if err != nil {
		w.logger.Error("unable to get mail relay usage for a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	enabled, err := w.mailRelay.Enabled(user.Id)
	if err != nil {
		return nil, errors.New("invalid request")
	}
	return &model.MailRelayUsageResponse{
		Enabled:       enabled,
		UsedMessages:  used,
		LimitMessages: w.mailRelay.LimitMessages(user.Id),
	}, nil
}

func (w *Www) WebDomainCheckNameServers(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("domain_check_nameservers")
	domainName := req.URL.Query().Get("domain")
	if domainName == "" {
		return nil, errors.New("invalid request")
	}
	result, err := w.nsChecker.Check(user.Id, domainName)
	if err != nil {
		w.logger.Error("unable to check nameservers", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	return result, nil
}

func (w *Www) Subscription(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("subscription")
	plans := w.paypal.Plans()
	plans.StripeMaxEnabled = w.stripe.MaxEnabled()
	if user.IsSubscribed() {
		period, tier, err := w.currentPlan(user)
		if err != nil {
			w.logger.Error("unable to get current billing plan", zap.Error(err))
		} else {
			plans.CurrentPeriod = period
			plans.CurrentTier = tier
		}
	}
	return plans, nil
}

func (w *Www) currentPlan(user model.User) (string, string, error) {
	if user.IsPayPal() {
		return w.paypal.PlanInfo(*user.SubscriptionId)
	}
	if user.IsStripe() {
		return w.stripe.PlanInfo(*user.SubscriptionId)
	}
	return "", "", nil
}

func (w *Www) PlanSwitch(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("plan_switch")
	if !user.IsSubscribed() {
		return nil, errors.New("no active subscription")
	}
	var url string
	var err error
	switch {
	case user.IsPayPal():
		url, err = w.paypal.SwitchToAnnual(*user.SubscriptionId)
	case user.IsStripe():
		url, err = w.stripe.Switch(*user.SubscriptionId)
	default:
		return nil, errors.New("this subscription cannot be switched, please contact support")
	}
	if err != nil {
		w.logger.Error("unable to switch subscription", zap.Error(err))
		var serviceErr *model.ServiceError
		if errors.As(err, &serviceErr) {
			return nil, serviceErr
		}
		return nil, errors.New("invalid request")
	}
	return model.SwitchResponse{Url: url}, nil
}

func (w *Www) Unsubscribe(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("unsubscribe")
	err := w.users.Unsubscribe(&user)
	if err != nil {
		w.logger.Error("unable to unsubscribe", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	return "OK", nil
}

func (w *Www) SubscribePayPal(_ http.ResponseWriter, req *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("subscribe_paypal")
	user, err := w.getSessionUser(req)
	if err != nil {
		return nil, err
	}
	request := model.SubscribeRequest{}
	err = json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	_, tier, err := w.paypal.PlanInfo(request.SubscriptionId)
	if err != nil {
		w.logger.Error("unable to confirm paypal subscription", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.Subscribe(user, request.SubscriptionId, model.SubscriptionTypePayPal, tier)
	if err != nil {
		w.logger.Error("unable to subscribe a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	return "OK", nil
}

func (w *Www) PlanRedeem(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("plan_redeem")
	request := model.PlanRedeemRequest{}
	err := json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	redemption, err := w.grants.Redeem(&user, request.Code, time.Now())
	if errors.Is(err, grant.ErrNoCode) || errors.Is(err, grant.ErrUsedUp) {
		return nil, &model.ServiceError{InternalError: err, StatusCode: http.StatusBadRequest}
	}
	if err != nil {
		return nil, err
	}
	return model.PlanRedeemResponse{Plan: redemption.Plan, EndsAt: redemption.EndsAt}, nil
}

func (w *Www) SubscribeCrypto(_ http.ResponseWriter, req *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("subscribe_crypto")
	return w.subscribe(req, model.SubscriptionTypeCrypto, model.PlanPro)
}

func (w *Www) StripeCheckout(_ http.ResponseWriter, req *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("subscribe_stripe_checkout")
	request := model.StripeCheckoutRequest{}
	err := json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	url, err := w.stripe.CreateCheckout(request.Plan)
	if err != nil {
		w.logger.Error("unable to create stripe checkout", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	return model.StripeCheckoutResponse{Url: url}, nil
}

func (w *Www) SubscribeStripe(_ http.ResponseWriter, req *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("subscribe_stripe")
	user, err := w.getSessionUser(req)
	if err != nil {
		return nil, err
	}
	request := model.SubscribeRequest{}
	err = json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	subscriptionId, plan, err := w.stripe.GetCheckoutSubscription(request.SubscriptionId)
	if err != nil {
		w.logger.Error("unable to confirm stripe checkout", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.Subscribe(user, subscriptionId, model.SubscriptionTypeStripe, plan)
	if err != nil {
		w.logger.Error("unable to subscribe a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	return "OK", nil
}

func (w *Www) subscribe(req *http.Request, subscriptionType int, plan string) (interface{}, error) {
	user, err := w.getSessionUser(req)
	if err != nil {
		return nil, err
	}
	request := model.SubscribeRequest{}
	err = json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	err = w.users.Subscribe(user, request.SubscriptionId, subscriptionType, plan)
	if err != nil {
		w.logger.Error("unable to subscribe a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	return "OK", nil
}

func (w *Www) WebUserPasswordReset(_ http.ResponseWriter, req *http.Request) (interface{}, error) {
	w.metrics.Request("user_reset_password")
	request := model.UserPasswordResetRequest{}
	err := json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse domain acquire request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	user, err := w.users.GetUserByEmail(request.Email)
	if err != nil {
		w.logger.Error("unable to get a user", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	if user != nil && user.Active {
		action, err := w.actions.UpsertPasswordAction(user.Id)
		if err != nil {
			w.logger.Error("unable to upsert action", zap.Error(err))
			return nil, errors.New("invalid request")
		}
		err = w.mail.SendResetPassword(user.Email, action.Token)
		if err != nil {
			w.logger.Error("unable to send mail", zap.Error(err))
			return nil, errors.New("invalid request")
		}
	}

	return "Reset password requested", nil
}

func (w *Www) requestIp(req *http.Request) (*string, error) {
	requestIp := req.Header.Get("X-FORWARDED-FOR")
	if requestIp != "" {
		return &requestIp, nil
	}

	requestAddr := req.RemoteAddr
	ip, _, err := net.SplitHostPort(requestAddr)
	if err != nil {
		w.logger.Error("cannot parse request addr", zap.Error(err))
		return nil, err
	}
	return &ip, nil
}

func (w *Www) WebUserActivate(_ http.ResponseWriter, req *http.Request) (interface{}, error) {
	w.metrics.Request("user_activate")
	request := model.UserActivateRequest{}
	err := json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse user activate request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.Activate(request.Token)
	if err != nil {
		w.logger.Error("unable to activate user", zap.Error(err))
		var serviceErr *model.ServiceError
		if errors.As(err, &serviceErr) {
			return nil, serviceErr
		}
		return nil, errors.New("invalid request")
	}
	return "User was activated", nil
}

func (w *Www) UserCreateV2(_ http.ResponseWriter, req *http.Request) (interface{}, error) {
	w.metrics.Request("user_create")
	request := model.UserCreateRequest{}
	err := json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		w.logger.Error("unable to parse user create request", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	return w.users.CreateNewUser(request)
}

func (w *Www) DomainDelete(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("domain_delete")
	domain := req.URL.Query().Get("domain")
	if domain == "" {
		return nil, errors.New("missing domain")
	}
	err := w.domains.DeleteDomain(user.Id, domain)
	return "Domain deleted", err
}

func (w *Www) UserSetPassword(_ http.ResponseWriter, req *http.Request) (interface{}, error) {
	w.metrics.Request("user_set_password")
	request := &model.UserPasswordSetRequest{}
	err := json.NewDecoder(req.Body).Decode(request)
	if err != nil {
		w.logger.Error("unable to parse user set password request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.UserSetPassword(request)
	return "Password was set successfully", err
}

func (w *Www) UserChangePassword(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("user_change_password")
	request := &model.UserPasswordChangeRequest{}
	err := json.NewDecoder(req.Body).Decode(request)
	if err != nil {
		w.logger.Error("unable to parse user change password request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.ChangePassword(&user, request)
	if err != nil {
		return nil, err
	}
	return "Password was changed", nil
}

func (w *Www) UserEmail(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("user_email")
	return w.users.GetEmail(&user)
}

func (w *Www) UserChangeEmail(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("user_change_email")
	request := &model.UserEmailChangeRequest{}
	err := json.NewDecoder(req.Body).Decode(request)
	if err != nil {
		w.logger.Error("unable to parse user change email request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.RequestEmailChange(&user, request)
	if err != nil {
		return nil, err
	}
	return "Confirmation link was sent to the new email", nil
}

func (w *Www) UserCancelEmailChange(_ http.ResponseWriter, _ *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("user_cancel_email_change")
	err := w.users.CancelEmailChange(&user)
	if err != nil {
		return nil, err
	}
	return "Email change was cancelled", nil
}

func (w *Www) UserConfirmEmail(_ http.ResponseWriter, req *http.Request) (interface{}, error) {
	w.metrics.Request("user_confirm_email")
	request := &model.UserEmailConfirmRequest{}
	err := json.NewDecoder(req.Body).Decode(request)
	if err != nil {
		w.logger.Error("unable to parse user confirm email request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	err = w.users.ConfirmEmailChange(request)
	if err != nil {
		w.logger.Error("unable to confirm email change", zap.Error(err))
		return nil, err
	}
	return "Email was changed", nil
}

func (w *Www) UserLogin(resp http.ResponseWriter, r *http.Request) (interface{}, error) {
	w.metrics.Request("user_login")
	request := &model.UserAuthenticateRequest{}
	err := json.NewDecoder(r.Body).Decode(request)
	if err != nil {
		w.logger.Error("unable to parse user login request", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	user, err := w.users.Authenticate(request.Email, request.Password)
	if err != nil {
		return nil, err
	}
	err = w.clearSession(resp, r)
	if err != nil {
		return nil, err
	}
	err = w.setSessionUser(resp, r, user.Id)
	return "User logged in", err
}

func (w *Www) UserLogout(resp http.ResponseWriter, r *http.Request, _ model.User) (interface{}, error) {
	w.metrics.Request("user_logout")
	http.SetCookie(resp, &http.Cookie{Name: "session", Value: "", MaxAge: -1})
	err := w.clearSession(resp, r)
	return "User logged out", err
}

func (w *Www) notFoundHandler(resp http.ResponseWriter, r *http.Request) {
	w.count404++
	if w.count404%100 == 0 {
		w.logger.Info("404", zap.Int64("counter", w.count404))
	}
	http.NotFound(resp, r)
}

func (w *Www) SiteEvent(resp http.ResponseWriter, req *http.Request) {
	request := model.SiteEventRequest{}
	if err := json.NewDecoder(io.LimitReader(req.Body, 1024)).Decode(&request); err != nil {
		http.Error(resp, "unreadable event", http.StatusBadRequest)
		return
	}
	if !w.events.Known(request.Event) {
		w.logger.Info("event rejected", zap.String("event", request.Event))
		http.Error(resp, "unknown event", http.StatusNotFound)
		return
	}
	source := "direct"
	if request.Gclid {
		source = "ad"
	}
	w.metrics.Event(request.Event, source, w.languages.Label(request.Language))
	resp.WriteHeader(http.StatusNoContent)
}

func (w *Www) DeviceCatalog(_ http.ResponseWriter, _ *http.Request) (interface{}, error) {
	w.metrics.Request("device_catalog")
	return model.DeviceCatalogResponse{
		Devices:        w.orders.Catalog(),
		Shipping:       w.orders.Shipping(),
		Currency:       product.Currency,
		PayPalClientId: w.paypal.Plans().ClientId,
		PayPalSdkUrl:   w.paypal.Plans().SdkUrl,
	}, nil
}

func (w *Www) DeviceOrder(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("device_order")
	request := model.DeviceOrderRequest{}
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}

	email := user.Email
	if user.Id == 0 {
		fieldValidator := validation.New()
		given := fieldValidator.Email(&request.Email)
		if fieldValidator.HasErrors() {
			return nil, &model.ParameterError{ParameterErrors: fieldValidator.ToParametersMessages()}
		}
		email = *given
	}

	order := &product.Order{
		UserId:   user.Id,
		Email:    email,
		Device:   request.Device,
		Option:   request.Option,
		Name:     request.Name,
		Address:  request.Address,
		City:     request.City,
		Postcode: request.Postcode,
		Country:  request.Country,
	}
	reference, err := w.orders.Start(order, request.Provider)
	if err != nil {
		w.metrics.DeviceOrder(request.Provider, "failed")
		w.logger.Error("unable to start the order", zap.Error(err))
		return nil, err
	}
	w.metrics.DeviceOrder(request.Provider, "started")
	return model.DeviceOrderResponse{
		Number:            order.Id,
		Reference:         reference,
		ProviderReference: order.ProviderReference,
		Url:               order.Url,
		Total:             order.Total,
	}, nil
}

func (w *Www) DeviceOrderComplete(_ http.ResponseWriter, req *http.Request, user model.User) (interface{}, error) {
	w.metrics.Request("device_order_complete")
	request := model.DeviceOrderCompleteRequest{}
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		w.logger.Error("unable to parse", zap.Error(err))
		return nil, errors.New("invalid request")
	}
	order, err := w.orders.Complete(user.Id, request.Reference)
	if err != nil {
		w.logger.Error("unable to complete the order", zap.Error(err))
		return nil, err
	}
	return model.DeviceOrderCompleteResponse{Number: order.Id, Email: order.Email}, nil
}

type WwwOrders interface {
	Redact(userId int64) error
	Catalog() []product.Device
	Shipping() int
	Start(order *product.Order, provider string) (string, error)
	Complete(userId int64, reference string) (*product.Order, error)
	Mine(userId int64) ([]*product.Order, error)
	All() ([]*product.Order, error)
	SetStatus(id int64, status string, comment string) error
	Detail(id int64, userId int64, admin bool) (*product.Order, []*product.OrderEvent, error)
	Unfinished(userId int64) ([]*product.Order, error)
	Retry(userId int64, id int64, provider string) (*product.Order, error)
	Describe(deviceCode, optionCode string) (string, string, error)
}
