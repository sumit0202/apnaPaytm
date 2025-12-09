package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bot-builder/backend/models"
)

// TestMultiSectorBotsIntegration verifies that bots created for different sectors
// behave differently based on their description, simulating different personalities.
func TestMultiSectorBotsIntegration(t *testing.T) {
	// Initialize services in mock mode
	initServices()
	router := setupRouter()

	// Define test cases for 3 different companies
	testCases := []struct {
		Sector      string
		Name        string
		Description string
		Product     string
		ExpectedTag string // Tag we expect in the mock response
	}{
		{
			Sector:      "Ecommerce",
			Name:        "ShopFast Inc",
			Description: "An online ecommerce shop selling gadgets.",
			Product:     "iPhone 15",
			ExpectedTag: "[Sales Bot]",
		},
		{
			Sector:      "Pharma",
			Name:        "HealthGuard Pharma",
			Description: "A pharma company providing safe medicine.",
			Product:     "Headache pills",
			ExpectedTag: "[Pharma Bot]",
		},
		{
			Sector:      "Beauty",
			Name:        "Glow Cosmetics",
			Description: "A beauty brand selling cosmetic skin care.",
			Product:     "Face Cream",
			ExpectedTag: "[Beauty Bot]",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Sector, func(t *testing.T) {
			// 1. Create Bot
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)
			writer.WriteField("name", tc.Name)
			writer.WriteField("description", tc.Description)
			writer.Close()

			req, _ := http.NewRequest("POST", "/api/generate", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("Failed to create bot for %s: %d", tc.Sector, w.Code)
			}

			var botConfig models.BotConfig
			json.Unmarshal(w.Body.Bytes(), &botConfig)

			if botConfig.ID == "" {
				t.Fatalf("Bot ID is empty for %s", tc.Sector)
			}
			
			// Verify System Prompt contains sector-specific hint (from our updated mock service)
			if !strings.Contains(botConfig.SystemPrompt, "Sector: "+tc.Sector) {
				t.Errorf("Expected System Prompt to contain 'Sector: %s', got: %s", tc.Sector, botConfig.SystemPrompt)
			}

			// 2. Chat with Bot
			chatReq := models.ChatRequest{
				BotID:   botConfig.ID,
				Message: "Tell me about " + tc.Product,
			}
			jsonBytes, _ := json.Marshal(chatReq)

			reqChat, _ := http.NewRequest("POST", "/api/chat", bytes.NewBuffer(jsonBytes))
			reqChat.Header.Set("Content-Type", "application/json")

			wChat := httptest.NewRecorder()
			router.ServeHTTP(wChat, reqChat)

			if wChat.Code != http.StatusOK {
				t.Fatalf("Chat failed for %s: %d", tc.Sector, wChat.Code)
			}

			var chatResp models.ChatResponse
			json.Unmarshal(wChat.Body.Bytes(), &chatResp)

			// 3. Verify Response Style
			// The mock LLM service should return a response prefixed with the ExpectedTag
			if !strings.Contains(chatResp.Reply, tc.ExpectedTag) {
				t.Errorf("Expected response to contain tag '%s' for %s sector. Got: %s", tc.ExpectedTag, tc.Sector, chatResp.Reply)
			}
			
			// Verify it mentions the product (echoed back)
			if !strings.Contains(chatResp.Reply, tc.Product) {
				t.Errorf("Expected response to mention product '%s'. Got: %s", tc.Product, chatResp.Reply)
			}
		})
	}
}

