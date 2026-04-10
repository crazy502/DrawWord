package card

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

func (h *Handler) Create(c *gin.Context) {
	var input CreateCardInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}

	card, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidWord), errors.Is(err, ErrInvalidImageData), errors.Is(err, ErrNoDrawing):
			c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create card"})
		}
		return
	}

	c.JSON(http.StatusCreated, ToResponse(card))
}

func (h *Handler) List(c *gin.Context) {
	cards, err := h.service.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to list cards"})
		return
	}

	response := make([]CardResponse, 0, len(cards))
	for _, item := range cards {
		response = append(response, ToResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{"items": response})
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid card id"})
		return
	}

	card, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, ErrCardNotFound):
			c.JSON(http.StatusNotFound, gin.H{"message": "card not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to get card"})
		}
		return
	}

	c.JSON(http.StatusOK, ToResponse(card))
}
