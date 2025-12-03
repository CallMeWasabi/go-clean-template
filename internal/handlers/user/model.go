package user

import (
	"time"

	"github.com/CallMeWasabi/go-clean-template/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type StoreRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}

func (s StoreRequest) ToDomain() domain.User {
	now := time.Now()
	return domain.User{
		ID:        bson.NewObjectID().Hex(),
		Username:  s.Username,
		Email:     s.Email,
		CreatedAt: now,
		UpdatedAt: now,
		IsDeleted: false,
		DeletedAt: nil,
	}
}
