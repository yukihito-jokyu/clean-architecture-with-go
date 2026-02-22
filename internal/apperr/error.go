package apperr

// AppError はアプリケーション固有のエラー型です
type AppError string

func (e AppError) Error() string {
	return string(e)
}

const (
	ErrInvalidInput       AppError = "ユーザー情報が不正です"
	ErrEmailAlreadyExists AppError = "すでに登録されているメールアドレスです"
)
