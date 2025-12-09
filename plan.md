# Bot Builder Platform Plan

## Project Overview
A service that allows businesses to generate personalized chatbots by providing a description of their business and uploading relevant documents (PDFs). The system uses the Gemini LLM to analyze the data and configure a custom bot.

## Tech Stack
- **Backend:** Go (Golang)
  - Framework: Gin (or standard `net/http`)
  - PDF Parsing: `rsc.io/pdf` or similar, or a wrapper around `pdftotext` (for MVP we might mock or use a simple library).
  - LLM Integration: Google Gemini API.
- **Frontend:** React
  - Build Tool: Vite
  - UI Library: Tailwind CSS (recommended for speed) or standard CSS.
  - State Management: React Context or simple state.

## Architecture

### Backend (`/backend`)
1.  **API Layer (`/api`)**
    -   `POST /upload`: Upload PDF documents.
    -   `POST /analyze`: Send business description + file context to Gemini to generate system prompt/bot personality.
    -   `POST /chat`: Endpoint for the actual bot widget to communicate with the backend (which proxies to Gemini with context).
    -   `GET /config/:botID`: Retrieve bot configuration for the widget.

2.  **Service Layer**
    -   `DocumentService`: Handles file storage and text extraction.
    -   `LLMService`: Interfaces with Gemini API.
    -   `BotService`: Manages bot configurations.

3.  **Data Models (Structs)**
    -   `BusinessProfile`: Name, Description, Industry.
    -   `BotConfig`: System Prompt, Tone, Initial Greeting, KnowledgeBaseID.
    -   `ChatMessage`: Role (user/model), Content.

### Frontend (`/frontend`)
1.  **Pages**
    -   `Home`: Landing page with "Create Bot" call to action.
    -   `BotCreator`: Multi-step form.
        -   Step 1: Business Info & Prompt.
        -   Step 2: Upload Documents.
        -   Step 3: Analysis/Loading.
        -   Step 4: Preview & Deploy (Snippet generation).
    -   `BotWidget`: The actual chat interface (embeddable).

2.  **Components**
    -   `FileUpload`: Dropzone for PDFs.
    -   `ChatWindow`: The chat UI.
    -   `ConfigForm`: Inputs for business details.

## Roadmap

### Phase 1: Setup & Boilerplate
- [ ] Initialize Go module.
- [ ] Initialize React app (Vite).
- [ ] Setup basic directory structure.

### Phase 2: Backend Core
- [ ] Implement PDF upload and text extraction.
- [ ] Implement Gemini API wrapper (mocked initially if needed).
- [ ] Create `BotGeneration` logic (Prompt Engineering).
- [ ] Setup API endpoints.

### Phase 3: Frontend Core
- [ ] Create "Create Bot" wizard.
- [ ] Implement File Upload UI.
- [ ] Connect to Backend APIs.

### Phase 4: Chat & Deployment
- [ ] Implement the Chat Interface.
- [ ] Generate Embed Code snippet.
- [ ] Final Testing.

## Database (MVP)
- In-memory storage or a simple JSON file to persist `BotConfigs`.

## API Contract (Draft)

### Generate Bot
```json
POST /api/bots/generate
{
  "business_name": "Acme Corp",
  "description": "We sell anvils.",
  "documents": ["<extracted_text_id>"]
}
Response:
{
  "bot_id": "123",
  "system_prompt": "You are a helpful assistant for Acme Corp...",
  "status": "ready"
}
```

### Chat
```json
POST /api/chat
{
  "bot_id": "123",
  "message": "Do you have heavy anvils?"
}
Response:
{
  "reply": "Yes, we have a 500lb anvil..."
}
```

