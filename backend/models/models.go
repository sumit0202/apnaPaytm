package models

type BusinessProfile struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Industry    string   `json:"industry"`
	Documents   []string `json:"documents"` // File paths or IDs
}

type BotConfig struct {
	ID              string          `json:"id"`
	BusinessProfile BusinessProfile `json:"business_profile"`
	SystemPrompt    string          `json:"system_prompt"`
	WelcomeMessage  string          `json:"welcome_message"`
	Status          string          `json:"status"` // "processing", "ready"
}

type ChatRequest struct {
	BotID   string `json:"bot_id"`
	Message string `json:"message"`
}

type ChatResponse struct {
	Reply string `json:"reply"`
}

type GenerateBotRequest struct {
	Name        string `json:"name" form:"name"`
	Description string `json:"description" form:"description"`
}
