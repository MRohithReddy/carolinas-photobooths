package photobooths

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateContact(c *gin.Context) {
	var input Customer
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid name, email, and phone number."})
		return
	}

	customer := h.service.CreateCustomer(input)
	c.JSON(http.StatusCreated, customer)
}

func (h *Handler) GetContacts(c *gin.Context) {
	c.JSON(http.StatusOK, h.service.GetCustomers())
}
