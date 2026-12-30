package routes

import (
	"net/http"

	"go-server/internal/controllers"
	"go-server/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.uber.org/zap"
)

func Setup(database *mongo.Database, logger *zap.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true, 
			"message": "Go API is running",
		})
	})

	router.GET("/api/v1/health", func(c *gin.Context) {
		if err := database.Client().Ping(c.Request.Context(), nil); err != nil {
			logger.Error("MongoDB health check failed", zap.Error(err))
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false, 
				"message": "Database unavailable",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true, 
			"message": "API and MongoDB are healthy",
			"database": database.Name(),
		})
	})

	auth := controllers.NewAuthController(database, logger)
	authRoutes := router.Group("/api/v1/auth")
	{
		authRoutes.POST("/register", auth.Register)
		authRoutes.POST("/login", auth.Login)
		authRoutes.GET("/me", middleware.RequireAuth(), auth.Me)
	}



	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "This Endpoint does not exist, kindly check the spelling and try again",
		})
	})


	return router
}
