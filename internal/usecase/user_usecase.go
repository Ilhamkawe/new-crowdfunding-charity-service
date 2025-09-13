package usecase

import (
	"context"
	"errors"
	"time"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	Register(ctx context.Context, user *entity.User) error
	Login(ctx context.Context, email, password string) (string, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*entity.User, error)
	UpdateProfile(ctx context.Context, user *entity.User) error
	ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error
	GetUsers(ctx context.Context, limit, offset int) ([]*entity.User, int64, error)
}

type userUsecase struct {
	userRepo   repository.UserRepository
	jwtSecret  string
	jwtExpires time.Duration
}

func NewUserUsecase(userRepo repository.UserRepository, jwtSecret string, jwtExpires time.Duration) UserUsecase {
	return &userUsecase{
		userRepo:   userRepo,
		jwtSecret:  jwtSecret,
		jwtExpires: jwtExpires,
	}
}

func (u *userUsecase) Register(ctx context.Context, user *entity.User) error {
	// Check if email already exists
	existingUser, _ := u.userRepo.GetByEmail(ctx, user.Email)
	if existingUser != nil {
		return errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)

	// Set default role if not specified
	if user.Role == "" {
		user.Role = "user"
	}

	return u.userRepo.Create(ctx, user)
}

func (u *userUsecase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(u.jwtExpires).Unix(),
	})

	tokenString, err := token.SignedString([]byte(u.jwtSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (u *userUsecase) GetProfile(ctx context.Context, userID uuid.UUID) (*entity.User, error) {
	return u.userRepo.GetByID(ctx, userID)
}

func (u *userUsecase) UpdateProfile(ctx context.Context, user *entity.User) error {
	existingUser, err := u.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}

	// Update only allowed fields
	existingUser.Name = user.Name
	existingUser.Avatar = user.Avatar

	return u.userRepo.Update(ctx, existingUser)
}

func (u *userUsecase) ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error {
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	// Check old password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword))
	if err != nil {
		return errors.New("invalid old password")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	return u.userRepo.Update(ctx, user)
}

func (u *userUsecase) GetUsers(ctx context.Context, limit, offset int) ([]*entity.User, int64, error) {
	users, err := u.userRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := u.userRepo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	return users, count, nil
}
