package router

import (
	"library_system/controller"
	"library_system/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Deps 组装路由所需的控制器
type Deps struct {
	AuthCtrl   *controller.AuthController
	BookCtrl   *controller.BookController
	BorrowCtrl *controller.BorrowController
	JWTSecret  []byte
}

// Setup 注册全部路由。
func Setup(deps Deps) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{ // 允许的请求源
			"http://localhost:5173", // 前端vite的默认启动地址
			"http://10.160.201.210:5173",
			"http://10.162.74.136:5173",
			"http://192.168.43.5:5173",
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},                   // 允许的请求方法
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"}, // 允许的请求头
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", deps.AuthCtrl.Register)
			auth.POST("/login", deps.AuthCtrl.Login)
		}

		// 登录后可访问的接口
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(deps.JWTSecret)) //Use() 接收的是 gin.HandlerFunc : func(c *gin.Context)
		{
			books := protected.Group("/books")
			{
				books.GET("", deps.BookCtrl.List)
				books.POST("", middleware.AdminOnly(), deps.BookCtrl.Create)
				books.PUT("/:id", middleware.AdminOnly(), deps.BookCtrl.Update)
				books.DELETE("/:id", middleware.AdminOnly(), deps.BookCtrl.Delete)
			}

			borrow := protected.Group("/borrow")
			{
				borrow.POST("", deps.BorrowCtrl.Borrow)
				borrow.POST("/return", deps.BorrowCtrl.Return)
				borrow.GET("/records", deps.BorrowCtrl.ListMy)
			}

		}
	}

	return r
}
