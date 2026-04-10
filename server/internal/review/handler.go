package review

import (
	"errors"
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

func (h *Handler) GetNext(c *gin.Context) {
	response, err := h.service.GetNext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to get next review"})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetAnswer(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid review id"})
		return
	}

	response, err := h.service.GetAnswer(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, ErrReviewCardNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": "card not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to get answer"})
		}
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) Grade(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid review id"})
		return
	}

	var request GradeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	response, err := h.service.Grade(c.Request.Context(), id, request.Rating)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRating):
			c.JSON(http.StatusBadRequest, gin.H{"message": ErrInvalidRating.Error()})
		case errors.Is(err, ErrReviewCardNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": "card not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to grade review"})
		}
		return
	}

	c.JSON(http.StatusOK, response)
}
