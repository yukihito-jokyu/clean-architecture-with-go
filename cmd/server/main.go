package main

import (
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"clean/internal/router"
)

func main() {
	// DB初期化 (SQLiteファイル)
	db, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// 今回はツール（golang-migrate等）を導入していないため、
	// プログラム起動時に簡易的にマイグレーションSQLを実行する
	migrationSQL, err := os.ReadFile("db/migrations/000001_create_users_table.up.sql")
	if err == nil {
		if err := db.Exec(string(migrationSQL)).Error; err != nil {
			log.Printf("failed to execute migration: %v", err)
		} else {
			log.Println("migration executed successfully")
		}
	} else {
		log.Printf("failed to read migration file (ignoring): %v", err)
	}

	e := echo.New()

	// ミドルウェアの登録
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// ルーターと依存性注入の初期化
	router.InitRouter(e, db)

	// サーバー起動
	e.Logger.Fatal(e.Start(":8080"))
}
