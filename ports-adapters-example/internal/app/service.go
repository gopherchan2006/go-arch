package app

import (
	"portsadaptersexample/internal/domain"
	"portsadaptersexample/internal/port"
)

type OrderService struct {
	repo     port.OrderRepository
	notifier port.OrderNotifier
}

func NewOrderService(r port.OrderRepository, n port.OrderNotifier) *OrderService {
	return &OrderService{repo: r, notifier: n}
}

func (s *OrderService) Place(o domain.Order) error {
	if err := s.repo.Save(o); err != nil {
		return err
	}
	s.notifier.Notify(o)
	return nil
}

func (s *OrderService) Get(id int) (domain.Order, error) {
	return s.repo.FindByID(id)
}

func (s *OrderService) List() []domain.Order {
	return s.repo.All()
}
