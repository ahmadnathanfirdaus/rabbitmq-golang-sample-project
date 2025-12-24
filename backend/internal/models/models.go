package models

import (
	"time"
)

// Transaction represents a financial transaction record
type Transaction struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	TransactionDate time.Time `gorm:"not null;index" json:"transaction_date"`
	Amount          float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
	Description     string    `gorm:"type:text" json:"description"`
	Category        string    `gorm:"type:varchar(50);not null;index" json:"category"`
	Status          string    `gorm:"type:varchar(20);not null;index" json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

// ExportJob represents a PDF export job
type ExportJob struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	Status    string    `gorm:"type:varchar(20);not null;default:'PENDING'" json:"status"`
	FileURL   *string   `gorm:"type:varchar(255)" json:"file_url"`
	Message   *string   `gorm:"type:text" json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Job statuses
const (
	StatusPending    = "PENDING"
	StatusProcessing = "PROCESSING"
	StatusCompleted  = "COMPLETED"
	StatusFailed     = "FAILED"
)

// Transaction categories
var Categories = []string{
	"Salary",
	"Food",
	"Transport",
	"Shopping",
	"Bills",
	"Entertainment",
	"Healthcare",
	"Education",
	"Investment",
	"Other",
}

// Transaction statuses
var TransactionStatuses = []string{
	"Completed",
	"Pending",
	"Failed",
}
