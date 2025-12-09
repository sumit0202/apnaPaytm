# Bot Builder

A full-stack application to generate personalized chatbots for businesses using Gemini LLM.

## Features
- **Bot Creation Wizard**: Input business details and upload PDF documents (policies, FAQs, etc.).
- **Automated Analysis**: Extracts text from PDFs and uses Gemini to generate a system prompt.
- **Chat Interface**: Preview and test the generated bot.
- **Deployment**: Get an embed code snippet (mock) for the bot.

## Tech Stack
- **Backend**: Go, Gin, `ledongthuc/pdf`, Google Generative AI SDK.
- **Frontend**: React, Vite, Axios, React Dropzone.

## Prerequisites
- Go 1.21+
- Node.js 18+
- Google Gemini API Key (Optional, defaults to mock mode)

## Setup & Run

### 1. Backend
```bash
cd backend
# Create .env file (optional)
echo "GEMINI_API_KEY=your_api_key_here" > .env
# Run server
go run main.go
```
Server runs on `http://localhost:8080`.

### 2. Frontend
```bash
cd frontend
npm install
npm run dev
```
Frontend runs on `http://localhost:5173` (usually).

## Usage
1. Open the Frontend URL.
2. Enter a business name (e.g., "Pizza Palace") and description.
3. Upload a PDF menu or policy doc (optional).
4. Click "Create Bot".
5. Once processed, you'll be redirected to the chat preview.
6. Chat with your custom bot!

