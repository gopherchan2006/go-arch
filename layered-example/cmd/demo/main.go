package main

import (
	"layeredexample/internal/handler"
	"layeredexample/internal/repository"
	"layeredexample/internal/service"
)

func main() {
	repo := repository.NewMemoryUserRepository()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	h.HandleRegister(1, "Alice")
	h.HandleRegister(2, "Bob")
	h.HandleRegister(3, "")
	h.HandleGet(1)
	h.HandleGet(99)
}
