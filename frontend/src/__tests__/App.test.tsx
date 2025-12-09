import React from 'react';
import { render, screen } from '@testing-library/react';
import App from '../App';

test('renders Create Your Business Bot header', () => {
  render(<App />);
  const headerElement = screen.getByText(/Create Your Business Bot/i);
  expect(headerElement).toBeInTheDocument();
});

