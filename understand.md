# Understanding Bot Builder

## Project Overview
Bot Builder is a SaaS-like platform enabling businesses to create custom AI chatbots in seconds. By simply describing their business and uploading documents (PDFs), the system generates a specialized bot with a unique persona and knowledge base.

## Architecture: MVC Pattern

The project follows a clean separation of concerns using a variation of the Model-View-Controller (MVC) architecture adapted for a modern SPA + API stack.

### 1. Models (`backend/models`)
**Role:** Defines the data structures and business objects.
- **Core Structs:**
  - `BusinessProfile`: Stores business metadata.
  - `BotConfig`: Holds the generated system prompt and state.
  - `ChatRequest/Response`: DTOs for API communication.

### 2. View (`frontend/`)
**Role:** The User Interface (React).
- **CreateBot Page:** Captures user input (Form View).
- **BotPreview Page:** Renders the chat interface (Interactive View).
- **Logic:** Handles client-side state and API integration via `api.ts`.

### 3. Controllers (`backend/main.go`)
**Role:** Request handling and orchestration.
- **`handleGenerateBot`**:
  1. Receives multipart request.
  2. Calls `PDFService` to parse files.
  3. Calls `LLMService` to generate prompts.
  4. Saves state to memory.
  5. Returns JSON response.
- **`handleChat`**:
  1. Validates input.
  2. Retrieves bot context.
  3. Delegates to `LLMService`.

## Key Services & Components

### Backend Services (`backend/service`)
- **PDFService**:
  - **Responsibility**: Abstraction layer for file processing.
  - **Function**: Reads raw bytes from uploads and extracts plain text for the LLM context window.
- **LLMService**:
  - **Responsibility**: Gateway to AI Intelligence (Google Gemini).
  - **Function**:
    - **Prompt Engineering**: Constructs specific instructions ("You are an expert...") to shape the bot's behavior.
    - **Chat Management**: Handles the conversation loop.
  - **Mock Mode**: Includes a built-in mock implementation for testing/dev without API keys.

### External Services
- **Google Gemini API**: The underlying Large Language Model (LLM) that powers the intelligence.

## Design Principles

1.  **Dependency Injection**: Services (`PDFService`, `LLMService`) are instantiated in `main` and injected (via global variables in this MVP, but conceptually injected) into handlers.
2.  **Adapter Pattern**: The `LLMService` acts as an adapter. The rest of the app doesn't know it's talking to Gemini; it just knows it asks for a chat response.
3.  **Stateless API**: The server relies on the client providing the `BotID`. While storage is currently in-memory (stateful), the architecture allows swapping this for a Database (Redis/Postgres) easily without changing the frontend.

## E2E Flow Summary

1.  **Input**: User provides "Who we are" + "What we know" (PDFs).
2.  **Processing**: Backend digitizes the PDFs and asks the AI "Given this info, how should a bot for this company behave?".
3.  **Output**: A configured Bot instance ready to chat.

