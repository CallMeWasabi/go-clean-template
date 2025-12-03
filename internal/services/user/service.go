package user

import (
	"context"
	"time"

	"github.com/CallMeWasabi/go-clean-template/internal/domain"
	"github.com/CallMeWasabi/go-clean-template/internal/repositories/user"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/repoerr"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/servererr"
	log "github.com/sirupsen/logrus"
)

type Service interface {
	Store(c context.Context, user domain.User) (string, error)
	Fetch(c context.Context, filter domain.UserFilter) ([]domain.User, int64, error)
	Get(c context.Context, filter domain.UserFilter) (domain.User, error)
	Update(c context.Context, id string, dto domain.UpdateUserDTO) error
	UpdateMany(c context.Context, filter domain.UserFilter, update domain.PartialUpdateUser) error
	Delete(c context.Context, id string) error
}

type service struct {
	userRepo       user.Repository
	contextTimeout time.Duration
}

func NewService(
	userRepo user.Repository,
	timeout time.Duration,
) Service {
	return &service{
		userRepo:       userRepo,
		contextTimeout: timeout,
	}
}

func (s *service) Store(c context.Context, u domain.User) (string, error) {
	c, cancel := context.WithTimeout(c, s.contextTimeout)
	defer cancel()

	// do business logic

	userID, err := s.userRepo.InsertOne(c, u)
	if err != nil {
		msg := "failed to store a new user "
		log.WithError(err).WithFields(log.Fields{
			"user": u,
		}).Error(msg)
		return "", servererr.NewInternalServer(msg)
	}

	return userID, nil
}

func (s *service) Fetch(c context.Context, filter domain.UserFilter) ([]domain.User, int64, error) {
	c, cancel := context.WithTimeout(c, s.contextTimeout)
	defer cancel()

	// do business logic

	userList, totalCount, err := s.userRepo.Fetch(c, filter)
	if err != nil {
		msg := "failed to fetch user"
		log.WithError(err).WithFields(log.Fields{
			"filter": filter,
		}).Error(msg)
		return nil, 0, servererr.NewInternalServer(msg)
	}

	return userList, totalCount, nil
}

func (s *service) Get(c context.Context, filter domain.UserFilter) (domain.User, error) {
	c, cancel := context.WithTimeout(c, s.contextTimeout)
	defer cancel()

	u, err := s.userRepo.Get(c, filter)
	if err != nil {
		if repoerr.IsNotFoundErr(err) {
			return domain.User{}, servererr.NewNotFound("not found user")
		}
		msg := "failed to get user"
		log.WithError(err).WithFields(log.Fields{
			"filter": filter,
		}).Error(msg)
		return domain.User{}, servererr.NewInternalServer(msg)
	}

	return u, nil
}

func (s *service) Update(c context.Context, id string, dto domain.UpdateUserDTO) error {
	c, cancel := context.WithTimeout(c, s.contextTimeout)
	defer cancel()

	// do business logic

	// get old entity
	old, err := s.userRepo.Get(c, domain.UserFilter{ID: &id})
	if err != nil {
		if repoerr.IsNotFoundErr(err) {
			return servererr.NewNotFound("not found user to update")
		}
	}

	// merge
	update := dto.Merge(old)

	if err := s.userRepo.Update(c, id, update); err != nil {
		if repoerr.IsNotFoundErr(err) {
			return servererr.NewNotFound("not found user to update")
		}
		msg := "failed to update user"
		log.WithError(err).WithFields(log.Fields{
			"id":     id,
			"update": update,
		}).Error(msg)
		return servererr.NewInternalServer(msg)
	}

	return nil
}

func (s *service) UpdateMany(c context.Context, filter domain.UserFilter, update domain.PartialUpdateUser) error {
	c, cancel := context.WithTimeout(c, s.contextTimeout)
	defer cancel()

	// do business logic

	if err := s.userRepo.UpdateMany(c, filter, update); err != nil {
		msg := "failed to update user"
		log.WithError(err).WithFields(log.Fields{
			"filter": filter,
			"update": update,
		}).Error(msg)
		return servererr.NewInternalServer(msg)
	}

	return nil
}

func (s *service) Delete(c context.Context, id string) error {
	c, cancel := context.WithTimeout(c, s.contextTimeout)
	defer cancel()

	// do business logic

	if err := s.Delete(c, id); err != nil {
		msg := "failed to delete user"
		log.WithError(err).WithFields(log.Fields{
			"id": id,
		}).Error(msg)
		return servererr.NewInternalServer(msg)
	}

	return nil
}
