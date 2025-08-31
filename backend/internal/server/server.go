package server

import (
	"os"
	"quick-delivery-app/internal/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

type Server struct {
	router *gin.Engine
}

func New() *Server {
	if err := godotenv.Load(); err != nil {
		// Log but don't fail if .env doesn't exist
	}

	router := gin.Default()
	router.Use(corsMiddleware())

	s := &Server{router: router}
	s.setupRoutes()
	return s
}

func (s *Server) Start() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return s.router.Run(":" + port)
}

func (s *Server) setupRoutes() {
	s.router.GET("/health", handlers.HealthCheck)

	api := s.router.Group("/api/v1")
	{
		api.GET("/products", handlers.GetProducts)
		api.POST("/orders", handlers.CreateOrder)
		api.GET("/orders/:id/track", handlers.TrackOrder)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}