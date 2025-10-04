package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	gowebly "github.com/gowebly/helpers"
)

// TemplRender implements the render.Render interface.
type TemplRender struct {
	Code int
	Data templ.Component
}

// Render implements the render.Render interface.
func (t TemplRender) Render(w http.ResponseWriter) error {
	t.WriteContentType(w)
	w.WriteHeader(t.Code)
	if t.Data != nil {
		return t.Data.Render(context.Background(), w)
	}
	return nil
}

// WriteContentType implements the render.Render interface.
func (t TemplRender) WriteContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
}

// Instance implements the render.Render interface.
func (t *TemplRender) Instance(name string, data interface{}) render.Render {
	if templData, ok := data.(templ.Component); ok {
		return &TemplRender{
			Code: http.StatusOK,
			Data: templData,
		}
	}
	return nil
}

// runServer runs a new HTTP server with the loaded environment variables.
func runServer(db DB) *http.Server {
	// Validate environment variables.
	port, err := strconv.Atoi(gowebly.Getenv("BACKEND_PORT", "7000"))
	if err != nil {
		slog.Error("invalid port", "details", err.Error())
		os.Exit(1)
	}

	// Create a new Fiber server.
	router := gin.Default()

	// Add the database connection to the context.
	router.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// Define HTML renderer for template engine.
	router.HTMLRender = &TemplRender{}

	// Handle static files.
	router.Static("/static", "./static")

	// Handle index page view.
	router.GET("/", IndexViewHandler)
	router.GET("/profiles", ProfilesViewHandler)
	router.GET("/templates", TemplatesViewHandler)

	// Handle API endpoints.
	router.GET("/api/hello-world", ShowContentAPIHandler)

	// API group with authentication middleware.
	api := router.Group("/api")
	{
		api.GET("/health", HealthCheckAPIHandler)

		// Profile management endpoints.
		profiles := api.Group("/profiles")
		{
			profiles.POST("", CreateProfileHandler)
			profiles.GET("", GetProfilesHandler)
			profiles.GET("/:id", GetProfileHandler)
			profiles.PUT("/:id", UpdateProfileHandler)
			profiles.DELETE("/:id", DeleteProfileHandler)
		}
	}

	// Authenticated API group
	authAPI := router.Group("/api")
	authAPI.Use(authMiddleware())
	{
		authAPI.GET("/profile", ProfileHandler)
		authAPI.POST("/documents", UploadDocumentHandler)
		authAPI.POST("/templates", CreateDocumentTemplateHandler)
		authAPI.GET("/templates", GetTemplatesHandler)
		authAPI.DELETE("/templates/:id", DeleteTemplateHandler)
	}

	// Handle authentication endpoints.
	api.POST("/register", RegisterUserHandler)
	api.POST("/login", LoginUserHandler)

	// Create a new server instance with options from environment variables.
	// For more information, see https://blog.cloudflare.com/the-complete-guide-to-golang-net-http-timeouts/
	// Note: The ReadTimeout and WriteTimeout settings may interfere with SSE (Server-Sent Event) or WS (WebSocket) connections.
	// For SSE or WS, these timeouts can cause the connection to reset after 10 or 5 seconds due to the ReadTimeout and WriteTimeout settings.
	// If you plan to use SSE or WS, consider commenting out or removing the ReadTimeout and WriteTimeout key-value pairs.
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		Handler:      router,
	}

	// Send log message.
	slog.Info("Starting server...", "port", port)

	return server
}
