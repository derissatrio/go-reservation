package httpresponse

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Status *StatusInfo `json:"status,omitempty"`
	Data   interface{} `json:"data,omitempty"`
}

type StatusInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorInfo struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

func Success(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, Response{
		Status: &StatusInfo{
			Code:    "RESV0200",
			Message: "success",
		},
		Data: data,
	})
}

func Created(c *gin.Context, data interface{}) {
	Success(c, http.StatusCreated, data)
}

func OK(c *gin.Context, data interface{}) {
	Success(c, http.StatusOK, data)
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

func Paginated(c *gin.Context, data interface{}, page, perPage, total int) {
	totalPages := (total + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}

	c.JSON(http.StatusOK, Response{
		Status: &StatusInfo{
			Code:    "RESV0200",
			Message: "success",
		},
		Data: data,
	})
}
