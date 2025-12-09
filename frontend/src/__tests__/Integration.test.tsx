import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { vi } from 'vitest';
import App from '../App';
import * as api from '../api';

// Mock the API module
vi.mock('../api', () => ({
  createBot: vi.fn(),
  getBot: vi.fn(),
  chatWithBot: vi.fn(),
}));

const mockCreateBot = api.createBot as any;
const mockGetBot = api.getBot as any;
const mockChatWithBot = api.chatWithBot as any;

describe('Bot Builder Integration Flow', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  test('Full flow: Create Bot -> Redirect -> Chat', async () => {
    // Setup mock responses
    const botId = '123';
    const mockBotConfig = {
      id: botId,
      business_profile: { name: 'My Test Biz', description: 'We make tests.' },
      system_prompt: 'You are a test bot.',
      welcome_message: 'Hello I am a test bot.',
      status: 'ready',
    };

    mockCreateBot.mockResolvedValue(mockBotConfig);
    mockGetBot.mockResolvedValue(mockBotConfig);
    mockChatWithBot.mockResolvedValue('I can help with tests.');

    render(<App />);

    // 1. Fill out Create Bot Form
    const nameInput = screen.getByLabelText(/Business Name/i);
    const descInput = screen.getByLabelText(/Business Description/i);
    const submitBtn = screen.getByText(/Create Bot/i);

    fireEvent.change(nameInput, { target: { value: 'My Test Biz' } });
    fireEvent.change(descInput, { target: { value: 'We make tests.' } });
    
    fireEvent.click(submitBtn);

    // 2. Verify API call and Wait for Navigation
    await waitFor(() => {
      expect(mockCreateBot).toHaveBeenCalledWith('My Test Biz', 'We make tests.', expect.any(Array));
    });

    // 3. Verify Bot Preview Page loads
    // We wait for the welcome message which appears after fetching bot data
    await waitFor(() => {
      expect(screen.getByText('My Test Biz Bot')).toBeInTheDocument();
      expect(screen.getByText('Hello I am a test bot.')).toBeInTheDocument();
    });

    // 4. Test Chat Interaction
    const chatInput = screen.getByPlaceholderText(/Type your message/i);
    const sendBtn = screen.getByText('Send');

    fireEvent.change(chatInput, { target: { value: 'Help me!' } });
    fireEvent.click(sendBtn);

    // Verify user message appears immediately
    expect(screen.getByText('Help me!')).toBeInTheDocument();

    // Verify bot response appears
    await waitFor(() => {
      expect(screen.getByText('I can help with tests.')).toBeInTheDocument();
    });
    
    expect(mockChatWithBot).toHaveBeenCalledWith(botId, 'Help me!');
  });
});

