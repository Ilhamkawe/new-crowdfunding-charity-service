package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Meta Meta        `json:"meta"`
	Data interface{} `json:"data,omitempty"`
}

type Meta struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Status  string `json:"status"`
}

type PaginationMeta struct {
	Meta
	Pagination Pagination `json:"pagination"`
}

type Pagination struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	TotalPages  int64 `json:"total_pages"`
}

type PaginatedResponse struct {
	Meta PaginationMeta `json:"meta"`
	Data interface{}    `json:"data,omitempty"`
}

func Success(c *gin.Context, message string, data interface{}) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusOK,
			Status:  "success",
		},
		Data: data,
	}
	c.JSON(http.StatusOK, response)
}

func Created(c *gin.Context, message string, data interface{}) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusCreated,
			Status:  "success",
		},
		Data: data,
	}
	c.JSON(http.StatusCreated, response)
}

func BadRequest(c *gin.Context, message string) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusBadRequest,
			Status:  "error",
		},
	}
	c.JSON(http.StatusBadRequest, response)
}

func Unauthorized(c *gin.Context, message string) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusUnauthorized,
			Status:  "error",
		},
	}
	c.JSON(http.StatusUnauthorized, response)
}

func Forbidden(c *gin.Context, message string) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusForbidden,
			Status:  "error",
		},
	}
	c.JSON(http.StatusForbidden, response)
}

func NotFound(c *gin.Context, message string) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusNotFound,
			Status:  "error",
		},
	}
	c.JSON(http.StatusNotFound, response)
}

func InternalServerError(c *gin.Context, message string) {
	response := Response{
		Meta: Meta{
			Message: message,
			Code:    http.StatusInternalServerError,
			Status:  "error",
		},
	}
	c.JSON(http.StatusInternalServerError, response)
}

func ValidationError(c *gin.Context, errors interface{}) {
	response := Response{
		Meta: Meta{
			Message: "Validation error",
			Code:    http.StatusUnprocessableEntity,
			Status:  "error",
		},
		Data: errors,
	}
	c.JSON(http.StatusUnprocessableEntity, response)
}

func SuccessWithPagination(c *gin.Context, message string, data interface{}, currentPage, perPage int, total int64) {
	totalPages := (total + int64(perPage) - 1) / int64(perPage)

	response := PaginatedResponse{
		Meta: PaginationMeta{
			Meta: Meta{
				Message: message,
				Code:    http.StatusOK,
				Status:  "success",
			},
			Pagination: Pagination{
				CurrentPage: currentPage,
				PerPage:     perPage,
				Total:       total,
				TotalPages:  totalPages,
			},
		},
		Data: data,
	}
	c.JSON(http.StatusOK, response)
}
