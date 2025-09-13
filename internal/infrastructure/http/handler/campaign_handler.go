package handler

import (
	"strconv"

	"crowdfunding-be/internal/domain/entity"
	"crowdfunding-be/internal/infrastructure/http/middleware"
	"crowdfunding-be/internal/usecase"
	"crowdfunding-be/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type CampaignHandler struct {
	campaignUsecase usecase.CampaignUsecase
	validator       *validator.Validate
}

type CreateCampaignRequest struct {
	Name             string `json:"name" validate:"required,min=3,max=100"`
	ShortDescription string `json:"short_description" validate:"required,min=10,max=200"`
	Description      string `json:"description" validate:"required,min=20"`
	GoalAmount       int    `json:"goal_amount" validate:"required,min=1"`
	Perks            string `json:"perks,omitempty"`
}

type UpdateCampaignRequest struct {
	Name             string `json:"name" validate:"required,min=3,max=100"`
	ShortDescription string `json:"short_description" validate:"required,min=10,max=200"`
	Description      string `json:"description" validate:"required,min=20"`
	GoalAmount       int    `json:"goal_amount" validate:"required,min=1"`
	Perks            string `json:"perks,omitempty"`
	Status           string `json:"status" validate:"oneof=active inactive completed"`
}

func NewCampaignHandler(campaignUsecase usecase.CampaignUsecase) *CampaignHandler {
	return &CampaignHandler{
		campaignUsecase: campaignUsecase,
		validator:       validator.New(),
	}
}

func (h *CampaignHandler) CreateCampaign(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	var req CreateCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	campaign := &entity.Campaign{
		UserID:           userID,
		Name:             req.Name,
		ShortDescription: req.ShortDescription,
		Description:      req.Description,
		GoalAmount:       req.GoalAmount,
		Perks:            req.Perks,
		Status:           "active",
	}

	if err := h.campaignUsecase.CreateCampaign(c.Request.Context(), campaign); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, "Campaign created successfully", campaign)
}

func (h *CampaignHandler) GetCampaign(c *gin.Context) {
	idParam := c.Param("id")

	// Try to parse as UUID first
	if campaignID, err := uuid.Parse(idParam); err == nil {
		campaign, err := h.campaignUsecase.GetCampaign(c.Request.Context(), campaignID)
		if err != nil {
			response.NotFound(c, "Campaign not found")
			return
		}
		response.Success(c, "Campaign retrieved successfully", campaign)
		return
	}

	// If not UUID, treat as slug
	campaign, err := h.campaignUsecase.GetCampaignBySlug(c.Request.Context(), idParam)
	if err != nil {
		response.NotFound(c, "Campaign not found")
		return
	}

	response.Success(c, "Campaign retrieved successfully", campaign)
}

func (h *CampaignHandler) GetCampaigns(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	if search != "" {
		campaigns, err := h.campaignUsecase.SearchCampaigns(c.Request.Context(), search, limit, offset)
		if err != nil {
			response.InternalServerError(c, "Failed to search campaigns")
			return
		}
		response.Success(c, "Campaigns retrieved successfully", campaigns)
		return
	}

	campaigns, total, err := h.campaignUsecase.GetCampaigns(c.Request.Context(), limit, offset)
	if err != nil {
		response.InternalServerError(c, "Failed to retrieve campaigns")
		return
	}

	response.SuccessWithPagination(c, "Campaigns retrieved successfully", campaigns, page, limit, total)
}

func (h *CampaignHandler) GetUserCampaigns(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	campaigns, err := h.campaignUsecase.GetCampaignsByUser(c.Request.Context(), userID, limit, offset)
	if err != nil {
		response.InternalServerError(c, "Failed to retrieve user campaigns")
		return
	}

	response.Success(c, "User campaigns retrieved successfully", campaigns)
}

func (h *CampaignHandler) UpdateCampaign(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	campaignIDParam := c.Param("id")
	campaignID, err := uuid.Parse(campaignIDParam)
	if err != nil {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}

	// Check if user owns the campaign
	existingCampaign, err := h.campaignUsecase.GetCampaign(c.Request.Context(), campaignID)
	if err != nil {
		response.NotFound(c, "Campaign not found")
		return
	}

	if existingCampaign.UserID != userID {
		response.Forbidden(c, "You can only update your own campaigns")
		return
	}

	var req UpdateCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		response.ValidationError(c, err.Error())
		return
	}

	campaign := &entity.Campaign{
		ID:               campaignID,
		Name:             req.Name,
		ShortDescription: req.ShortDescription,
		Description:      req.Description,
		GoalAmount:       req.GoalAmount,
		Perks:            req.Perks,
		Status:           req.Status,
	}

	if err := h.campaignUsecase.UpdateCampaign(c.Request.Context(), campaign); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, "Campaign updated successfully", campaign)
}

func (h *CampaignHandler) DeleteCampaign(c *gin.Context) {
	userID, exists := middleware.GetUserIDFromContext(c)
	if !exists {
		response.Unauthorized(c, "User not authenticated")
		return
	}

	campaignIDParam := c.Param("id")
	campaignID, err := uuid.Parse(campaignIDParam)
	if err != nil {
		response.BadRequest(c, "Invalid campaign ID")
		return
	}

	// Check if user owns the campaign
	existingCampaign, err := h.campaignUsecase.GetCampaign(c.Request.Context(), campaignID)
	if err != nil {
		response.NotFound(c, "Campaign not found")
		return
	}

	if existingCampaign.UserID != userID {
		response.Forbidden(c, "You can only delete your own campaigns")
		return
	}

	if err := h.campaignUsecase.DeleteCampaign(c.Request.Context(), campaignID); err != nil {
		response.InternalServerError(c, "Failed to delete campaign")
		return
	}

	response.Success(c, "Campaign deleted successfully", nil)
}
