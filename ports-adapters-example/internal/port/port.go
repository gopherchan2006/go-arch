package port

import "portsadaptersexample/internal/domain"

type OrderRepository interface {
	Save(o domain.Order) error
	FindByID(id int) (domain.Order, error)
	All() []domain.Order
}

type OrderNotifier interface {
	Notify(o domain.Order)
}
