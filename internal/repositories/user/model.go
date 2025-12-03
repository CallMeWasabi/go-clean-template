package user

import (
	"time"

	"github.com/CallMeWasabi/go-clean-template/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Model struct {
	ID        bson.ObjectID `bson:"_id"`
	Username  string        `bson:"username"`
	Email     string        `bson:"email"`
	CreatedAt time.Time     `bson:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt"`
	IsDeleted bool          `bson:"isDeleted"`
	DeletedAt *time.Time    `bson:"deletedAt"`
}

func ToModel(d domain.User) (Model, error) {
	oid, err := bson.ObjectIDFromHex(d.ID)
	if err != nil {
		return Model{}, err
	}

	return Model{
		ID:        oid,
		Username:  d.Username,
		Email:     d.Email,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		IsDeleted: d.IsDeleted,
		DeletedAt: d.DeletedAt,
	}, nil
}

func (m Model) ToDomain() domain.User {
	return domain.User{
		ID:        m.ID.Hex(),
		Username:  m.Username,
		Email:     m.Email,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		IsDeleted: m.IsDeleted,
		DeletedAt: m.DeletedAt,
	}
}

type UpdateModel struct {
	Username  *string    `bson:"username,omitempty"`
	Email     *string    `bson:"email,omitempty"`
	UpdatedAt *time.Time `bson:"updatedAt"`
}

type SoftDeleteAndRevertModel struct {
	IsDeleted bool       `bson:"isDeleted"`
	UpdatedAt time.Time  `bson:"updatedAt"`
	DeletedAt *time.Time `bson:"deletedAt"`
}

func ToUpdateModel(d domain.PartialUpdateUser) (UpdateModel, error) {
	return UpdateModel{
		Username:  d.Username,
		Email:     d.Email,
		UpdatedAt: &time.Time{},
	}, nil
}
