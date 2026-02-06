package handler

import (
	"fmt"
	"log"

	"reservation/application/dto"
	"reservation/application/usecase"
	"reservation/infrastructure/http/middleware"
	"reservation/pkg/errors"
	"reservation/pkg/httpresponse"
	"reservation/pkg/validator"

	"github.com/gin-gonic/gin"
)

type CreateReservationHandler struct {
	createReservationUseCase *usecase.CreateReservationUseCase
}

func NewCreateReservationHandler(
	createReservationUseCase *usecase.CreateReservationUseCase,
) *CreateReservationHandler {
	return &CreateReservationHandler{
		createReservationUseCase: createReservationUseCase,
	}
}

func (h *CreateReservationHandler) CreateReservation(c *gin.Context) {
	var req dto.CreateReservationRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Error(c, errors.New(errors.ValidationFailed, "invalid request body"))
		return
	}

	if err := validator.ValidateStruct(&req); err != nil {
		httpresponse.Error(c, err.(*errors.AppError))
		return
	}

	auth, exists := middleware.GetUserFromContext(c)
	if !exists {
		httpresponse.Error(c, errors.New(errors.Unauthorized, "user not authenticated"))
		return
	}

	response, err := h.createReservationUseCase.Execute(c.Request.Context(), auth, &req)
	if err != nil {
		appErr, ok := err.(*errors.AppError)
		if ok {
			log.Printf("AppError: %s", appErr.Error())
			httpresponse.Error(c, appErr)
		} else {
			log.Printf("Non-AppError: %s (type: %T)", err.Error(), err)
			c.JSON(500, gin.H{"error": err.Error(), "type": fmt.Sprintf("%T", err)})
		}
		return
	}

	httpresponse.Created(c, response)
}
