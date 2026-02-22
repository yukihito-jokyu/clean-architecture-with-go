package usecase

import (
	"context"

	"clean/features/user/domain/model"
)

// UserUsecase はビジネスロジック層が守るべきインターフェースです
type UserUsecase interface {
	GetByID(ctx context.Context, id int) (*model.User, error)
	Register(ctx context.Context, user *model.User) error
}
