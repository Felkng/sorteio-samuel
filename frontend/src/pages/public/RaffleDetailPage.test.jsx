import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import RaffleDetailPage from './RaffleDetailPage';
import * as api from '../../services/api';

function renderRoute(path) {
  return render(
    <ThemeProvider theme={theme}>
      <MemoryRouter initialEntries={[path]}>
        <Routes>
          <Route path="/sorteios/:id" element={<RaffleDetailPage />} />
        </Routes>
      </MemoryRouter>
    </ThemeProvider>
  );
}

describe('RaffleDetailPage (/sorteios/:id)', () => {
  it('bloqueia compras e exibe vencedor quando o sorteio está encerrado', async () => {
    vi.spyOn(api, 'getRaffleById').mockResolvedValueOnce({
      raffle: {
        id: 'raffle-samuel-00',
        title: 'Edição Piloto',
        description: 'Encerrado',
        ticket_price: 1.0,
        status: 'drawn',
        winner_number: 42,
        draw_notes: 'Auditoria ok',
      },
    });

    renderRoute('/sorteios/raffle-samuel-00');

    await waitFor(() => {
      expect(screen.getByText(/não aceita novas participações/i)).toBeInTheDocument();
      expect(screen.getByText(/Número Vencedor: #42/i)).toBeInTheDocument();
    });

    expect(screen.queryByText('#1')).not.toBeInTheDocument();
  });

  it('exibe grade de números quando o sorteio está ativo', async () => {
    vi.spyOn(api, 'getRaffleById').mockResolvedValueOnce({
      raffle: {
        id: 'raffle-samuel-01',
        title: '1º Sorteio Solidário',
        description: 'Participe',
        ticket_price: 1.0,
        status: 'active',
      },
    });
    vi.spyOn(api, 'getNumbers').mockResolvedValueOnce({
      tickets: [{ number: 7, status: 'paid' }],
    });

    renderRoute('/sorteios/raffle-samuel-01');

    await waitFor(() => {
      expect(screen.getByText('#1')).toBeInTheDocument();
      expect(screen.getByText('#7')).toBeInTheDocument();
      expect(screen.getByText('PAGO')).toBeInTheDocument();
    });
  });
});
