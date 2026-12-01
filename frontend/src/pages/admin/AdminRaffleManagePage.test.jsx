import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminRaffleManagePage from './AdminRaffleManagePage';
import * as api from '../../services/api';

describe('AdminRaffleManagePage (/admin/sorteios/:id)', () => {
  it('registra venda física, exibe comprovante emitido e permite apurar vencedor', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getAdminRaffleParticipants').mockResolvedValue({
      raffle: {
        id: 'raffle-samuel-01',
        title: '1º Sorteio Solidário',
        ticket_price: 2.0,
        range_mode: 'fixed',
        range_start: 1,
        range_end: 5,
        status: 'active',
      },
      participants: [],
    });
    vi.spyOn(api, 'getAdminUsers').mockResolvedValue({
      users: [
        { id: 'u-1', name: 'Carlos Silva', cpf: '52998224725', email: 'carlos@teste.com', whatsapp: '11999990000' },
      ],
    });
    vi.spyOn(api, 'createAdminPhysicalSale').mockResolvedValueOnce({
      message: 'Venda física registrada!',
      receipts: [
        {
          id: 'rc-1',
          raffle_title: '1º Sorteio Solidário',
          number: 2,
          buyer_name: 'Carlos Silva',
          auth_hash: 'ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00ff00',
          issued_at: '2026-12-01T18:00:00Z',
        },
      ],
    });
    vi.spyOn(api, 'drawAdminRaffle').mockResolvedValueOnce({
      winner_number: 2,
      raffle: {
        id: 'raffle-samuel-01',
        title: '1º Sorteio Solidário',
        ticket_price: 2.0,
        range_mode: 'fixed',
        range_start: 1,
        range_end: 5,
        status: 'drawn',
        winner_number: 2,
        draw_method: 'system_random',
      },
      winner_user: { name: 'Carlos Silva', whatsapp: '11999990000', email: 'carlos@teste.com' },
    });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'adm-1', name: 'Admin', role: 'admin' }}>
            <MemoryRouter initialEntries={['/admin/sorteios/raffle-samuel-01']}>
              <Routes>
                <Route path="/admin/sorteios/:id" element={<AdminRaffleManagePage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('#2')).toBeInTheDocument();
    });

    // Seleciona número #2 e informa dados do comprador físico
    await user.click(screen.getByText('#2'));
    await user.type(screen.getByLabelText(/Nome completo/i), 'Carlos Silva');
    await user.type(screen.getByLabelText(/CPF/i), '52998224725');
    await user.type(screen.getByLabelText(/WhatsApp com DDD/i), '11999990000');
    await user.type(screen.getByLabelText(/E-mail/i), 'carlos@teste.com');
    await user.click(screen.getByRole('button', { name: /Registrar Venda Física/i }));

    await waitFor(() => {
      expect(screen.getByText(/Comprovantes Oficiais Emitidos/i)).toBeInTheDocument();
      expect(screen.getByText('Comprovante Oficial')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Fechar/i }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    // Vai para aba Encerrar & Apurar e confirma apuração
    await user.click(screen.getByRole('tab', { name: /Encerrar & Apurar/i }));
    await user.click(screen.getByRole('button', { name: /Confirmar Apuração/i }));

    await waitFor(() => {
      expect(screen.getByText(/Vencedor Oficial Apurado/i)).toBeInTheDocument();
      expect(screen.getByText('Número #2')).toBeInTheDocument();
      expect(screen.getByRole('link', { name: /Contatar via WhatsApp/i })).toHaveAttribute('href', expect.stringContaining('wa.me/5511999990000'));
      expect(screen.getByRole('link', { name: /Contatar por E-mail/i })).toHaveAttribute('href', expect.stringContaining('mailto:carlos@teste.com'));
    });
  });
});
