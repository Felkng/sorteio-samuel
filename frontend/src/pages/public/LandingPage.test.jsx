import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import LandingPage from './LandingPage';
import * as api from '../../services/api';

describe('LandingPage (/)', () => {
  it('carrega textos, agrupa imagens em galeria e exibe botão para /sorteios', async () => {
    vi.spyOn(api, 'getLandingBlocks').mockResolvedValueOnce({
      blocks: [
        { id: 'b1', type: 'text', title: 'Sobre o Samuel', content: 'Nossa causa solidária' },
        { id: 'b2', type: 'image', title: 'Sorriso 1', content: 'https://exemplo.com/img1.png' },
        { id: 'b3', type: 'image', title: 'Sorriso 2', content: 'https://exemplo.com/img2.png' },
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
      expect(screen.getByText('GALERIA DE MOMENTOS')).toBeInTheDocument();
      expect(screen.getByRole('img', { name: 'Sorriso 1' })).toBeInTheDocument();
      expect(screen.getByRole('img', { name: 'Sorriso 2' })).toBeInTheDocument();
    });

    const ctaLink = screen.getByRole('link', { name: /Ir para os Sorteios/i });
    expect(ctaLink).toHaveAttribute('href', '/sorteios');
  });
});
