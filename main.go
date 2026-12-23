package main

import (
	"library_system/controller"
	"library_system/database"
	"library_system/repository"
	"library_system/router"
	"library_system/service"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env,使用系统环境变量")
	}
	dsn := os.Getenv("DB_DSN") //data source name
	jwt_secret := os.Getenv("JWT_SECRET")
	port := os.Getenv("PORT")

	db, err := database.Init(dsn)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	bookRepo := repository.NewBookRepository(db)
	borrowRepo := repository.NewBorrowRepository(db)

	authService := service.NewAuthService(userRepo, []byte(jwt_secret))
	bookService := service.NewBookService(bookRepo)
	borrowService := service.NewBorrowService(borrowRepo, bookRepo, db)

	authCtrl := controller.NewAuthController(authService)
	bookCtrl := controller.NewBookController(bookService)
	borrowCtrl := controller.NewBorrowController(borrowService)

	r := router.Setup(router.Deps{
		AuthCtrl:   authCtrl,
		BookCtrl:   bookCtrl,
		BorrowCtrl: borrowCtrl,
	})

	log.Printf("图书馆系统后端服务启动: http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
