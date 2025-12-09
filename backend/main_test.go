package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/bot-builder/backend/models"
	"github.com/bot-builder/backend/service"
	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	api := r.Group("/api")
	{
		api.POST("/generate", handleGenerateBot)
		api.POST("/chat", handleChat)
		api.GET("/bot/:id", handleGetBot)
	}
	return r
}

func initServices() {
	os.Setenv("GEMINI_API_KEY", "mock-key")
	pdfService = service.NewPDFService()
	var err error
	llmService, err = service.NewLLMService("mock-key")
	if err != nil {
		panic(err)
	}
	botStore = make(map[string]models.BotConfig)
}

func TestHandleGenerateBot_Success(t *testing.T) {
	initServices()
	router := setupRouter()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("name", "Test Biz")
	writer.WriteField("description", "Test Description")
	
	// Add a dummy PDF file
	part, _ := writer.CreateFormFile("documents", "test.pdf")
	part.Write([]byte("%PDF-1.4\n%... (minimal pdf content would go here, but invalid is handled gracefully)"))
	
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/generate", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	var resp models.BotConfig
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.BusinessProfile.Name != "Test Biz" {
		t.Errorf("Expected name 'Test Biz', got '%s'", resp.BusinessProfile.Name)
	}
	if resp.ID == "" {
		t.Error("Expected Bot ID to be generated")
	}
}

func TestHandleGenerateBot_MissingFields(t *testing.T) {
	initServices()
	router := setupRouter()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	// Missing name and description
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/generate", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for missing fields, got %d", w.Code)
	}
}

func TestHandleChat_Success(t *testing.T) {
	initServices()
	router := setupRouter()

	// Pre-populate a bot
	botID := "test-bot-id"
	botStore[botID] = models.BotConfig{
		ID:           botID,
		SystemPrompt: "Test System Prompt",
		Status:       "ready",
	}

	chatReq := models.ChatRequest{
		BotID:   botID,
		Message: "Hello Bot",
	}
	jsonBytes, _ := json.Marshal(chatReq)

	req, _ := http.NewRequest("POST", "/api/chat", bytes.NewBuffer(jsonBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp models.ChatResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	if err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if resp.Reply == "" {
		t.Error("Expected a reply, got empty string")
	}
}

func TestHandleChat_BotNotFound(t *testing.T) {
	initServices()
	router := setupRouter()

	chatReq := models.ChatRequest{
		BotID:   "non-existent-id",
		Message: "Hello",
	}
	jsonBytes, _ := json.Marshal(chatReq)

	req, _ := http.NewRequest("POST", "/api/chat", bytes.NewBuffer(jsonBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404 for missing bot, got %d", w.Code)
	}
}

func TestHandleGetBot_Success(t *testing.T) {
	initServices()
	router := setupRouter()

	botID := "existing-bot"
	botStore[botID] = models.BotConfig{
		ID: botID,
		BusinessProfile: models.BusinessProfile{
			Name: "Existing Biz",
		},
	}

	req, _ := http.NewRequest("GET", "/api/bot/"+botID, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestHandleGetBot_NotFound(t *testing.T) {
	initServices()
	router := setupRouter()

	req, _ := http.NewRequest("GET", "/api/bot/missing-id", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404 for missing bot, got %d", w.Code)
	}
}
