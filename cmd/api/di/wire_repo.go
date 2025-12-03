package di

import (
	"github.com/CallMeWasabi/go-clean-template/internal/repositories/user"
	"github.com/google/wire"
)

var repositorySet = wire.NewSet(
	user.NewRepository,
)
