package main

import (
	"log"
	"os"
	"time"

	_ "task-manager/backend/docs"
	"task-manager/backend/internal/handlers"
	"task-manager/backend/internal/repositories"
	"task-manager/backend/internal/services"
	"task-manager/backend/internal/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

//go:generate go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --outputTypes go,json --output docs

// @title Taskify API
// @version 1.0
// @description Manage personal and shared tasks. Access and refresh JWTs last one hour. Refresh before expiry and replace both tokens.
// @BasePath /api/v1
// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description Enter Bearer followed by a space and the access token.
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	auth, err := services.NewAuthService(os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	db, err := repositories.NewDatabaseConfig().Connect()
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	return newRouter(db, auth).Run(utils.GetEnv("HTTP_ADDR", ":8080"))
}

func newRouter(db *gorm.DB, auth services.AuthService) *gin.Engine {
	authHandler := handlers.NewAuthHandler(db, auth)
	taskHandler := handlers.NewTaskHandler(db, services.NewTaskService())
	refreshHandler := handlers.NewRefreshHandler(db, auth)
	userHandler := handlers.NewUserHandler(db, services.NewUserService())
	registrationHandler := handlers.NewRegisterHandler(db, services.NewRegisterService())
	require := authHandler.Require
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://host.docker.internal"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length", "X-Total-Count", "X-Page", "X-Page-Size"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.GET("/healthz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(c.Request.Context()) != nil {
			c.Status(503)
			return
		}
		c.Status(200)
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	v1 := r.Group("/api/v1")
	public := v1.Group("/auth")
	public.POST("/register", registrationHandler.Registration)
	public.POST("/login", authHandler.Token)
	public.POST("/refresh", refreshHandler.Refresh)

	tasks := v1.Group("/tasks")
	tasks.POST("", require("task", "write"), taskHandler.CreateTask)
	tasks.PUT("/:id", require("task", "write"), taskHandler.UpdateTask)
	tasks.DELETE("/:id", require("task", "delete"), taskHandler.DeleteTask)
	tasks.GET("/:id", require("task", "read"), taskHandler.GetTaskByID)
	tasks.GET("", require("task", "read"), taskHandler.GetTasks)

	users := v1.Group("/users")
	users.DELETE("/:user_id", require("user", "delete"), userHandler.DeleteUser)
	users.GET("", require("user", "read"), userHandler.GetUsers)
	users.GET("/:user_id/tasks", require("task", "read"), taskHandler.GetTasks)
	users.GET("/profile", require("profile", "read"), userHandler.GetUserProfile)
	users.GET("/profile/:user_id", require("profile", "read"), userHandler.GetUserProfile)
	return r
}
