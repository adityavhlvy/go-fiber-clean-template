package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/adityavhlvy/go-fiber-clean-template/internal/entity"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/model"
	"github.com/adityavhlvy/go-fiber-clean-template/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	Create(ctx context.Context, req *model.CreateUserRequest) (*model.UserResponse, error)
	FindByID(ctx context.Context, id int64) (*model.UserResponse, error)
	FindAll(ctx context.Context, limit, offset int) ([]model.UserResponse, error)
	Update(ctx context.Context, id int64, req *model.UpdateUserRequest) (*model.UserResponse, error)
	SoftKill(ctx context.Context, id int64) error
	HardKill(ctx context.Context, id int64) error
	Restore(ctx context.Context, id int64) error
}

type userUsecase struct {
	userRepo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) UserUsecase {
	return &userUsecase{userRepo: repo}
}

func (uc *userUsecase) Create(ctx context.Context, req *model.CreateUserRequest) (*model.UserResponse, error) {
	// Check if email exists
	existingUser, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

func (uc *userUsecase) FindByID(ctx context.Context, id int64) (*model.UserResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	return toUserResponse(user), nil
}

func (uc *userUsecase) FindAll(ctx context.Context, limit, offset int) ([]model.UserResponse, error) {
	users, err := uc.userRepo.FindAll(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []model.UserResponse
	for _, user := range users {
		responses = append(responses, *toUserResponse(&user))
	}
	return responses, nil
}

func (uc *userUsecase) Update(ctx context.Context, id int64, req *model.UpdateUserRequest) (*model.UserResponse, error) {
	user, err := uc.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		// Check if new email is taken
		if req.Email != user.Email {
			existingUser, err := uc.userRepo.FindByEmail(ctx, req.Email)
			if err != nil {
				return nil, err
			}
			if existingUser != nil {
				return nil, errors.New("email already exists")
			}
			user.Email = req.Email
		}
	}
	// UpdatedAt is handled by DB trigger, but we update struct for response
	user.UpdatedAt = time.Now()

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

func (uc *userUsecase) SoftKill(ctx context.Context, id int64) error {
	user, err := uc.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}
	return uc.userRepo.SoftDelete(ctx, id)
}

func (uc *userUsecase) HardKill(ctx context.Context, id int64) error {
	// We might want to allow hard deleting even if soft deleted, so we can skip FindByID check or use a FindByIDIncludeDeleted if needed.
	// For now, let's assume we can hard kill any ID.
	return uc.userRepo.HardDelete(ctx, id)
}

func (uc *userUsecase) Restore(ctx context.Context, id int64) error {
	return uc.userRepo.Restore(ctx, id)
}

func toUserResponse(user *entity.User) *model.UserResponse {
	return &model.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
