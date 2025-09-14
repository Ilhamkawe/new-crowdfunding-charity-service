package service

import (
	"context"

	"crowdfunding-be/internal/domain/entity"

	"github.com/google/uuid"
)

type UserService interface {
	Register(ctx context.Context, user *entity.User) error
	Login(ctx context.Context, email, password string) (string, error)
	GetProfile(ctx context.Context, userID uuid.UUID) (*entity.User, error)
	UpdateProfile(ctx context.Context, user *entity.User) error
	ChangePassword(ctx context.Context, userID uuid.UUID, oldPassword, newPassword string) error
	GetUsers(ctx context.Context, limit, offset int) ([]*entity.User, int64, error)
}
