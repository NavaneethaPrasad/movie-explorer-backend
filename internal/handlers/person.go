package handlers

import (
	"net/http"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type PersonHandler struct {
	personService *services.PersonService
}

func NewPersonHandler() *PersonHandler {
	return &PersonHandler{
		personService: services.NewPersonService(),
	}
}

// POST /people
func (h *PersonHandler) CreatePerson(c *gin.Context) {
	var req dto.CreatePersonRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	person, err := h.personService.Create(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Person created successfully",
		"data":    person,
	})
}

// GET /people
func (h *PersonHandler) GetPeople(c *gin.Context) {

	people, err := h.personService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(people),
		"data":    people,
	})
}

// PUT /people/:id
func (h *PersonHandler) UpdatePerson(c *gin.Context) {

	id := c.Param("id")

	var req dto.UpdatePersonRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	person, err := h.personService.Update(id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Person updated successfully",
		"data":    person,
	})
}

// DELETE /people/:id
func (h *PersonHandler) DeletePerson(c *gin.Context) {

	id := c.Param("id")

	err := h.personService.Delete(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Person not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Person deleted successfully",
	})
}