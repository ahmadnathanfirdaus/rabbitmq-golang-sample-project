package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pdf-generator/internal/config"
	"pdf-generator/internal/database"
	"pdf-generator/internal/models"
	"pdf-generator/internal/pdf"
	"pdf-generator/internal/queue"
)

func main() {
	log.Println("=== PDF Generator Worker ===")

	// Load configuration
	cfg := config.Load()

	// Connect to database
	_, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Migrations are handled by the API service
	log.Println("Waiting for database migrations to be applied by API...")

	// Ensure upload directory exists
	if err := os.MkdirAll(cfg.UploadPath, 0755); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}

	// Connect to RabbitMQ
	rabbitMQ, err := queue.NewRabbitMQ(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitMQ.Close()

	// Create PDF generator
	pdfGen := pdf.NewGenerator(cfg.UploadPath)

	// Start consuming messages
	msgs, err := rabbitMQ.Consume()
	if err != nil {
		log.Fatalf("Failed to start consuming: %v", err)
	}

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("Worker is ready. Waiting for messages...")

	go func() {
		for msg := range msgs {
			jobID := string(msg.Body)
			log.Printf("Received job: %s", jobID)

			err := processJob(jobID, pdfGen)
			if err != nil {
				log.Printf("Failed to process job %s: %v", jobID, err)
				msg.Nack(false, false) // Don't requeue
			} else {
				log.Printf("Job completed: %s", jobID)
				msg.Ack(false)
			}
		}
	}()

	<-sigChan
	log.Println("Shutting down worker...")
}

func processJob(jobID string, pdfGen *pdf.Generator) error {
	startTime := time.Now()

	// Update status to PROCESSING
	result := database.DB.Model(&models.ExportJob{}).
		Where("id = ?", jobID).
		Updates(map[string]interface{}{
			"status":     models.StatusProcessing,
			"updated_at": time.Now(),
		})
	if result.Error != nil {
		return result.Error
	}

	// Fetch transactions (simulating heavy query)
	log.Printf("Fetching transactions for job %s...", jobID)

	var transactions []models.Transaction
	result = database.DB.
		Order("transaction_date DESC").
		Limit(10000). // Limit to 10k for PDF performance
		Find(&transactions)

	if result.Error != nil {
		updateJobFailed(jobID, result.Error.Error())
		return result.Error
	}

	log.Printf("Fetched %d transactions in %s", len(transactions), time.Since(startTime))

	// Generate PDF
	log.Printf("Generating PDF for job %s...", jobID)
	pdfStartTime := time.Now()

	filename, err := pdfGen.GenerateTransactionReport(jobID, transactions)
	if err != nil {
		updateJobFailed(jobID, err.Error())
		return err
	}

	log.Printf("PDF generated in %s: %s", time.Since(pdfStartTime), filename)

	// Update job status to COMPLETED
	fileURL := "/uploads/" + filename
	result = database.DB.Model(&models.ExportJob{}).
		Where("id = ?", jobID).
		Updates(map[string]interface{}{
			"status":     models.StatusCompleted,
			"file_url":   fileURL,
			"updated_at": time.Now(),
		})

	if result.Error != nil {
		return result.Error
	}

	log.Printf("Job %s completed in %s", jobID, time.Since(startTime))
	return nil
}

func updateJobFailed(jobID string, message string) {
	database.DB.Model(&models.ExportJob{}).
		Where("id = ?", jobID).
		Updates(map[string]interface{}{
			"status":     models.StatusFailed,
			"message":    message,
			"updated_at": time.Now(),
		})
}
