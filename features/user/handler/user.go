package handler

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	domainModel "clean/features/user/domain/model"
	"clean/features/user/domain/usecase"
	"clean/features/user/handler/model"
	"clean/internal/apperr"
)

type UserHandler struct {
	userUsecase usecase.UserUsecase
}

func NewUserHandler(userUsecase usecase.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

// Register はユーザー登録用エンドポイントのハンドラです
func (h *UserHandler) Register(c echo.Context) error {
	var req model.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request body"})
	}

	// 簡易バリデーション
	if req.Name == "" || req.Email == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Name and Email are required"})
	}

	ctx := c.Request().Context()
	user := &domainModel.User{
		Name:  req.Name,
		Email: req.Email,
	}

	// ビジネスロジックの呼び出し
	if err := h.userUsecase.Register(ctx, user); err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidInput):
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		case errors.Is(err, apperr.ErrEmailAlreadyExists):
			return c.JSON(http.StatusConflict, map[string]string{"message": err.Error()}) // 400(StatusBadRequest)でも良いですが、重複の場合は409(StatusConflict)が適しています
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Internal Server Error"})
		}
	}

	res := model.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	// 201 Created で返却
	return c.JSON(http.StatusCreated, res)
}
