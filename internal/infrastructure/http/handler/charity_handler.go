package handler

import (
	"strconv"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/domain/service"
	"crowdfunding-be/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CharityHandler struct {
	charityService service.CharityService
}

func NewCharityHandler(charityService service.CharityService) *CharityHandler {
	return &CharityHandler{
		charityService: charityService,
	}
}

// GetCharitiesWithFilter handles GET /charities with query parameters for filtering
func (h *CharityHandler) GetCharitiesWithFilter(c *gin.Context) {
	// Parse query parameters
	filter := &entity.CharityFilter{
		Name:     c.Query("name"),
		Category: c.Query("category"),
		Status:   c.Query("status"),
		SortBy:   c.Query("sort_by"),
		SortDir:  c.Query("sort_dir"),
	}

	// Parse limit and offset
	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filter.Limit = limit
		}
	}
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			filter.Offset = offset
		}
	}

	// Get charities with filter
	charities, err := h.charityService.GetCharitiesWithFilter(c.Request.Context(), filter)
	if err != nil {
		response.InternalServerError(c, "Failed to get charities")
		return
	}

	response.Success(c, "Charities retrieved successfully", charities)
}

// GetCharityByID handles GET /charities/:id
func (h *CharityHandler) GetCharityByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, "Charity ID is required")
		return
	}

	charity, err := h.charityService.GetCharityByID(c.Request.Context(), id)
	if err != nil {
		response.NotFound(c, "Charity not found")
		return
	}

	response.Success(c, "Charity retrieved successfully", charity)
}

// CreateCharity handles POST /charities
func (h *CharityHandler) CreateCharity(c *gin.Context) {
	var charity entity.Charity
	if err := c.ShouldBindJSON(&charity); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	if err := h.charityService.CreateCharity(c.Request.Context(), &charity); err != nil {
		response.InternalServerError(c, "Failed to create charity")
		return
	}

	response.Created(c, "Charity created successfully", charity)
}

// UpdateCharity handles PUT /charities/:id
func (h *CharityHandler) UpdateCharity(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, "Charity ID is required")
		return
	}

	var charity entity.Charity
	if err := c.ShouldBindJSON(&charity); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	// Parse UUID from string and set the ID
	uuid, err := uuid.Parse(id)
	if err != nil {
		response.BadRequest(c, "Invalid charity ID format")
		return
	}
	charity.ID = uuid

	if err := h.charityService.UpdateCharity(c.Request.Context(), &charity); err != nil {
		response.InternalServerError(c, "Failed to update charity")
		return
	}

	response.Success(c, "Charity updated successfully", charity)
}

// DeleteCharity handles DELETE /charities/:id
func (h *CharityHandler) DeleteCharity(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.BadRequest(c, "Charity ID is required")
		return
	}

	if err := h.charityService.DeleteCharity(c.Request.Context(), id); err != nil {
		response.InternalServerError(c, "Failed to delete charity")
		return
	}

	response.Success(c, "Charity deleted successfully", nil)
}
