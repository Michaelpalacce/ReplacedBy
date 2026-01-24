package routes

import (
	"github.com/Michaelpalacce/ReplacedByAI/internal/handlers"
	"github.com/Michaelpalacce/ReplacedByAI/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter configures the application routes.
func SetupRouter(
	userHandler *handlers.UsersHandler,
	counterHandler *handlers.CounterHandler,
) *gin.Engine {
	r := gin.Default()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(cors.Default()) // @TODO: Don't allow everything at some point

	v1 := r.Group("/api/v1")

	authMiddleware := middleware.Auth(userHandler.Service)

	// Counter Routes
	counterRoutes := v1.Group("/counter")
	{
		counterRoutes.GET("", counterHandler.GetCounters)
	}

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
