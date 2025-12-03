package repoerr

import (
	"errors"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RepositoryError error

func IsNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	return errors.Is(err, mongo.ErrNoDocuments)
}
