package handlers

import (
	"github.com/CallMeWasabi/go-clean-template/internal/handlers/user"
)

type Handlers struct {
	User user.Handler
}

func NewHandlers(
	userHandler user.Handler,
) *Handlers {
	return &Handlers{
		User: userHandler,
	}
}
