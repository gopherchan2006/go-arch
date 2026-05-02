package main

import "errors"

var (
	ErrAuthFailed    = errors.New("facade: authentication failed")
	ErrPaymentFailed = errors.New("facade: payment failed")
)

type authService struct{}

func (authService) authenticate(user, pass string) bool {
	return user != "" && pass == "secret"
}

type paymentService struct{}

func (paymentService) charge(amount int) error {
	if amount <= 0 {
		return ErrPaymentFailed
	}
	return nil
}

type notificationService struct {
	sent []string
}

func (n *notificationService) send(msg string) {
	n.sent = append(n.sent, msg)
}

type OrderFacade struct {
	auth    authService
	payment paymentService
	notify  *notificationService
}

func NewOrderFacade() *OrderFacade {
	return &OrderFacade{notify: &notificationService{}}
}

func (f *OrderFacade) PlaceOrder(user, pass string, amount int) error {
	if !f.auth.authenticate(user, pass) {
		return ErrAuthFailed
	}
	if err := f.payment.charge(amount); err != nil {
		return err
	}
	f.notify.send("order placed for " + user)
	return nil
}

func (f *OrderFacade) Notifications() []string {
	return f.notify.sent
}
