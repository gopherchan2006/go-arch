package handler

import (
	"fmt"

	"layeredexample/internal/service"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) HandleRegister(id int, name string) {
	u, err := h.svc.Register(id, name)
	if err != nil {
		fmt.Printf("register error: %v\n", err)
		return
	}
	fmt.Printf("registered: id=%d name=%s\n", u.ID, u.Name)
}

func (h *UserHandler) HandleGet(id int) {
	u, err := h.svc.GetByID(id)
	if err != nil {
		fmt.Printf("get error: %v\n", err)
		return
	}
	fmt.Printf("found: id=%d name=%s\n", u.ID, u.Name)
}
