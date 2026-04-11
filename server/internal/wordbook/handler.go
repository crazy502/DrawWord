package wordbook

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetToday(c *gin.Context) {
	count, _ := strconv.Atoi(c.Query("count"))

	words, err := h.service.GetToday(c.Request.Context(), count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to get today words"})
		return
	}

	c.JSON(http.StatusOK, TodayWordsResponse{Words: words})
}
