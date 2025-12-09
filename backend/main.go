package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/bot-builder/backend/models"
	"github.com/bot-builder/backend/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
)

var (
	pdfService *service.PDFService
	llmService *service.LLMService
	botStore   map[string]models.BotConfig
)

func init() {
	botStore = make(map[string]models.BotConfig)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		apiKey = "mock-key" // Default to mock if not set
		log.Println("Warning: GEMINI_API_KEY not set, using mock mode")
	}

	pdfService = service.NewPDFService()
	llmService, err = service.NewLLMService(apiKey)
	if err != nil {
		log.Fatalf("Failed to init LLM service: %v", err)
	}

	r := gin.Default()

	// CORS Middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	api := r.Group("/api")
	{
		api.POST("/generate", handleGenerateBot)
		api.POST("/chat", handleChat)
		api.GET("/bot/:id", handleGetBot)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	r.Run(":" + port)
}

func handleGenerateBot(c *gin.Context) {
	// Parse multipart form
	err := c.Request.ParseMultipartForm(10 << 20) // 10 MB limit
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
		return
	}

	name := c.Request.FormValue("name")
	description := c.Request.FormValue("description")

	if name == "" || description == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name and description are required"})
		return
	}

	var fullDocText string

	// Handle File Uploads
	form, err := c.MultipartForm()
	if err == nil {
		files := form.File["documents"]
		for _, fileHeader := range files {
			file, err := fileHeader.Open()
			if err != nil {
				continue
			}
			defer file.Close()

			// Read file content into a buffer to get ReaderAt
			buf := bytes.NewBuffer(nil)
			if _, err := io.Copy(buf, file); err != nil {
				continue
			}

			text, err := pdfService.ExtractTextFromPDF(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
			if err != nil {
				log.Printf("Error extracting PDF text: %v", err)
				continue
			}
			fullDocText += text + "\n"
		}
	}

	// Generate System Prompt
	systemPrompt, err := llmService.GenerateSystemPrompt(c.Request.Context(), name, description, fullDocText)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate bot config"})
		return
	}

	botID := uuid.New().String()
	botConfig := models.BotConfig{
		ID: botID,
		BusinessProfile: models.BusinessProfile{
			Name:        name,
			Description: description,
		},
		SystemPrompt:   systemPrompt,
		WelcomeMessage: fmt.Sprintf("Hello! I am the AI assistant for %s. How can I help you today?", name),
		Status:         "ready",
	}

	botStore[botID] = botConfig

	c.JSON(http.StatusOK, botConfig)
}

func handleChat(c *gin.Context) {
	var req models.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	bot, exists := botStore[req.BotID]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot not found"})
		return
	}

	reply, err := llmService.ChatWithBot(c.Request.Context(), bot.SystemPrompt, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get response from LLM"})
		return
	}

	c.JSON(http.StatusOK, models.ChatResponse{Reply: reply})
}

func handleGetBot(c *gin.Context) {
	id := c.Param("id")
	bot, exists := botStore[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Bot not found"})
		return
	}
	c.JSON(http.StatusOK, bot)
}
