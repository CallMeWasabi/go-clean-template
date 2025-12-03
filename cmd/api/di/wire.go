//go:build wireinject
// +build wireinject

package di

import (
	"github.com/CallMeWasabi/go-clean-template/cmd/api/di/server"
	"github.com/CallMeWasabi/go-clean-template/internal/config"
	"github.com/CallMeWasabi/go-clean-template/internal/handlers"
	"github.com/CallMeWasabi/go-clean-template/internal/handlers/user"
	"github.com/CallMeWasabi/go-clean-template/internal/infrastructure/context"
	"github.com/CallMeWasabi/go-clean-template/internal/infrastructure/database"
	"github.com/google/wire"
)

var baseConfigSet = wire.NewSet(
	config.NewConfig,
	wire.FieldsOf(new(*config.Config), "DBName"),
	wire.FieldsOf(new(*config.Config), "Timeout"),
)

var mongoClientSet = wire.NewSet(
	database.NewMongoClient,
	context.NewContext,
)

var handlerSet = wire.NewSet(
	user.NewHandler,
	handlers.NewHandlers,
)

func InitializeAPI() *server.GinServer {
	wire.Build(
		baseConfigSet,
		mongoClientSet,
		repositorySet,
		serviceSet,
		handlerSet,
		database.NewDB,
		server.NewGinServer,
	)

	return &server.GinServer{}
}
