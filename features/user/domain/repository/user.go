package repository

import (
	"context"

	"clean/features/user/domain/model"
)

// UserRepository はデータ保存層が守るべきインターフェースです
type UserRepository interface {
	GetByID(ctx context.Context, id int) (*model.User, error)
	GetByEmail(ctx context.Context, email string) (*model.User, error)
	Store(ctx context.Context, user *model.User) error
}
