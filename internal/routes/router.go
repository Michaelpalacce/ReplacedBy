package routes

import (
	"github.com/Michaelpalacce/ReplacedByAI/internal/handlers"
	"github.com/Michaelpalacce/ReplacedByAI/pkg/rate"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter configures the application routes.
func SetupRouter(
	counterHandler *handlers.CounterHandler,
	postHandler *handlers.PostHandler,
) *gin.Engine {
	r := gin.Default()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(cors.Default()) // @TODO: Don't allow everything at some point

	v1 := r.Group("/api/v1")

	// Counter Routes
	counterRoutes := v1.Group("/counter")
	{
		counterRoutes.GET("", counterHandler.GetCounters)
	}

	// Post Routes
	postRoutes := v1.Group("/posts")
	{
		postRoutes.GET("/approved", postHandler.GetApprovedPosts)

		limited := postRoutes.Group("")
		limited.Use(rate.RateLimiter())
		{
			limited.POST("", postHandler.CreatePost)
		}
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
