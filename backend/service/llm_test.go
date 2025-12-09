package service

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestLLMService_MockMode(t *testing.T) {
	// Set mock key to trigger mock mode in the service
	os.Setenv("GEMINI_API_KEY", "mock-key")
	defer os.Unsetenv("GEMINI_API_KEY")

	s, err := NewLLMService("mock-key")
	if err != nil {
		t.Fatalf("Failed to create LLM service: %v", err)
	}

	ctx := context.Background()

	t.Run("GenerateSystemPrompt", func(t *testing.T) {
		prompt, err := s.GenerateSystemPrompt(ctx, "TestBiz", "TestDesc", "TestDocs")
		if err != nil {
			t.Fatalf("Expected no error in mock mode, got %v", err)
		}
		if !strings.Contains(prompt, "TestBiz") {
			t.Errorf("Expected prompt to contain business name, got: %s", prompt)
		}
	})

	t.Run("ChatWithBot", func(t *testing.T) {
		reply, err := s.ChatWithBot(ctx, "SystemPrompt", "Hello")
		if err != nil {
			t.Fatalf("Expected no error in mock mode, got %v", err)
		}
		if !strings.Contains(reply, "Hello") {
			t.Errorf("Expected reply to echo message in mock mode, got: %s", reply)
		}
	})
}
