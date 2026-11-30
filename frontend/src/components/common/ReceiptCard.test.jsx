import React from 'react';
import { render, screen } from '@testing-library/react';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it } from 'vitest';
import theme from '../../theme/theme';
import { NotificationProvider } from '../../contexts/NotificationContext';
import ReceiptCard from './ReceiptCard';

describe('ReceiptCard', () => {
  it('renderiza dados do comprovante, hash HMAC-SHA256 e QR Code SVG', () => {
    const sampleReceipt = {
      id: 'rc-1',
      raffle_id: 'raffle-samuel-01',
      raffle_title: '1º Sorteio Solidário',
      number: 42,
      buyer_name: 'Maria Silva',
      buyer_cpf: '52998224725',
      buyer_whatsapp: '11988887777',
      auth_hash: 'a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2',
      issued_at: '2026-11-30T18:00:00Z',
    };

    const { container } = render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <ReceiptCard receipt={sampleReceipt} />
        </NotificationProvider>
      </ThemeProvider>
    );

    expect(screen.getByText('Comprovante Oficial')).toBeInTheDocument();
    expect(screen.getByText('Número #42')).toBeInTheDocument();
    expect(screen.getByText('1º Sorteio Solidário')).toBeInTheDocument();
    expect(screen.getByText(sampleReceipt.auth_hash)).toBeInTheDocument();
    expect(container.querySelector('svg')).toBeTruthy();
  });
});
