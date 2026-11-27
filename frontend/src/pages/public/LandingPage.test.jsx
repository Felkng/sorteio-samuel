import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import LandingPage from './LandingPage';
import * as api from '../../services/api';

describe('LandingPage (/)', () => {
  it('carrega blocos da história do Samuel e exibe botão para /sorteios', async () => {
    vi.spyOn(api, 'getLandingBlocks').mockResolvedValueOnce({
      blocks: [
        { id: 'b1', type: 'text', title: 'Sobre o Samuel', content: 'Nossa causa solidária' },
        { id: 'b2', type: 'image', title: 'Sorriso', content: 'https://exemplo.com/img.png' },
      ],
    });

    render(
      <ThemeProvider theme={theme}>
        <MemoryRouter>
          <LandingPage />
        </MemoryRouter>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Sobre o Samuel')).toBeInTheDocument();
      expect(screen.getByText('Nossa causa solidária')).toBeInTheDocument();
    });

    const ctaLink = screen.getByRole('link', { name: /Ir para os Sorteios/i });
    expect(ctaLink).toHaveAttribute('href', '/sorteios');
  });
});
