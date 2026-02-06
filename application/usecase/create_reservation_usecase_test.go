package usecase

import (
	"context"
	"testing"

	"reservation/application/dto"
	"reservation/domain/entity"
	"reservation/domain/repository/mocks"
	"reservation/domain/service"
	"reservation/domain/valueobject"
	apperrors "reservation/pkg/errors"
	"reservation/test/testdata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/mock"
)

func TestCreateReservationUseCase_Execute_ValidationErrors(t *testing.T) {
	auth := testdata.AuthenticatedUser()

	tests := []struct {
		name       string
		request    *dto.CreateReservationRequest
		auth       valueobject.AuthenticatedUser
		wantError  bool
		errorCheck func(t *testing.T, err error)
	}{
		{
			name: "invalid - invalid date format",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "invalid-date",
				ReservationTime: "10:00",
			},
			auth:      auth,
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "invalid - invalid time format",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "invalid-time",
			},
			auth:      auth,
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "invalid - date in past",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2020-01-01",
				ReservationTime: "10:00",
			},
			auth:      auth,
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create usecase with nil dependencies - validation happens before dependency calls
			useCase := &CreateReservationUseCase{
				reservationRepo:   nil,
				resourceTypeRepo:  nil,
				reservationPolicy: service.NewReservationPolicy(),
				mapper:            nil,
			}

			// Execute
			response, err := useCase.Execute(context.Background(), tt.auth, tt.request)

			// Assertions
			require.Error(t, err)
			tt.errorCheck(t, err)
			assert.Nil(t, response)
		})
	}
}

func TestCreateReservationUseCase_Execute_ResourceTypeErrors(t *testing.T) {
	auth := testdata.AuthenticatedUser()
	ctx := context.Background()

	tests := []struct {
		name       string
		request    *dto.CreateReservationRequest
		auth       valueobject.AuthenticatedUser
		setupMocks func(*mocks.ResourceTypeRepositoryMock)
		wantError  bool
		errorCheck func(t *testing.T, err error)
	}{
		{
			name: "error - resource type not found",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  999,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 999).Return(nil, apperrors.ResourceTypeNotFound.Err())
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "error - repository database error",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(nil, apperrors.DatabaseError.Err())
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			rtRepo := mocks.NewResourceTypeRepositoryMock(t)
			tt.setupMocks(rtRepo)

			// Create usecase
			useCase := &CreateReservationUseCase{
				reservationRepo:   nil,
				resourceTypeRepo:  rtRepo,
				reservationPolicy: service.NewReservationPolicy(),
				mapper:            nil,
			}

			// Execute
			response, err := useCase.Execute(ctx, tt.auth, tt.request)

			// Assertions
			require.Error(t, err)
			tt.errorCheck(t, err)
			assert.Nil(t, response)
		})
	}
}

func TestCreateReservationUseCase_Execute_BusinessHoursErrors(t *testing.T) {
	auth := testdata.AuthenticatedUser()
	ctx := context.Background()
	resourceType := testdata.ResourceType()

	tests := []struct {
		name       string
		request    *dto.CreateReservationRequest
		auth       valueobject.AuthenticatedUser
		setupMocks func(*mocks.ResourceTypeRepositoryMock)
		wantError  bool
		errorCheck func(t *testing.T, err error)
	}{
		{
			name: "error - before business hours",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "08:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "error - after business hours",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "18:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "error - at closing time",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "17:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			rtRepo := mocks.NewResourceTypeRepositoryMock(t)
			tt.setupMocks(rtRepo)

			// Create usecase
			useCase := &CreateReservationUseCase{
				reservationRepo:   nil,
				resourceTypeRepo:  rtRepo,
				reservationPolicy: service.NewReservationPolicy(),
				mapper:            nil,
			}

			// Execute
			response, err := useCase.Execute(ctx, tt.auth, tt.request)

			// Assertions
			require.Error(t, err)
			tt.errorCheck(t, err)
			assert.Nil(t, response)
		})
	}
}

func TestCreateReservationUseCase_Execute_AvailabilityErrors(t *testing.T) {
	auth := testdata.AuthenticatedUser()
	ctx := context.Background()
	resourceType := testdata.ResourceType()

	tests := []struct {
		name       string
		request    *dto.CreateReservationRequest
		auth       valueobject.AuthenticatedUser
		setupMocks func(*mocks.ResourceTypeRepositoryMock, *mocks.ReservationRepositoryMock)
		wantError  bool
		errorCheck func(t *testing.T, err error)
	}{
		{
			name: "error - slot not available",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock, rRepo *mocks.ReservationRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
				rRepo.EXPECT().CheckAvailability(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1, mock.AnythingOfType("valueobject.ReservationDate"), mock.AnythingOfType("valueobject.ReservationTime")).
					Return(false, nil)
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "error - check availability database error",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock, rRepo *mocks.ReservationRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
				rRepo.EXPECT().CheckAvailability(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1, mock.AnythingOfType("valueobject.ReservationDate"), mock.AnythingOfType("valueobject.ReservationTime")).
					Return(false, apperrors.DatabaseError.Err())
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			rtRepo := mocks.NewResourceTypeRepositoryMock(t)
			rRepo := mocks.NewReservationRepositoryMock(t)
			tt.setupMocks(rtRepo, rRepo)

			// Create usecase
			useCase := &CreateReservationUseCase{
				reservationRepo:   rRepo,
				resourceTypeRepo:  rtRepo,
				reservationPolicy: service.NewReservationPolicy(),
				mapper:            nil,
			}

			// Execute
			response, err := useCase.Execute(ctx, tt.auth, tt.request)

			// Assertions
			require.Error(t, err)
			tt.errorCheck(t, err)
			assert.Nil(t, response)
		})
	}
}

func TestCreateReservationUseCase_Execute_CreateErrors(t *testing.T) {
	auth := testdata.AuthenticatedUser()
	ctx := context.Background()
	resourceType := testdata.ResourceType()

	tests := []struct {
		name       string
		request    *dto.CreateReservationRequest
		auth       valueobject.AuthenticatedUser
		setupMocks func(*mocks.ResourceTypeRepositoryMock, *mocks.ReservationRepositoryMock)
		wantError  bool
		errorCheck func(t *testing.T, err error)
	}{
		{
			name: "error - repository create error",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
				CustomerNotes:    "Test notes",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock, rRepo *mocks.ReservationRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
				rRepo.EXPECT().CheckAvailability(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1, mock.AnythingOfType("valueobject.ReservationDate"), mock.AnythingOfType("valueobject.ReservationTime")).
					Return(true, nil)
				rRepo.EXPECT().Create(mock.MatchedBy(func(ctx context.Context) bool { return true }), mock.MatchedBy(func(r *entity.Reservation) bool {
					return r != nil
				})).Return(apperrors.DatabaseError.Err())
			},
			wantError: true,
			errorCheck: func(t *testing.T, err error) {
				assert.Error(t, err)
				// Should be wrapped with DatabaseError code
				assert.True(t, apperrors.Is(err, apperrors.DatabaseError))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			rtRepo := mocks.NewResourceTypeRepositoryMock(t)
			rRepo := mocks.NewReservationRepositoryMock(t)
			tt.setupMocks(rtRepo, rRepo)

			// Create usecase
			useCase := &CreateReservationUseCase{
				reservationRepo:   rRepo,
				resourceTypeRepo:  rtRepo,
				reservationPolicy: service.NewReservationPolicy(),
				mapper:            nil,
			}

			// Execute
			response, err := useCase.Execute(ctx, tt.auth, tt.request)

			// Assertions
			require.Error(t, err)
			tt.errorCheck(t, err)
			assert.Nil(t, response)
		})
	}
}

func TestCreateReservationUseCase_Execute_Success(t *testing.T) {
	auth := testdata.AuthenticatedUser()
	ctx := context.Background()
	resourceType := testdata.ResourceType()

	tests := []struct {
		name       string
		request    *dto.CreateReservationRequest
		auth       valueobject.AuthenticatedUser
		setupMocks func(*mocks.ResourceTypeRepositoryMock, *mocks.ReservationRepositoryMock)
		assertions func(t *testing.T, response *dto.ReservationResponse, err error)
	}{
		{
			name: "success - valid reservation",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
				CustomerNotes:    "Test notes",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock, rRepo *mocks.ReservationRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
				rRepo.EXPECT().CheckAvailability(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1, mock.AnythingOfType("valueobject.ReservationDate"), mock.AnythingOfType("valueobject.ReservationTime")).
					Return(true, nil)
				rRepo.EXPECT().Create(mock.MatchedBy(func(ctx context.Context) bool { return true }), mock.MatchedBy(func(r *entity.Reservation) bool {
					return r != nil
				})).Return(nil)
			},
			assertions: func(t *testing.T, response *dto.ReservationResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.NotEmpty(t, response.ID)
				assert.Equal(t, "pending", response.Status)
				assert.Equal(t, "Test notes", response.CustomerNotes)
			},
		},
		{
			name: "success - reservation without notes",
			request: &dto.CreateReservationRequest{
				ResourceTypeID:  1,
				ReservationDate: "2026-12-25",
				ReservationTime: "10:00",
			},
			auth: auth,
			setupMocks: func(rtRepo *mocks.ResourceTypeRepositoryMock, rRepo *mocks.ReservationRepositoryMock) {
				rtRepo.EXPECT().GetActiveByID(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1).Return(resourceType, nil)
				rRepo.EXPECT().CheckAvailability(mock.MatchedBy(func(ctx context.Context) bool { return true }), 1, mock.AnythingOfType("valueobject.ReservationDate"), mock.AnythingOfType("valueobject.ReservationTime")).
					Return(true, nil)
				rRepo.EXPECT().Create(mock.MatchedBy(func(ctx context.Context) bool { return true }), mock.MatchedBy(func(r *entity.Reservation) bool {
					return r != nil
				})).Return(nil)
			},
			assertions: func(t *testing.T, response *dto.ReservationResponse, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.NotEmpty(t, response.ID)
				assert.Equal(t, "pending", response.Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			rtRepo := mocks.NewResourceTypeRepositoryMock(t)
			rRepo := mocks.NewReservationRepositoryMock(t)
			tt.setupMocks(rtRepo, rRepo)

			// Create usecase
			useCase := &CreateReservationUseCase{
				reservationRepo:   rRepo,
				resourceTypeRepo:  rtRepo,
				reservationPolicy: service.NewReservationPolicy(),
				mapper:            nil,
			}

			// Execute
			response, err := useCase.Execute(ctx, tt.auth, tt.request)

			// Assertions
			tt.assertions(t, response, err)
		})
	}
}
