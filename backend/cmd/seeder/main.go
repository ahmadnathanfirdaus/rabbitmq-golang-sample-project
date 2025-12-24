package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"pdf-generator/internal/config"
	"pdf-generator/internal/database"
	"pdf-generator/internal/models"
)

const (
	TotalRecords = 1000000 // 1 million transactions
	BatchSize    = 1000    // Insert 1000 records at a time
)

func main() {
	log.Println("=== Transaction Data Seeder ===")
	log.Printf("Target: %d records with batch size of %d", TotalRecords, BatchSize)

	// Load configuration
	cfg := config.Load()

	// Connect to database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Check if data already exists
	var count int64
	db.Model(&models.Transaction{}).Count(&count)
	if count > 0 {
		log.Printf("Database already has %d transactions. Skipping seeding.", count)
		log.Println("To re-seed, truncate the transactions table first.")
		return
	}

	// Seed data
	startTime := time.Now()
	seed := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(seed)

	totalBatches := TotalRecords / BatchSize
	for batch := 0; batch < totalBatches; batch++ {
		transactions := generateBatch(rng, BatchSize)

		result := db.CreateInBatches(transactions, BatchSize)
		if result.Error != nil {
			log.Fatalf("Failed to insert batch %d: %v", batch+1, result.Error)
		}

		if (batch+1)%10 == 0 {
			progress := float64(batch+1) / float64(totalBatches) * 100
			log.Printf("Progress: %.1f%% (%d/%d batches)", progress, batch+1, totalBatches)
		}
	}

	elapsed := time.Since(startTime)
	log.Println("=== Seeding Completed ===")
	log.Printf("Total records inserted: %d", TotalRecords)
	log.Printf("Time elapsed: %s", elapsed)
	log.Printf("Speed: %.0f records/second", float64(TotalRecords)/elapsed.Seconds())
}

func generateBatch(rng *rand.Rand, size int) []models.Transaction {
	transactions := make([]models.Transaction, size)
	now := time.Now()

	descriptions := []string{
		"Monthly salary payment",
		"Grocery shopping at supermarket",
		"Restaurant dinner",
		"Gas station fuel",
		"Online shopping purchase",
		"Electricity bill payment",
		"Water utility bill",
		"Internet subscription",
		"Mobile phone credit",
		"Movie theater tickets",
		"Gym membership fee",
		"Doctor consultation",
		"Pharmacy medicines",
		"Book purchase",
		"Online course subscription",
		"Coffee shop",
		"Food delivery order",
		"Taxi/ride-hailing",
		"Parking fee",
		"Insurance premium",
		"Investment deposit",
		"Loan repayment",
		"Gift purchase",
		"Home maintenance",
		"Clothing purchase",
	}

	for i := 0; i < size; i++ {
		// Random date within the last year
		daysAgo := rng.Intn(365)
		transactionDate := now.AddDate(0, 0, -daysAgo)

		// Random amount between Rp 10,000 and Rp 50,000,000
		amount := float64(rng.Intn(49990000)+10000) / 100

		// Random category
		category := models.Categories[rng.Intn(len(models.Categories))]

		// Random description from list
		description := descriptions[rng.Intn(len(descriptions))]
		// Add some variation
		if rng.Float32() > 0.7 {
			description = fmt.Sprintf("%s - Ref #%d", description, rng.Intn(100000))
		}

		// Random status (90% completed, 7% pending, 3% failed)
		var status string
		statusRand := rng.Float32()
		if statusRand < 0.90 {
			status = "Completed"
		} else if statusRand < 0.97 {
			status = "Pending"
		} else {
			status = "Failed"
		}

		transactions[i] = models.Transaction{
			TransactionDate: transactionDate,
			Amount:          amount,
			Description:     description,
			Category:        category,
			Status:          status,
			CreatedAt:       transactionDate,
		}
	}

	return transactions
}
