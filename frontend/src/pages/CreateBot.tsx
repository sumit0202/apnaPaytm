import React, { useState, useCallback } from 'react';
import { useDropzone } from 'react-dropzone';
import { useNavigate } from 'react-router-dom';
import { createBot } from '../api';

const CreateBot: React.FC = () => {
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [files, setFiles] = useState<File[]>([]);
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();

  const onDrop = useCallback((acceptedFiles: File[]) => {
    setFiles((prev) => [...prev, ...acceptedFiles]);
  }, []);

  const { getRootProps, getInputProps } = useDropzone({ onDrop, accept: { 'application/pdf': ['.pdf'] } });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name || !description) return;

    setLoading(true);
    try {
      const bot = await createBot(name, description, files);
      navigate(`/bot/${bot.id}`);
    } catch (error) {
      console.error('Failed to create bot', error);
      alert('Failed to create bot');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ maxWidth: '600px', margin: '0 auto', padding: '20px' }}>
      <h1>Create Your Business Bot</h1>
      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '15px' }}>
        <div>
          <label>
            Business Name:
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required
              style={{ width: '100%', padding: '8px', marginTop: '5px', display: 'block' }}
            />
          </label>
        </div>

        <div>
          <label>
            Business Description & Requirements:
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              required
              rows={5}
              style={{ width: '100%', padding: '8px', marginTop: '5px', display: 'block' }}
              placeholder="Describe your business, tone of voice, and what the bot should do."
            />
          </label>
        </div>

        <div style={{ border: '2px dashed #ccc', padding: '20px', textAlign: 'center', cursor: 'pointer' }} {...getRootProps()}>
          <input {...getInputProps()} />
          <p>Drag 'n' drop PDF documents here, or click to select files</p>
          <em>(These will be used as the bot's knowledge base)</em>
        </div>
        
        {files.length > 0 && (
          <ul>
            {files.map((file) => (
              <li key={file.name}>{file.name}</li>
            ))}
          </ul>
        )}

        <button type="submit" disabled={loading} style={{ padding: '10px', backgroundColor: '#007bff', color: 'white', border: 'none', cursor: 'pointer' }}>
          {loading ? 'Analyzing & Creating Bot...' : 'Create Bot'}
        </button>
      </form>
    </div>
  );
};

export default CreateBot;

