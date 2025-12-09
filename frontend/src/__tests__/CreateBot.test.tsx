import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import CreateBot from '../pages/CreateBot';
import { BrowserRouter } from 'react-router-dom';

// Wrap component in Router since it uses useNavigate
const renderWithRouter = (component: React.ReactNode) => {
  return render(<BrowserRouter>{component}</BrowserRouter>);
};

test('renders form inputs', () => {
  renderWithRouter(<CreateBot />);
  
  expect(screen.getByLabelText(/Business Name/i)).toBeInTheDocument();
  expect(screen.getByLabelText(/Business Description/i)).toBeInTheDocument();
  expect(screen.getByText(/Create Bot/i)).toBeInTheDocument();
});

test('allows typing in inputs', () => {
  renderWithRouter(<CreateBot />);
  
  const nameInput = screen.getByLabelText(/Business Name/i) as HTMLInputElement;
  fireEvent.change(nameInput, { target: { value: 'My Bot' } });
  expect(nameInput.value).toBe('My Bot');
});

