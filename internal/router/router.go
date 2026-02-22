package router

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"

	"clean/features/user/handler"
	"clean/features/user/repository"
	"clean/features/user/usecase"

	normaluser "clean/normal/user"
)

// InitRouter はEchoルーターを初期化し、ルーティングを設定します
func InitRouter(e *echo.Echo, db *gorm.DB) {
	// 依存性の注入 (Dependency Injection) - クリーンアーキテクチャ
	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUsecase)

	// ルーティング定義 (クリーンアーキテクチャ)
	e.POST("/users", userHandler.Register)

	// 伝統的設計 (Normal Architecture) の登録
	normalUserService := normaluser.NewUserService(db)
	normalUserController := normaluser.NewUserController(normalUserService)

	// "/normal/users" にルーティングを定義
	e.POST("/normal/users", normalUserController.Register)
}
