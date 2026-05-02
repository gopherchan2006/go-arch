package adapter

import (
	"errors"

	"portsadaptersexample/internal/domain"
)

var ErrNotFound = errors.New("adapter: order not found")

type MemoryOrderRepo struct {
	store map[int]domain.Order
}

func NewMemoryOrderRepo() *MemoryOrderRepo {
	return &MemoryOrderRepo{store: make(map[int]domain.Order)}
}

func (r *MemoryOrderRepo) Save(o domain.Order) error {
	r.store[o.ID] = o
	return nil
}

func (r *MemoryOrderRepo) FindByID(id int) (domain.Order, error) {
	o, ok := r.store[id]
	if !ok {
		return domain.Order{}, ErrNotFound
	}
	return o, nil
}

func (r *MemoryOrderRepo) All() []domain.Order {
	orders := make([]domain.Order, 0, len(r.store))
	for _, o := range r.store {
		orders = append(orders, o)
	}
	return orders
}

type LogNotifier struct {
	Logs []string
}

func (n *LogNotifier) Notify(o domain.Order) {
	n.Logs = append(n.Logs, o.Item)
}
