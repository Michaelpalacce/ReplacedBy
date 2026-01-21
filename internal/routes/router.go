package routes

import (
	"github.com/Michaelpalacce/ReplacedByAI/internal/handlers"
	"github.com/Michaelpalacce/ReplacedByAI/internal/middleware"
	"github.com/gin-gonic/gin"
)

// SetupRouter configures the application routes.
func SetupRouter(
	userHandler handlers.UsersHandler,
) *gin.Engine {
	r := gin.Default()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	v1 := r.Group("/api/v1")

	authMiddleware := middleware.Auth(userHandler.Service)

	// User Routes
	userRoutes := v1.Group("/users")
	{
		userRoutes.POST("/", userHandler.CreateUser)
		userRoutes.DELETE("/", authMiddleware, userHandler.DeleteUser)
	}

	// // Items Routes
	// itemsRoutes := v1.Group("/items")
	// itemsRoutes.Use(authMiddleware)
	// {
	// 	itemsRoutes.GET("/", itemHandler.GetItem)
	// 	itemsRoutes.POST("/", itemHandler.CreateItem)
	// 	itemsRoutes.DELETE("/", itemHandler.DeleteItem)
	// }

	return r
}
