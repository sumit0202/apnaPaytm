import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getBot, chatWithBot, BotConfig } from '../api';

const BotPreview: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  const [bot, setBot] = useState<BotConfig | null>(null);
  const [messages, setMessages] = useState<{ role: 'user' | 'bot'; content: string }[]>([]);
  const [input, setInput] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (id) {
      getBot(id).then((data) => {
        setBot(data);
        setMessages([{ role: 'bot', content: data.welcome_message }]);
      });
    }
  }, [id]);

  const handleSend = async () => {
    if (!input.trim() || !id) return;

    const userMsg = input;
    setMessages((prev) => [...prev, { role: 'user', content: userMsg }]);
    setInput('');
    setLoading(true);

    try {
      const reply = await chatWithBot(id, userMsg);
      setMessages((prev) => [...prev, { role: 'bot', content: reply }]);
    } catch (error) {
      console.error('Chat error', error);
    } finally {
      setLoading(false);
    }
  };

  if (!bot) return <div>Loading bot...</div>;

  return (
    <div style={{ maxWidth: '800px', margin: '0 auto', padding: '20px', display: 'flex', gap: '20px' }}>
      <div style={{ flex: 1 }}>
        <h2>{bot.business_profile.name} Bot</h2>
        <div style={{ border: '1px solid #ccc', height: '400px', overflowY: 'scroll', padding: '10px', marginBottom: '10px', borderRadius: '5px' }}>
          {messages.map((msg, idx) => (
            <div key={idx} style={{ textAlign: msg.role === 'user' ? 'right' : 'left', margin: '5px 0' }}>
              <div style={{ 
                display: 'inline-block', 
                padding: '8px 12px', 
                borderRadius: '10px', 
                backgroundColor: msg.role === 'user' ? '#007bff' : '#f1f1f1',
                color: msg.role === 'user' ? 'white' : 'black'
              }}>
                {msg.content}
              </div>
            </div>
          ))}
          {loading && <div><em>Bot is typing...</em></div>}
        </div>
        <div style={{ display: 'flex', gap: '10px' }}>
          <input
            type="text"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleSend()}
            style={{ flex: 1, padding: '10px' }}
            placeholder="Type your message..."
          />
          <button onClick={handleSend} style={{ padding: '10px 20px' }}>Send</button>
        </div>
      </div>

      <div style={{ width: '300px', padding: '20px', backgroundColor: '#f9f9f9', borderRadius: '5px' }}>
        <h3>Deployment</h3>
        <p>Embed this bot on your website:</p>
        <textarea 
          readOnly 
          rows={6} 
          style={{ width: '100%', fontSize: '12px' }}
          value={`<script src="https://bot-builder.com/embed.js" data-bot-id="${bot.id}"></script>`} 
        />
        <p><strong>System Prompt (Generated):</strong></p>
        <div style={{ maxHeight: '200px', overflowY: 'auto', fontSize: '12px', whiteSpace: 'pre-wrap' }}>
          {bot.system_prompt}
        </div>
      </div>
    </div>
  );
};

export default BotPreview;

