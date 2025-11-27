package repository

import (
	"context"
	"errors"
	"time"

	"github.com/adityavhlvy/go-fiber-clean-template/internal/entity"
	"github.com/gocraft/dbr/v2"
)

type UserRepository interface {
	Create(ctx context.Context, user *entity.User) error
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	FindAll(ctx context.Context, limit, offset int) ([]entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	SoftDelete(ctx context.Context, id int64) error
	HardDelete(ctx context.Context, id int64) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	Restore(ctx context.Context, id int64) error
}

type userRepository struct {
	db *dbr.Connection
}

func NewUserRepository(db *dbr.Connection) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	sess := r.db.NewSession(nil)
	err := sess.InsertInto("users").
		Columns("name", "email", "password", "created_at", "updated_at").
		Record(user).
		Returning("id").
		Load(&user.ID)
	return err
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	sess := r.db.NewSession(nil)
	var user entity.User
	err := sess.Select("*").
		From("users").
		Where("id = ? AND deleted_at IS NULL", id).
		LoadOne(&user)

	if errors.Is(err, dbr.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindAll(ctx context.Context, limit, offset int) ([]entity.User, error) {
	sess := r.db.NewSession(nil)
	var users []entity.User
	_, err := sess.Select("*").
		From("users").
		Where("deleted_at IS NULL").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		Load(&users)
	return users, err
}

func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	sess := r.db.NewSession(nil)
	_, err := sess.Update("users").
		Set("name", user.Name).
		Set("email", user.Email).
		// updated_at handled by trigger
		Where("id = ?", user.ID).
		Exec()
	return err
}

func (r *userRepository) SoftDelete(ctx context.Context, id int64) error {
	sess := r.db.NewSession(nil)
	_, err := sess.Update("users").
		Set("deleted_at", time.Now()).
		Where("id = ?", id).
		Exec()
	return err
}

func (r *userRepository) HardDelete(ctx context.Context, id int64) error {
	sess := r.db.NewSession(nil)
	_, err := sess.DeleteFrom("users").
		Where("id = ?", id).
		Exec()
	return err
}

func (r *userRepository) Restore(ctx context.Context, id int64) error {
	sess := r.db.NewSession(nil)
	_, err := sess.Update("users").
		Set("deleted_at", nil).
		Where("id = ?", id).
		Exec()
	return err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	sess := r.db.NewSession(nil)
	var user entity.User
	err := sess.Select("*").
		From("users").
		Where("email = ?", email).
		LoadOne(&user)

	if errors.Is(err, dbr.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
