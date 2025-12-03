package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/CallMeWasabi/go-clean-template/internal/domain"
	"github.com/CallMeWasabi/go-clean-template/internal/utils"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/mongoerr"
	"github.com/CallMeWasabi/go-clean-template/internal/utils/mongoutil"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const CollectionName = "users"

type Repository interface {
	InsertOne(c context.Context, u domain.User) (string, error)
	InsertMany(c context.Context, userList []domain.User) ([]string, error)

	Fetch(c context.Context, filter domain.UserFilter) ([]domain.User, int64, error)
	Get(c context.Context, filter domain.UserFilter) (domain.User, error)

	// Replace entity
	Update(c context.Context, id string, u domain.User) error

	// Partial update
	UpdateMany(c context.Context, filter domain.UserFilter, update domain.PartialUpdateUser) error

	Delete(c context.Context, id string) error
	DeleteMany(c context.Context, filter domain.UserFilter) error
}

type repository struct {
	db *mongo.Database
}

func NewRepository(db *mongo.Database) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) buildQuery(filter domain.UserFilter) (bson.M, error) {
	query := make(bson.M)

	if filter.ID != nil {
		oid, err := bson.ObjectIDFromHex(*filter.ID)
		if err != nil {
			return nil, err
		}
		query["_id"] = oid
	}

	if filter.Username != nil {
		query["username"] = *filter.Username
	}

	if filter.Email != nil {
		query["email"] = *filter.Email
	}

	return query, nil
}

func (r *repository) InsertMany(c context.Context, userList []domain.User) ([]string, error) {
	collection := r.db.Collection(CollectionName)

	modelList := make([]Model, len(userList))
	for i, u := range userList {
		m, err := ToModel(u)
		if err != nil {
			return nil, fmt.Errorf("failed to convert user domain to model: %w", err)
		}
		modelList[i] = m
	}

	result, err := collection.InsertMany(c, modelList)
	if err != nil {
		return nil, fmt.Errorf("failed to execute mongo insert many: %w", err)
	}

	// convert bson id to string
	ids := make([]string, len(result.InsertedIDs))
	for i, oid := range result.InsertedIDs {
		id, ok := oid.(bson.ObjectID)
		if !ok {
			return nil, mongoerr.ErrAssertionBson
		}
		ids[i] = id.Hex()
	}

	return ids, nil
}

func (r *repository) InsertOne(c context.Context, u domain.User) (string, error) {
	collection := r.db.Collection(CollectionName)

	m, err := ToModel(u)
	if err != nil {
		return "", fmt.Errorf("failed to convert user domain to model: %w", err)
	}

	result, err := collection.InsertOne(c, m)
	if err != nil {
		return "", fmt.Errorf("failed to execute mongo insert one: %w", err)
	}

	oid, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		return "", fmt.Errorf("failed to assert type bson object id: %w", err)
	}

	return oid.Hex(), nil
}

func (r *repository) Fetch(c context.Context, filter domain.UserFilter) ([]domain.User, int64, error) {
	collection := r.db.Collection(CollectionName)

	// build query
	query, err := r.buildQuery(filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to build query: %w", err)
	}

	// count doc
	totalCount, err := collection.CountDocuments(c, query)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count documents: %w", err)
	}

	// return empty slice
	if totalCount == 0 {
		return []domain.User{}, 0, nil
	}

	// build fetch options
	opts := options.Find()
	if filter.Offset > 0 {
		opts.SetSkip(filter.Offset)
	}
	if filter.Limit > 0 {
		opts.SetLimit(filter.Limit)
	}
	if filter.SortBy != "" {
		sortOrder := 1 // asc
		if filter.SortDesc {
			sortOrder = -1
		}

		opts.SetSort(bson.D{{Key: filter.SortBy, Value: sortOrder}})
	} else {
		// default sort by createdAt
		opts.SetSort(bson.D{{Key: "createdAt", Value: -1}})
	}

	// fetch
	cursor, err := collection.Find(c, query, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to execute mongo find: %w", err)
	}
	defer mongoutil.SafeCloseCursor(c, cursor)

	// load result to model list
	var modelList []Model
	if err := cursor.All(c, &modelList); err != nil {
		return nil, 0, fmt.Errorf("failed to store fetch result from cursor to model: %w", err)
	}

	// convert from model to domain
	domainList := make([]domain.User, len(modelList))
	for i, m := range modelList {
		domainList[i] = m.ToDomain()
	}

	return domainList, totalCount, nil
}

func (r *repository) Get(c context.Context, filter domain.UserFilter) (domain.User, error) {
	collection := r.db.Collection(CollectionName)

	query, err := r.buildQuery(filter)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to build query: %w", err)
	}

	var m Model
	if err := collection.FindOne(c, query).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.User{}, err
		}
		return domain.User{}, fmt.Errorf("failed to execute mongo find one: %w", err)
	}

	return m.ToDomain(), err
}

func (r *repository) Update(c context.Context, id string, u domain.User) error {
	collection := r.db.Collection(CollectionName)

	query, err := r.buildQuery(domain.UserFilter{ID: &id})
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	// replacement model
	m, err := ToModel(u)
	if err != nil {
		return fmt.Errorf("failed to convert from user to model: %w", err)
	}
	m.UpdatedAt = time.Now()

	result, err := collection.ReplaceOne(c, query, m)
	if err != nil {
		return fmt.Errorf("failed to execute mongo repalce one: %w", err)
	}
	if result.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *repository) UpdateMany(c context.Context, filter domain.UserFilter, update domain.PartialUpdateUser) error {
	collection := r.db.Collection(CollectionName)

	query, err := r.buildQuery(filter)
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	m, err := ToUpdateModel(update)
	if err != nil {
		return fmt.Errorf("failed to convert update user domain to update model: %w", err)
	}
	m.UpdatedAt = utils.ToPtrSafe(time.Now())

	// mongo update command
	updateDoc := bson.M{"$set": m}
	if _, err := collection.UpdateMany(c, query, updateDoc); err != nil {
		return fmt.Errorf("failed to execute mongo update many: %w", err)
	}

	return nil
}

func (r *repository) Delete(c context.Context, id string) error {
	collection := r.db.Collection(CollectionName)

	query, err := r.buildQuery(domain.UserFilter{ID: &id})
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	var m Model
	if err := collection.FindOne(c, query).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}
		return fmt.Errorf("failed to execute mongo find one: %w", err)
	}

	m.IsDeleted = true
	m.DeletedAt = utils.ToPtrSafe(time.Now())
	if _, err := collection.ReplaceOne(c, query, m); err != nil {
		return fmt.Errorf("failed to execute mongo replace one: %w", err)
	}

	return nil
}

func (r *repository) DeleteMany(c context.Context, filter domain.UserFilter) error {
	collection := r.db.Collection(CollectionName)

	query, err := r.buildQuery(filter)
	if err != nil {
		return fmt.Errorf("failed to build query: %w", err)
	}

	now := time.Now()
	m := SoftDeleteAndRevertModel{
		IsDeleted: true,
		UpdatedAt: now,
		DeletedAt: &now,
	}
	updateDoc := bson.M{"$set": m}

	if _, err := collection.UpdateMany(c, query, updateDoc); err != nil {
		return fmt.Errorf("failed to execute mongo update many: %w", err)
	}

	return nil
}
