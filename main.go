//读配置、验空属于启动装配层（main）的职责

package main

import (
	"errors"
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
	dsn := checkEnv("DB_DSN") //data source name
	jwt_secret := checkEnv("JWT_SECRET")
	port := checkEnv("PORT")

	db, err := database.Init(dsn)
	if errors.Is(err, database.ErrDatabaseFailure) {
		log.Fatalln("连接服务器失败")
	} else if errors.Is(err, database.ErrAdminFailure) {
		log.Fatalln("初始化管理员失败")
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
		JWTSecret:  []byte(jwt_secret),
	})

	log.Printf("图书馆系统后端服务启动: http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// os.Getenv 如果环境变量不存在，不会报错，而是直接返回空字符串""。需要验空
func checkEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("未设置环境变量%v", key)
	}
	return v
}
