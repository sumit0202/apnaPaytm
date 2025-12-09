package service

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type LLMService struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

func NewLLMService(apiKey string) (*LLMService, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	model := client.GenerativeModel("gemini-1.5-flash") // Using a fast model
	return &LLMService{
		client: client,
		model:  model,
	}, nil
}

// GenerateSystemPrompt creates a system prompt for the bot based on business info and docs.
func (s *LLMService) GenerateSystemPrompt(ctx context.Context, businessName, description, docText string) (string, error) {
	// If API key is mock/dummy, return a hardcoded response to avoid API errors
	if os.Getenv("GEMINI_API_KEY") == "mock-key" || os.Getenv("GEMINI_API_KEY") == "" {
		lowerDesc := strings.ToLower(description)
		var style string
		if strings.Contains(lowerDesc, "pharma") || strings.Contains(lowerDesc, "medicine") {
			style = "Sector: Pharma. Tone: Clinical and Safe."
		} else if strings.Contains(lowerDesc, "beauty") || strings.Contains(lowerDesc, "cosmetic") {
			style = "Sector: Beauty. Tone: Stylish and Glowing."
		} else if strings.Contains(lowerDesc, "ecommerce") || strings.Contains(lowerDesc, "shop") {
			style = "Sector: Ecommerce. Tone: Sales-driven."
		} else {
			style = "Sector: General."
		}
		return fmt.Sprintf("%s You are a helpful assistant for %s. Description: %s", style, businessName, description), nil
	}

	prompt := fmt.Sprintf(`
You are an expert bot configuration architect.
Create a detailed SYSTEM PROMPT for a chatbot that represents the following business.

Business Name: %s
Description: %s

Knowledge Base Context:
%s

The Output should be ONLY the system prompt text that I can feed into the bot. 
The persona should be professional yet friendly.
`, businessName, description, docText)

	resp, err := s.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		log.Printf("Error generating content: %v", err)
		return "", err
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return "", fmt.Errorf("no content generated")
	}

	// Extract text from parts
	var generatedText string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			generatedText += string(txt)
		}
	}

	return generatedText, nil
}

// ChatWithBot sends a message to the bot using the generated system prompt.
func (s *LLMService) ChatWithBot(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	if os.Getenv("GEMINI_API_KEY") == "mock-key" || os.Getenv("GEMINI_API_KEY") == "" {
		// Simple rule-based responses based on the system prompt to simulate different bot personalities
		if strings.Contains(systemPrompt, "Sector: Pharma") {
			return fmt.Sprintf("[Pharma Bot]: Please consult a doctor. Regarding '%s', we recommend...", userMessage), nil
		}
		if strings.Contains(systemPrompt, "Sector: Beauty") {
			return fmt.Sprintf("[Beauty Bot]: You look great! For '%s', try our new serum...", userMessage), nil
		}
		if strings.Contains(systemPrompt, "Sector: Ecommerce") {
			return fmt.Sprintf("[Sales Bot]: Great choice! We have a deal on '%s'.", userMessage), nil
		}
		return "This is a mock response from the bot. I received: " + userMessage, nil
	}

	// For a simple chat, we prepend the system prompt.
	// In a real app, we'd maintain history or use the ChatSession feature.
	// For this MVP, we'll just send System Prompt + User Message.

	// Configure model for chat
	s.model.SystemInstruction = &genai.Content{
		Parts: []genai.Part{genai.Text(systemPrompt)},
	}

	session := s.model.StartChat()
	resp, err := session.SendMessage(ctx, genai.Text(userMessage))
	if err != nil {
		return "", err
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return "", fmt.Errorf("no response generated")
	}

	var reply string
	for _, part := range resp.Candidates[0].Content.Parts {
		if txt, ok := part.(genai.Text); ok {
			reply += string(txt)
		}
	}

	return reply, nil
}
