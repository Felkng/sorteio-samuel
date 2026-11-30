import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import RaffleDetailPage from './RaffleDetailPage';
import * as api from '../../services/api';

function renderRoute(path, initialUser = null) {
  return render(
    <ThemeProvider theme={theme}>
      <AuthProvider initialUser={initialUser}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route path="/sorteios/:id" element={<RaffleDetailPage />} />
            <Route path="/login" element={<div>Tela de Login</div>} />
          </Routes>
        </MemoryRouter>
      </AuthProvider>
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

  it('redireciona visitante não logado para /login ao clicar em um número disponível', async () => {
    const user = userEvent.setup();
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

    renderRoute('/sorteios/raffle-samuel-01', null);

    await waitFor(() => {
      expect(screen.getByText('#1')).toBeInTheDocument();
    });

    await user.click(screen.getByText('#1'));
    await waitFor(() => {
      expect(screen.getByText('Tela de Login')).toBeInTheDocument();
    });
  });

  it('abre confirmação de 1 clique sem pedir e-mail/WhatsApp quando o usuário já está logado', async () => {
    const user = userEvent.setup();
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

    renderRoute('/sorteios/raffle-samuel-01', { id: 'u1', name: 'Maria Silva', email: 'maria@teste.com' });

    await waitFor(() => {
      expect(screen.getByText('#1')).toBeInTheDocument();
      expect(screen.getByText('PAGO')).toBeInTheDocument();
    });

    await user.click(screen.getByText('#1'));
    expect(screen.getByText(/Confirmar Bilhete #1/i)).toBeInTheDocument();
    expect(screen.queryByLabelText(/Seu E-mail/i)).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/WhatsApp/i)).not.toBeInTheDocument();
  });
});
