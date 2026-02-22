package repository

import (
	"context"
	"errors"
	"time"

	"clean/features/user/domain/model"
	"clean/features/user/domain/repository"

	"gorm.io/gorm"
)

type userORM struct {
	ID        int    `gorm:"primaryKey"`
	Name      string `gorm:"size:255;not null"`
	Email     string `gorm:"unique;not null;size:255"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (userORM) TableName() string {
	return "users"
}

func (orm *userORM) toDomain() *model.User {
	return &model.User{
		ID:        orm.ID,
		Name:      orm.Name,
		Email:     orm.Email,
		CreatedAt: orm.CreatedAt,
		UpdatedAt: orm.UpdatedAt,
	}
}

func fromDomain(u *model.User) *userORM {
	return &userORM{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*model.User, error) {
	var orm userORM

	err := r.db.WithContext(ctx).First(&orm, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return orm.toDomain(), nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	var orm userORM

	err := r.db.WithContext(ctx).Where("email = ?", email).First(&orm).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, err
	}

	return orm.toDomain(), nil
}

func (r *userRepository) Store(ctx context.Context, user *model.User) error {
	orm := fromDomain(user)

	err := r.db.WithContext(ctx).Create(orm).Error
	if err != nil {
		return err
	}

	// GORMによって採番されたIDや日付をドメインモデルに反映
	user.ID = orm.ID
	user.CreatedAt = orm.CreatedAt
	user.UpdatedAt = orm.UpdatedAt
	return nil
}
