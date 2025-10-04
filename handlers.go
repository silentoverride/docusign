package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/olegfedoseev/image-diff"
	"github.com/silentoverride/docusign/templates/pages"
	"github.com/unidoc/unipdf/v3/extractor"
	"github.com/unidoc/unipdf/v3/model"
)

// ProfileHandler handles the user profile endpoint.
func ProfileHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	db, ok := c.MustGet("db").(DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var user User
	err := db.QueryRow(c.Request.Context(), "SELECT id, email, created_at, updated_at FROM users WHERE id = $1", userID).Scan(&user.ID, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user profile"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// RegisterUserHandler handles the user registration endpoint.
func RegisterUserHandler(c *gin.Context) {
	var userInput RegisterUserInput
	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	params := &argon2Params{
		memory:      128 * 1024,
		iterations:  4,
		parallelism: 2,
		saltLength:  16,
		keyLength:   32,
	}

	hashedPassword, err := hashPassword(userInput.Password, params)
	if err != nil {
		slog.Error("Failed to hash password", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}

	db, ok := c.MustGet("db").(DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var createdUser UserResponse
	err = db.QueryRow(c.Request.Context(), "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, created_at, updated_at", userInput.Email, hashedPassword).Scan(&createdUser.ID, &createdUser.Email, &createdUser.CreatedAt, &createdUser.UpdatedAt)
	if err != nil {
		slog.Error("Failed to create user", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create. User already exists"})
		return
	}

	c.JSON(http.StatusCreated, createdUser)
}

// LoginUserHandler handles the user login endpoint.
func LoginUserHandler(c *gin.Context) {
	var loginDetails LoginUserInput
	if err := c.ShouldBindJSON(&loginDetails); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	db, ok := c.MustGet("db").(DB)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var storedUser User
	err := db.QueryRow(c.Request.Context(), "SELECT id, email, password_hash FROM users WHERE email = $1", loginDetails.Email).Scan(&storedUser.ID, &storedUser.Email, &storedUser.PasswordHash)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		} else {
			slog.Error("Failed to retrieve user", "details", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occurred during login"})
		}
		return
	}

	match, err := verifyPassword(loginDetails.Password, storedUser.PasswordHash)
	if err != nil {
		slog.Error("Failed to verify password", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify password"})
		return
	}

	if !match {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	tokenString, err := generateJWT(storedUser.ID)
	if err != nil {
		slog.Error("Failed to generate token", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": tokenString})
}

// IndexViewHandler handles the index page view.
func IndexViewHandler(c *gin.Context) {
	c.HTML(http.StatusOK, "index", pages.BodyContent("Welcome", "This is the index page."))
}

// ShowContentAPIHandler handles the API endpoint for showing content.
func ShowContentAPIHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello, World!",
	})
}

// HealthCheckAPIHandler handles the API endpoint for health checks.
func HealthCheckAPIHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// sanitizeText removes PII and financial data from the given text.
func sanitizeText(text string) string {
	// Regex for names (simple version, can be improved)
	text = regexp.MustCompile(`(?i)\b[A-Z][a-z]+ [A-Z][a-z]+\b`).ReplaceAllString(text, "[NAME]")
	// Regex for addresses (simple version)
	text = regexp.MustCompile(`\d+\s+([a-zA-Z]+\s+)+[a-zA-Z]+`).ReplaceAllString(text, "[ADDRESS]")
	// Regex for account numbers
	text = regexp.MustCompile(`\b\d{8,16}\b`).ReplaceAllString(text, "[ACCOUNT_NUMBER]")
	// Regex for Social Security Numbers
	text = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`).ReplaceAllString(text, "[SSN]")
	// Regex for email addresses
	text = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`).ReplaceAllString(text, "[EMAIL]")
	// Regex for phone numbers
	text = regexp.MustCompile(`\b(\+\d{1,2}\s)?\(?\d{3}\)?[\s.-]?\d{3}[\s.-]?\d{4}\b`).ReplaceAllString(text, "[PHONE_NUMBER]")
	// Regex for monetary values
	text = regexp.MustCompile(`\$?\d{1,3}(,\d{3})*(\.\d{2})?`).ReplaceAllString(text, "[MONETARY_VALUE]")

	return text
}

// UploadDocumentHandler handles the document upload endpoint.
func UploadDocumentHandler(c *gin.Context) {
	file, err := c.FormFile("document")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read file"})
		return
	}

	// Create temporary directories
	tempDir, err := ioutil.TempDir("", "docusign-")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create temp dir"})
		return
	}
	defer os.RemoveAll(tempDir)

	pdfPath := filepath.Join(tempDir, file.Filename)
	htmlPath := filepath.Join(tempDir, "generated.html")
	pdfImagePath := filepath.Join(tempDir, "pdf.png")
	htmlImagePath := filepath.Join(tempDir, "html.png")

	// Save the uploaded PDF
	if err := c.SaveUploadedFile(file, pdfPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save PDF"})
		return
	}

	// Open the saved PDF for processing
	f, err := os.Open(pdfPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open PDF for processing"})
		return
	}
	defer f.Close()

	pdfReader, err := model.NewPdfReader(f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read PDF"})
		return
	}

	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get number of pages"})
		return
	}

	doc := &PDFDocument{}

	for i := 0; i < numPages; i++ {
		pageNum := i + 1
		page, err := pdfReader.GetPage(pageNum)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to get page %d", pageNum)})
			return
		}

		pageWidth, pageHeight := page.GetPageSize()
		pdfPage := PDFPage{
			Width:  pageWidth,
			Height: pageHeight,
			Texts:  []PDFText{},
			Images: []PDFImage{},
		}

		ex, err := extractor.New(page)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to create extractor for page %d", pageNum)})
			return
		}

		pageText, err := ex.ExtractPageText()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to extract page text from page %d", pageNum)})
			return
		}

		for _, textMark := range pageText.Marks.All() {
			r, g, b, _ := textMark.Color.ToRGB()
			pdfPage.Texts = append(pdfPage.Texts, PDFText{
				Text:     sanitizeText(textMark.Text),
				X:        textMark.BBox.Llx,
				Y:        pageHeight - textMark.BBox.Ury, // Y is from top in HTML
				Font:     textMark.Font.BaseFont(),
				FontSize: textMark.FontSize,
				Color:    fmt.Sprintf("rgb(%d,%d,%d)", r, g, b),
			})
		}
		doc.Pages = append(doc.Pages, pdfPage)
	}

	html := GenerateHTMLFromPDF(doc)

	// Save the generated HTML
	if err := ioutil.WriteFile(htmlPath, []byte(html), 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save HTML"})
		return
	}

	// Take screenshots
	if err := takeScreenshot("file://"+pdfPath, pdfImagePath); err != nil {
		log.Printf("Failed to take PDF screenshot: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to take PDF screenshot"})
		return
	}
	if err := takeScreenshot("file://"+htmlPath, htmlImagePath); err != nil {
		log.Printf("Failed to take HTML screenshot: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to take HTML screenshot"})
		return
	}

	// Compare images
	_, percent, err := diff.CompareFiles(pdfImagePath, htmlImagePath)
	if err != nil {
		log.Printf("Failed to compare images: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to compare images"})
		return
	}

	log.Printf("Image difference: %.2f%%", percent*100)

	// Send fidelity score in a custom header
	c.Header("X-Fidelity-Score", fmt.Sprintf("%f", 1-percent))

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

func takeScreenshot(url, path string) error {
	cmd := exec.Command("node", "e2e/screenshot.mjs", url, path)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// GenerateHTMLFromPDF generates an HTML representation of a PDF document.
func GenerateHTMLFromPDF(doc *PDFDocument) string {
	var html string
	for _, page := range doc.Pages {
		html += fmt.Sprintf("<div style='position: relative; width: %fpx; height: %fpx; border: 1px solid black;'>", page.Width, page.Height)
		for _, text := range page.Texts {
			html += fmt.Sprintf(
				"<div style='position: absolute; left: %fpx; top: %fpx; font-family: %s; font-size: %fpx; color: %s;'>%s</div>",
				text.X, text.Y, text.Font, text.FontSize, text.Color, text.Text,
			)
		}
		html += "</div>"
	}
	return html
}
