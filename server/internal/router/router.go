package router

import (
	"net/http"

	"drawword/server/internal/card"
	"drawword/server/internal/review"
	"drawword/server/internal/wordbook"

	"github.com/gin-gonic/gin"
)

func New(cardHandler *card.Handler, reviewHandler *review.Handler, wordbookHandler *wordbook.Handler) *gin.Engine {
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery(), corsMiddleware())

	engine.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := engine.Group("/api")
	{
		api.POST("/cards", cardHandler.Create)
		api.GET("/cards", cardHandler.List)
		api.GET("/cards/:id", cardHandler.GetByID)

		api.GET("/wordbooks/today", wordbookHandler.GetToday)

		api.GET("/reviews/next", reviewHandler.GetNext)
		api.GET("/reviews/:id/answer", reviewHandler.GetAnswer)
		api.POST("/reviews/:id/grade", reviewHandler.Grade)
	}

	return engine
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
