package domain

import "time"

type User struct {
	ID        string     `json:"id"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	IsDeleted bool       `json:"-"`
	DeletedAt *time.Time `json:"-"`
}

type UserFilter struct {
	ID       *string
	Username *string
	Email    *string

	Offset int64
	Limit  int64

	SortBy   string // field name e.g. _id, username, email
	SortDesc bool
}

type UpdateUserDTO struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func (u UpdateUserDTO) Merge(old User) User {
	return User{
		ID:        old.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: old.CreatedAt,
		UpdatedAt: old.UpdatedAt,
		IsDeleted: old.IsDeleted,
		DeletedAt: old.DeletedAt,
	}
}

type PartialUpdateUser struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
}
