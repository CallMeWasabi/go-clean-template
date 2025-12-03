package mongoutil

import (
	"context"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func SafeCloseCursor(c context.Context, cursor *mongo.Cursor) {
	if err := cursor.Close(c); err != nil {
		log.WithError(err).Error("failed to close cursor in db")
	}
}
