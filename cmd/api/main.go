package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"

	"reservation/application/usecase"
	"reservation/infrastructure/http/handler"
	"reservation/infrastructure/http/middleware"
	"reservation/infrastructure/persistence/postgresql"
	"reservation/pkg/errors"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Initialize logger
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	// Initialize error bundle
	if err := errors.InitBundle(); err != nil {
		log.Fatal("Failed to initialize error bundle:", err)
	}

	// Database connection
	db, err := postgresql.NewConnection(
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	reservationRepo := postgresql.NewReservationRepositoryPG(db)
	resourceTypeRepo := postgresql.NewResourceTypeRepositoryPG(db)

	createReservationUseCase := usecase.NewCreateReservationUseCase(
		reservationRepo,
		resourceTypeRepo,
	)

	// Initialize HTTP handlers
	reservationHandler := handler.NewCreateReservationHandler(createReservationUseCase)

	// Setup Gin router
	router := gin.Default()
	router.Use(middleware.ExtractUserContext())

	v1 := router.Group("/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		v1.POST("/reservations", reservationHandler.CreateReservation)
	}

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info().Msgf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
