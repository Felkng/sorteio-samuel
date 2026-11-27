import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import RafflesListPage from './RafflesListPage';
import * as api from '../../services/api';

describe('RafflesListPage (/sorteios)', () => {
  it('separa sorteios ativos dos encerrados e impede participação nos encerrados', async () => {
    vi.spyOn(api, 'getRaffles').mockResolvedValueOnce({
      active: [
        {
          id: 'r-ativo',
          title: 'Sorteio Ativo Teste',
          description: 'Concorra agora',
          ticket_price: 1.0,
          status: 'active',
        },
      ],
      finished: [
        {
          id: 'r-encerrado',
          title: 'Sorteio Passado',
          description: 'Já finalizado',
          ticket_price: 1.0,
          status: 'drawn',
          winner_number: 42,
        },
      ],
    });

    render(
      <ThemeProvider theme={theme}>
        <MemoryRouter>
          <RafflesListPage />
        </MemoryRouter>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Sorteio Ativo Teste')).toBeInTheDocument();
      expect(screen.getByText('Sorteio Passado')).toBeInTheDocument();
    });

    expect(screen.getByRole('link', { name: /Participar Agora/i })).toHaveAttribute('href', '/sorteios/r-ativo');
    expect(screen.getByRole('link', { name: /Ver Detalhes \(Encerrado\)/i })).toHaveAttribute('href', '/sorteios/r-encerrado');
    expect(screen.getByText(/Número sorteado: #42/i)).toBeInTheDocument();
  });
});
