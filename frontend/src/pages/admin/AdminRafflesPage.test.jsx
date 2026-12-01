import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminRafflesPage from './AdminRafflesPage';
import * as api from '../../services/api';

describe('AdminRafflesPage (/admin/sorteios)', () => {
  it('lista sorteios existentes e permite criar novo sorteio', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getAdminRaffles').mockResolvedValue({
      raffles: [
        {
          id: 'raffle-samuel-01',
          title: '1º Sorteio Solidário',
          description: 'Descrição teste',
          ticket_price: 1.0,
          range_mode: 'fixed',
          range_start: 1,
          range_end: 100,
          status: 'active',
        },
      ],
    });
    const createSpy = vi.spyOn(api, 'createAdminRaffle').mockResolvedValueOnce({
      raffle: { id: 'raffle-new', title: 'Sorteio Novo' },
    });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'adm-1', name: 'Admin', role: 'admin' }}>
            <MemoryRouter initialEntries={['/admin/sorteios']}>
              <Routes>
                <Route path="/admin/sorteios" element={<AdminRafflesPage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('1º Sorteio Solidário')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Novo Sorteio/i }));
    await user.type(screen.getByLabelText(/Título do sorteio/i), 'Sorteio Novo');
    await user.click(screen.getByRole('button', { name: /Criar Sorteio/i }));

    await waitFor(() => {
      expect(createSpy).toHaveBeenCalledWith(
        expect.objectContaining({
          title: 'Sorteio Novo',
          ticket_price: 1,
          range_mode: 'fixed',
        })
      );
    });
  });
});
