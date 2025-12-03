package di

import (
	"github.com/CallMeWasabi/go-clean-template/internal/services/user"
	"github.com/google/wire"
)

var serviceSet = wire.NewSet(
	user.NewService,
)
