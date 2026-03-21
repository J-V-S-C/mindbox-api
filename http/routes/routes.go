package routes

import (
	"database/sql"

	"github.com/J-V-S-C/MindBox/http/controllers"
	"github.com/J-V-S-C/MindBox/internal/database"
	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(router *gin.Engine, db *sql.DB) {
	userRepo := database.NewUserRepository(db)
	userController := controllers.NewUserController(userRepo)

	userGroup := router.Group("/users")
	{
		userGroup.GET("", userController.GetAllUsers)
		userGroup.GET("/:id", userController.GetUser)
		userGroup.POST("/register", userController.CreateUser)
		userGroup.POST("/login", userController.Login)
		userGroup.PUT("/:id", userController.UpdateUser)
		userGroup.DELETE("/:id", userController.DeleteUser)
	}
}
