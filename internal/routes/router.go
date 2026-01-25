package routes

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/Michaelpalacce/ReplacedBy/internal/handlers"
	"github.com/Michaelpalacce/ReplacedBy/pkg/environment"
	"github.com/Michaelpalacce/ReplacedBy/pkg/rate"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter configures the application routes.
func SetupRouter(
	counterHandler *handlers.CounterHandler,
	postHandler *handlers.PostHandler,
	staticFiles embed.FS,
) (*gin.Engine, error) {
	r := gin.Default()
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	if environment.IsProd() {
		gin.SetMode(gin.ReleaseMode)
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"https://replacedby.net"},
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
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false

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

	subFS, err := fs.Sub(staticFiles, "dist/assets")
	if err != nil {
		return nil, fmt.Errorf("error trying to find embedded assets: %w", err)
	}
	// Frontend
	r.StaticFS("/assets", http.FS(subFS))
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.JSON(404, gin.H{"error": "API endpoint not found"})
			return
		}

		if c.Request.URL.Path == "/favicon.ico" {
			iconBytes, err := staticFiles.ReadFile("dist/favicon.ico")
			if err != nil {
				c.AbortWithStatus(404)
				return
			}

			c.Data(200, "image/x-icon", iconBytes)
			return
		}

		indexBytes, err := staticFiles.ReadFile("dist/index.html")
		if err != nil {
			c.String(500, "Internal Server Error: Could not load frontend")
			return
		}

		c.Data(200, "text/html; charset=utf-8", indexBytes)
	})

	return r, nil
}
