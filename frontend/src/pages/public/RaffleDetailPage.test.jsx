import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import RaffleDetailPage from './RaffleDetailPage';
import * as api from '../../services/api';

function renderRoute(path, initialUser = null) {
  return render(
    <ThemeProvider theme={theme}>
      <NotificationProvider>
        <AuthProvider initialUser={initialUser}>
          <MemoryRouter initialEntries={[path]}>
            <Routes>
              <Route path="/sorteios/:id" element={<RaffleDetailPage />} />
              <Route path="/login" element={<div>Tela de Login</div>} />
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </NotificationProvider>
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
        range_mode: 'fixed',
        range_start: 1,
        range_end: 100,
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

  it('permite selecionar múltiplos números e redireciona visitante não logado ao gerar PIX', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getRaffleById').mockResolvedValueOnce({
      raffle: {
        id: 'raffle-samuel-01',
        title: '1º Sorteio Solidário',
        description: 'Participe',
        ticket_price: 1.0,
        range_mode: 'fixed',
        range_start: 1,
        range_end: 10,
        status: 'active',
      },
    });
    vi.spyOn(api, 'getRaffleTickets').mockResolvedValueOnce({
      tickets: [{ id: 't7', number: 7, status: 'paid' }],
    });

    renderRoute('/sorteios/raffle-samuel-01', null);

    await waitFor(() => {
      expect(screen.getByText('#1')).toBeInTheDocument();
    });

    await user.click(screen.getByText('#1'));
    await user.click(screen.getByText('#2'));

    expect(screen.getByText(/2 números selecionados/i)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /Gerar PIX Unificado/i }));

    await waitFor(() => {
      expect(screen.getByText('Tela de Login')).toBeInTheDocument();
    });
  });

  it('gera PIX unificado para múltiplos números quando usuário está logado', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getRaffleById').mockResolvedValueOnce({
      raffle: {
        id: 'raffle-samuel-01',
        title: '1º Sorteio Solidário',
        description: 'Participe',
        ticket_price: 1.0,
        range_mode: 'fixed',
        range_start: 1,
        range_end: 10,
        status: 'active',
      },
    });
    vi.spyOn(api, 'getRaffleTickets').mockResolvedValue({
      tickets: [{ id: 't7', number: 7, status: 'paid' }],
    });
    const orderSpy = vi.spyOn(api, 'createRaffleOrder').mockResolvedValueOnce({
      order: {
        id: 'ord-1',
        total_amount: 2.0,
        quantity: 2,
        qr_code: '000201PIXUNIFICADO',
        qr_code_base64: 'iVBORw0KGgo=',
      },
      tickets: [
        { id: 't1', number: 1, status: 'pending' },
        { id: 't3', number: 3, status: 'pending' },
      ],
    });

    renderRoute('/sorteios/raffle-samuel-01', { id: 'u1', name: 'Maria Silva', email: 'maria@teste.com' });

    await waitFor(() => {
      expect(screen.getByText('#1')).toBeInTheDocument();
      expect(screen.getByText('PAGO')).toBeInTheDocument();
    });

    await user.click(screen.getByText('#1'));
    await user.click(screen.getByText('#3'));
    await user.click(screen.getByRole('button', { name: /Gerar PIX Unificado/i }));

    await waitFor(() => {
      expect(orderSpy).toHaveBeenCalledWith('raffle-samuel-01', { numbers: [1, 3] });
      expect(screen.getByText(/PIX Unificado — 2 Cotas/i)).toBeInTheDocument();
    });
  });

  it('exibe seletor de quantidade de cotas no modo faixa ilimitada', async () => {
    vi.spyOn(api, 'getRaffleById').mockResolvedValueOnce({
      raffle: {
        id: 'raffle-samuel-02',
        title: '2º Sorteio Ilimitado',
        description: 'Cotas ilimitadas',
        ticket_price: 1.0,
        range_mode: 'unlimited',
        range_start: 1,
        status: 'active',
      },
    });
    vi.spyOn(api, 'getRaffleTickets').mockResolvedValueOnce({ tickets: [] });

    renderRoute('/sorteios/raffle-samuel-02', { id: 'u1', name: 'Maria', email: 'maria@teste.com' });

    await waitFor(() => {
      expect(screen.getByText(/Escolha quantas cotas deseja comprar/i)).toBeInTheDocument();
      expect(screen.getByRole('button', { name: /Gerar PIX Unificado/i })).toBeInTheDocument();
    });
  });

  it('filtra números automaticamente após debounce na busca e exibe mídia anexada do prêmio', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getRaffleById').mockResolvedValueOnce({
      raffle: {
        id: 'raffle-samuel-01',
        title: '1º Sorteio Solidário',
        description: 'Prêmio especial',
        cover_image_url: 'https://exemplo.com/capa.jpg',
        ticket_price: 1.0,
        range_mode: 'fixed',
        range_start: 1,
        range_end: 20,
        status: 'active',
        metadata_json: JSON.stringify({ media: [{ url: '/uploads/premio.png', type: 'image' }] }),
      },
    });
    vi.spyOn(api, 'getRaffleTickets').mockResolvedValueOnce({ tickets: [] });

    renderRoute('/sorteios/raffle-samuel-01', { id: 'u1', name: 'Maria', email: 'maria@teste.com' });

    await waitFor(() => {
      expect(screen.getByText('#1')).toBeInTheDocument();
      expect(screen.getByAltText(/Capa do sorteio 1º Sorteio Solidário/i)).toHaveAttribute('src', 'https://exemplo.com/capa.jpg');
    });

    await user.click(screen.getByRole('button', { name: /Visualizar imagens da premiação/i }));
    await waitFor(() => {
      expect(screen.getByAltText(/1º Sorteio Solidário - foto 2/i)).toHaveAttribute('src', '/uploads/premio.png');
    });
    await user.click(screen.getByRole('button', { name: /^Fechar$/i }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    await user.type(screen.getByLabelText(/Pesquisar número/i), '17');

    await waitFor(() => {
      expect(screen.getByText('#17')).toBeInTheDocument();
      expect(screen.queryByText('#1')).not.toBeInTheDocument();
    });
  });
});
