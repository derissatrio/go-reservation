package httpresponse

import (
	"net/http"
	"strconv"

	"reservation/pkg/errors"
	"github.com/gin-gonic/gin"
)

func Error(c *gin.Context, appErr *errors.AppError) {
	language, _ := c.Get("language")
	if language == nil {
		language = "en"
	}

	bundle := errors.GetBundle()
	localizedMessage := ""
	if bundle != nil {
		localizedMessage = bundle.LocalizeError(language.(string), appErr)
	} else {
		localizedMessage = appErr.Error()
	}

	statusCode := getStatusCode(appErr.Code)

	c.JSON(statusCode, Response{
		Status: &StatusInfo{
			Code:    string(appErr.Code),
			Message: localizedMessage,
		},
		Data: appErr.Details,
	})
}

func ErrorWithStatusCode(c *gin.Context, statusCode int, appErr *errors.AppError) {
	language, _ := c.Get("language")
	if language == nil {
		language = "en"
	}

	bundle := errors.GetBundle()
	localizedMessage := ""
	if bundle != nil {
		localizedMessage = bundle.LocalizeError(language.(string), appErr)
	} else {
		localizedMessage = appErr.Error()
	}

	c.JSON(statusCode, Response{
		Status: &StatusInfo{
			Code:    string(appErr.Code),
			Message: localizedMessage,
		},
		Data: appErr.Details,
	})
}

func getStatusCode(code errors.ErrorCode) int {
	codeStr := string(code)
	if len(codeStr) >= 4 {
		num, err := strconv.Atoi(codeStr[len(codeStr)-3:])
		if err == nil && num >= 400 && num <= 599 {
			return num
		}
	}
	return http.StatusInternalServerError
}
