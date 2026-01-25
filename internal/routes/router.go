package routes

import (
	"github.com/Michaelpalacce/ReplacedByAI/internal/handlers"
	"github.com/Michaelpalacce/ReplacedByAI/pkg/environment"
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
	if environment.IsProd() {
		gin.SetMode(gin.ReleaseMode)
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"https://ihavebeenreplaced.com"},
			AllowMethods:     []string{"GET", "POST"},
			AllowHeaders:     []string{"*"},
			ExposeHeaders:    []string{"*"},
			AllowCredentials: true,
			MaxAge:           12 * 3600,
		}))
	} else {
		gin.SetMode(gin.DebugMode)
		r.Use(cors.Default())
	}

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
