package handlers

import (
	"net/http"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type MoviePersonHandler struct {
	service *services.MoviePersonService
}

func NewMoviePersonHandler() *MoviePersonHandler {
	return &MoviePersonHandler{
		service: services.NewMoviePersonService(),
	}
}

func (h *MoviePersonHandler) AssignPerson(c *gin.Context) {

	movieID := c.Param("id")

	var req dto.AssignPersonRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	err := h.service.AssignPerson(movieID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Person assigned successfully",
	})
}