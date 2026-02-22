package user

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"clean/internal/apperr"
)

// UserService はユーザーに関するビジネスロジックとデータベース操作を一緒に担当します
type UserService struct {
	db *gorm.DB
}

// NewUserService はUserServiceを初期化します
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

// Register はユーザーをデータベースに登録します
func (s *UserService) Register(ctx context.Context, name, email string) (*User, error) {
	// ビジネスロジック1: バリデーション
	if name == "" || email == "" {
		return nil, apperr.ErrInvalidInput
	}

	// ビジネスロジック2: 重複チェック (同一Emailのユーザーが既に存在しないか確認)
	var existing User
	if err := s.db.WithContext(ctx).Where("email = ?", email).First(&existing).Error; err == nil {
		return nil, apperr.ErrEmailAlreadyExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	user := &User{
		Name:  name,
		Email: email,
	}

	// データベースに直接保存（クリーンアーキテクチャのRepositoryを介さない）
	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}
