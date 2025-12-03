package database

import (
	"context"

	"github.com/CallMeWasabi/go-clean-template/internal/config"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func NewMongoClient(ctx context.Context, cfg *config.Config) *mongo.Client {
	client, err := mongo.Connect(options.Client().ApplyURI(cfg.DBUri))
	if err != nil {
		log.WithError(err).Panic("unable to connect to database")
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.WithError(err).Panic("failed to test ping to database")
	}

	log.Info("connected to database")

	return client
}

func NewDB(client *mongo.Client, dbName string) *mongo.Database {
	return client.Database(dbName)
}

func CloseDB(client *mongo.Client) {
	if client == nil {
		return
	}

	if err := client.Disconnect(context.Background()); err != nil {
		log.WithError(err).Panic("failed while disconnecting from database")
	}
}
