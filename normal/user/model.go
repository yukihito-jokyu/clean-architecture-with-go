package user

import "time"

// User はデータベースの "users" テーブルとマッピングされるモデルです
type User struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	Email     string    `gorm:"unique;not null;size:255" json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ユーザー登録リクエスト用
type RegisterRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
