import axios from 'axios';

const API_URL = 'http://localhost:8080/api';

export interface BotConfig {
  id: string;
  business_profile: {
    name: string;
    description: string;
  };
  system_prompt: string;
  welcome_message: string;
  status: string;
}

export const createBot = async (name: string, description: string, files: File[]) => {
  const formData = new FormData();
  formData.append('name', name);
  formData.append('description', description);
  files.forEach((file) => {
    formData.append('documents', file);
  });

  const response = await axios.post<BotConfig>(`${API_URL}/generate`, formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  });
  return response.data;
};

export const chatWithBot = async (botId: string, message: string) => {
  const response = await axios.post<{ reply: string }>(`${API_URL}/chat`, {
    bot_id: botId,
    message,
  });
  return response.data.reply;
};

export const getBot = async (botId: string) => {
  const response = await axios.get<BotConfig>(`${API_URL}/bot/${botId}`);
  return response.data;
};

