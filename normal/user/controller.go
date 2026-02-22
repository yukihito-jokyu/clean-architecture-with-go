package user

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"clean/internal/apperr"
)

// UserController はHTTPリクエストを受け取り、サービスを呼び出してレスポンスを返します
type UserController struct {
	service *UserService
}

// NewUserController はUserControllerを初期化します
func NewUserController(service *UserService) *UserController {
	return &UserController{service: service}
}

// Register はPOST /normal/users に対するハンドラです
func (ctrl *UserController) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Invalid request body"})
	}

	// UI層での簡易バリデーション
	if req.Name == "" || req.Email == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Name and Email are required"})
	}

	ctx := c.Request().Context()

	// サービス（ビジネスロジック＋DBアクセス）の呼び出し
	user, err := ctrl.service.Register(ctx, req.Name, req.Email)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidInput):
			return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
		case errors.Is(err, apperr.ErrEmailAlreadyExists):
			return c.JSON(http.StatusConflict, map[string]string{"message": err.Error()})
		default:
			return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Internal Server Error"})
		}
	}

	// DBのモデルをそのままJSONとして返却
	return c.JSON(http.StatusCreated, user)
}
