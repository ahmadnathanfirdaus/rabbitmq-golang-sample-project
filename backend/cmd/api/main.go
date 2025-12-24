package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"pdf-generator/internal/config"
	"pdf-generator/internal/database"
	"pdf-generator/internal/models"
	"pdf-generator/internal/queue"
)

var (
	cfg      *config.Config
	rabbitMQ *queue.RabbitMQ
)

func main() {
	log.Println("=== PDF Generator API Server ===")

	// Load configuration
	cfg = config.Load()

	// Connect to database
	_, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Connect to RabbitMQ
	rabbitMQ, err = queue.NewRabbitMQ(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitMQ.Close()

	// Setup Gin router
	r := gin.Default()

	// CORS configuration
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API Routes
	api := r.Group("/api")
	{
		api.GET("/health", healthCheck)
		api.GET("/jobs", getJobs)
		api.GET("/jobs/:id", getJob)
		api.POST("/jobs", createJob)
		api.GET("/stats", getStats)
	}

	// Static file serving for uploads
	r.Static("/uploads", cfg.UploadPath)

	// Start server
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "pdf-generator-api",
		"time":    time.Now().Format(time.RFC3339),
	})
}

func getJobs(c *gin.Context) {
	var jobs []models.ExportJob
	result := database.DB.Order("created_at DESC").Limit(50).Find(&jobs)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs":  jobs,
		"count": len(jobs),
	})
}

func getJob(c *gin.Context) {
	id := c.Param("id")

	var job models.ExportJob
	result := database.DB.First(&job, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	c.JSON(http.StatusOK, job)
}

func createJob(c *gin.Context) {
	// Create new job
	jobID := uuid.New().String()
	job := models.ExportJob{
		ID:        jobID,
		Status:    models.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result := database.DB.Create(&job)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	// Publish to RabbitMQ
	err := rabbitMQ.Publish(jobID)
	if err != nil {
		// Update job status to failed
		database.DB.Model(&job).Updates(map[string]interface{}{
			"status":  models.StatusFailed,
			"message": "Failed to queue job: " + err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to queue job"})
		return
	}

	log.Printf("Job created and queued: %s", jobID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Job created successfully",
		"job":     job,
	})
}

func getStats(c *gin.Context) {
	var transactionCount int64
	var jobCount int64

	database.DB.Model(&models.Transaction{}).Count(&transactionCount)
	database.DB.Model(&models.ExportJob{}).Count(&jobCount)

	c.JSON(http.StatusOK, gin.H{
		"transactions": transactionCount,
		"jobs":         jobCount,
	})
}
