package pdf

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/jung-kurt/gofpdf"

	"pdf-generator/internal/models"
)

type Generator struct {
	uploadPath string
}

func NewGenerator(uploadPath string) *Generator {
	return &Generator{uploadPath: uploadPath}
}

func (g *Generator) GenerateTransactionReport(jobID string, transactions []models.Transaction) (string, error) {
	pdf := gofpdf.New("L", "mm", "A4", "") // Landscape for wider tables
	pdf.SetFont("Arial", "", 10)

	// Add header page
	pdf.AddPage()
	g.addHeader(pdf, len(transactions))

	// Table headers
	headers := []string{"No", "Date", "Category", "Description", "Amount", "Status"}
	widths := []float64{15, 30, 35, 90, 35, 25}

	// Add table header
	g.addTableHeader(pdf, headers, widths)

	// Add transaction rows
	for i, tx := range transactions {
		// Check if we need a new page
		if pdf.GetY() > 180 {
			pdf.AddPage()
			g.addTableHeader(pdf, headers, widths)
		}

		g.addTableRow(pdf, i+1, tx, widths)
	}

	// Add summary
	g.addSummary(pdf, transactions)

	// Save file
	filename := fmt.Sprintf("%s.pdf", jobID)
	filePath := filepath.Join(g.uploadPath, filename)

	err := pdf.OutputFileAndClose(filePath)
	if err != nil {
		return "", err
	}

	return filename, nil
}

func (g *Generator) addHeader(pdf *gofpdf.Fpdf, totalRecords int) {
	pdf.SetFont("Arial", "B", 20)
	pdf.CellFormat(0, 15, "Annual Transaction Report", "", 1, "C", false, 0, "")

	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("Generated on: %s", time.Now().Format("02 January 2006 15:04:05")), "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 8, fmt.Sprintf("Total Transactions: %d", totalRecords), "", 1, "C", false, 0, "")
	pdf.Ln(10)
}

func (g *Generator) addTableHeader(pdf *gofpdf.Fpdf, headers []string, widths []float64) {
	pdf.SetFont("Arial", "B", 9)
	pdf.SetFillColor(66, 133, 244) // Blue header
	pdf.SetTextColor(255, 255, 255)

	for i, header := range headers {
		pdf.CellFormat(widths[i], 8, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetTextColor(0, 0, 0)
}

func (g *Generator) addTableRow(pdf *gofpdf.Fpdf, rowNum int, tx models.Transaction, widths []float64) {
	pdf.SetFont("Arial", "", 8)

	// Alternate row colors
	if rowNum%2 == 0 {
		pdf.SetFillColor(245, 245, 245)
	} else {
		pdf.SetFillColor(255, 255, 255)
	}

	// Truncate description if too long
	desc := tx.Description
	if len(desc) > 50 {
		desc = desc[:47] + "..."
	}

	// Format amount with currency
	amount := formatCurrency(tx.Amount)

	// Status color
	statusColor := map[string][3]int{
		"Completed": {34, 139, 34}, // Green
		"Pending":   {255, 165, 0}, // Orange
		"Failed":    {220, 20, 60}, // Red
	}

	pdf.CellFormat(widths[0], 7, fmt.Sprintf("%d", rowNum), "1", 0, "C", true, 0, "")
	pdf.CellFormat(widths[1], 7, tx.TransactionDate.Format("02/01/2006"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(widths[2], 7, tx.Category, "1", 0, "L", true, 0, "")
	pdf.CellFormat(widths[3], 7, desc, "1", 0, "L", true, 0, "")
	pdf.CellFormat(widths[4], 7, amount, "1", 0, "R", true, 0, "")

	// Set status color
	if colors, ok := statusColor[tx.Status]; ok {
		pdf.SetTextColor(colors[0], colors[1], colors[2])
	}
	pdf.CellFormat(widths[5], 7, tx.Status, "1", 0, "C", true, 0, "")
	pdf.SetTextColor(0, 0, 0)

	pdf.Ln(-1)
}

func (g *Generator) addSummary(pdf *gofpdf.Fpdf, transactions []models.Transaction) {
	// Calculate totals
	var totalAmount float64
	categoryTotals := make(map[string]float64)
	statusCounts := make(map[string]int)

	for _, tx := range transactions {
		totalAmount += tx.Amount
		categoryTotals[tx.Category] += tx.Amount
		statusCounts[tx.Status]++
	}

	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(0, 12, "Summary", "", 1, "C", false, 0, "")
	pdf.Ln(5)

	// Total amount
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(0, 8, fmt.Sprintf("Total Amount: %s", formatCurrency(totalAmount)), "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// By category
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "By Category:", "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	for category, amount := range categoryTotals {
		pdf.CellFormat(0, 6, fmt.Sprintf("  - %s: %s", category, formatCurrency(amount)), "", 1, "L", false, 0, "")
	}
	pdf.Ln(5)

	// By status
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(0, 8, "By Status:", "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 10)
	for status, count := range statusCounts {
		pdf.CellFormat(0, 6, fmt.Sprintf("  - %s: %d transactions", status, count), "", 1, "L", false, 0, "")
	}
}

func formatCurrency(amount float64) string {
	// Format with 2 decimal places first
	s := fmt.Sprintf("%.2f", amount)

	// Split into integer and fractional parts
	parts := []rune(s)
	n := len(parts)

	// Get the position of the decimal point
	decimalPos := n - 3

	// Result buffer
	var res []rune

	// Add "Rp " prefix
	res = append(res, []rune("Rp ")...)

	// Process integer part from left to right
	integerPart := parts[:decimalPos]
	numDigits := len(integerPart)

	for i, digit := range integerPart {
		if i > 0 && (numDigits-i)%3 == 0 {
			res = append(res, ',')
		}
		res = append(res, digit)
	}

	// Append fractional part
	res = append(res, parts[decimalPos:]...)

	return string(res)
}
