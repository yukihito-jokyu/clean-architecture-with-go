package usecase

import (
	"context"

	"clean/features/user/domain/model"
	"clean/features/user/domain/repository"
	"clean/features/user/domain/usecase"
	"clean/internal/apperr"
)

type userUsecase struct {
	userRepo repository.UserRepository
}

// NewUserUsecase はユーザーユースケースを作成します
func NewUserUsecase(userRepo repository.UserRepository) usecase.UserUsecase {
	return &userUsecase{userRepo: userRepo}
}

// GetByID はIDに紐づくユーザーを取得します
func (u *userUsecase) GetByID(ctx context.Context, id int) (*model.User, error) {
	return u.userRepo.GetByID(ctx, id)
}

// Register は新しいユーザーを登録します
func (u *userUsecase) Register(ctx context.Context, user *model.User) error {
	// ビジネスロジック1: ドメインルールに基づくバリデーション
	if user.Name == "" || user.Email == "" {
		return apperr.ErrInvalidInput
	}

	// ビジネスロジック2: 重複チェック (同一Emailのユーザーが既に存在しないか確認)
	existingUser, err := u.userRepo.GetByEmail(ctx, user.Email)
	if err == nil && existingUser != nil {
		return apperr.ErrEmailAlreadyExists
	}

	// すべてのビジネスルールを満たしたらDBへの永続化を依頼する
	return u.userRepo.Store(ctx, user)
}
