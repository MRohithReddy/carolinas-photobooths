package photobooths

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	defaultPage     = 1
	defaultPageSize = 10
)

var allowedPageSizes = map[int]bool{
	10:  true,
	20:  true,
	50:  true,
	100: true,
}

type Handler struct {
	service CustomerService
}

func NewHandler(service CustomerService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateContact(c *gin.Context) {
	var input Customer
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid name, email, and phone number."})
		return
	}

	customer, err := h.service.CreateCustomer(c.Request.Context(), input)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, customer)
}

func (h *Handler) GetContacts(c *gin.Context) {
	customers, err := h.service.GetCustomers(c.Request.Context())
	if err != nil {
		respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, customers)
}

func (h *Handler) GetAdminContacts(c *gin.Context) {
	page, pageSize, ok := parsePagination(c)
	if !ok {
		return
	}

	result, err := h.service.GetCustomersPaginated(c.Request.Context(), page, pageSize)
	if err != nil {
		respondServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) UpdateContact(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input Customer
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Please provide a valid name, email, and phone number."})
		return
	}

	updated, err := h.service.UpdateCustomer(c.Request.Context(), id, input)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *Handler) PatchAdminContactStatus(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input CustomerStatusUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be one of new, confirmed, or completed."})
		return
	}

	updated, err := h.service.UpdateCustomerStatus(c.Request.Context(), id, input.Status)
	if err != nil {
		respondServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (h *Handler) DeleteContact(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.service.DeleteCustomer(c.Request.Context(), id); err != nil {
		respondServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func respondServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found."})
	case errors.Is(err, ErrDuplicateEmail), errors.Is(err, ErrDuplicatePhone):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error."})
	}
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid customer ID."})
		return 0, false
	}
	return id, true
}

func parsePagination(c *gin.Context) (int, int, bool) {
	page := defaultPage
	if rawPage := c.Query("page"); rawPage != "" {
		parsed, err := strconv.Atoi(rawPage)
		if err != nil || parsed < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer."})
			return 0, 0, false
		}
		page = parsed
	}

	pageSize := defaultPageSize
	if rawSize := c.Query("pageSize"); rawSize != "" {
		parsed, err := strconv.Atoi(rawSize)
		if err != nil || !allowedPageSizes[parsed] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "pageSize must be one of 10, 20, 50, or 100."})
			return 0, 0, false
		}
		pageSize = parsed
	}

	return page, pageSize, true
}
