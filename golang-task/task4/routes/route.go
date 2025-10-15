package routes

import (
	"golang-task/task4/controller"
	"golang-task/task4/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.New()
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.ErrorHandleMiddleware())
	r.Use(gin.Recovery())
	authController := &controller.AuthController{}

	api := r.Group("/api/v1")
	{
		auth := api.Group("")
		{
			auth.POST("/registry", authController.Registry)
			auth.POST("login", authController.Login)
		}

		authenticated := api.Group("")
		authenticated.Use(middleware.AuthMidderware())
		{
			authenticated.GET("/profile", authController.GetProfile)
		}

		posts := authenticated.Group("/posts")
		{
			posts.POST("")
			posts.PUT("/:id")
			posts.DELETE("/:id")

		}

		commets := authenticated.Group("/posts/:postId/comments")
		{
			commets.POST("")
		}

		//公开路由
		public := api.Group("")
		{
			public.GET("/posts")
			public.GET("/post/:id")
		}

		comments := api.Group("/comments")
		{
			comments.GET("/post/:postId")
		}

	}
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "blob api is runging ",
		})
	})

	return r
}
