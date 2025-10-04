package main

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/silentoverride/docusign/templates/pages"
)

// CreateDocumentTemplateHandler handles the creation of a new document template.
func CreateDocumentTemplateHandler(c *gin.Context) {
	var newTemplate CreateDocumentTemplateInput
	if err := c.ShouldBindJSON(&newTemplate); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	var createdTemplate DocumentTemplate
	err := db.QueryRow(c.Request.Context(),
		`INSERT INTO document_templates (user_id, name, html, fidelity)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, name, html, fidelity, created_at, updated_at`,
		userID, newTemplate.Name, newTemplate.HTML, newTemplate.Fidelity,
	).Scan(
		&createdTemplate.ID, &createdTemplate.UserID, &createdTemplate.Name,
		&createdTemplate.HTML, &createdTemplate.Fidelity, &createdTemplate.CreatedAt,
		&createdTemplate.UpdatedAt,
	)

	if err != nil {
		slog.Error("Failed to create document template", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create document template"})
		return
	}

	c.JSON(http.StatusCreated, createdTemplate)
}

// TemplatesViewHandler renders the templates page, displaying a list of document templates.
func TemplatesViewHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		// For a view, redirecting to login is more user-friendly
		c.Redirect(http.StatusFound, "/")
		return
	}

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		slog.Error("database connection not available")
		c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "database connection not available"})
		return
	}

	rows, err := db.Query(c.Request.Context(), "SELECT id, name, fidelity, updated_at FROM document_templates WHERE user_id = $1 ORDER BY updated_at DESC", userID)
	if err != nil {
		slog.Error("failed to retrieve templates", "details", err)
		c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Failed to retrieve templates"})
		return
	}
	defer rows.Close()

	var templates []pages.DocumentTemplate
	for rows.Next() {
		var t pages.DocumentTemplate
		if err := rows.Scan(&t.ID, &t.Name, &t.Fidelity, &t.UpdatedAt); err != nil {
			slog.Error("failed to scan template", "details", err)
			c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Failed to process templates"})
			return
		}
		templates = append(templates, t)
	}

	if err = rows.Err(); err != nil {
		slog.Error("error iterating over templates", "details", err)
		c.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Failed to retrieve templates"})
		return
	}

	c.HTML(http.StatusOK, "", pages.Templates(templates))
}

// GetTemplatesHandler handles the retrieval of all document templates for a user.
func GetTemplatesHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	rows, err := db.Query(c.Request.Context(), "SELECT id, name, fidelity, updated_at FROM document_templates WHERE user_id = $1 ORDER BY updated_at DESC", userID)
	if err != nil {
		slog.Error("Failed to get templates", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve templates"})
		return
	}
	defer rows.Close()

	var templates []DocumentTemplate
	for rows.Next() {
		var t DocumentTemplate
		if err := rows.Scan(&t.ID, &t.Name, &t.Fidelity, &t.UpdatedAt); err != nil {
			slog.Error("Failed to scan template", "details", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process templates"})
			return
		}
		templates = append(templates, t)
	}

	if err = rows.Err(); err != nil {
		slog.Error("Error iterating templates", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve templates"})
		return
	}

	c.JSON(http.StatusOK, templates)
}

// DeleteTemplateHandler handles the deletion of a document template.
func DeleteTemplateHandler(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	templateID := c.Param("id")

	db, ok := c.MustGet("db").(*pgxpool.Pool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "database connection not available"})
		return
	}

	result, err := db.Exec(c.Request.Context(), "DELETE FROM document_templates WHERE id = $1 AND user_id = $2", templateID, userID)
	if err != nil {
		slog.Error("Failed to delete template", "details", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete template"})
		return
	}

	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found or you don't have permission to delete it"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}