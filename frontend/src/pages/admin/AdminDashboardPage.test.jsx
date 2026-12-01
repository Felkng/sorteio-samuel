import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminDashboardPage from './AdminDashboardPage';
import * as api from '../../services/api';

describe('AdminDashboardPage (/admin)', () => {
  it('renderiza métricas financeiras e desempenho por sorteio para admin', async () => {
    vi.spyOn(api, 'getAdminDashboard').mockResolvedValueOnce({
      total_revenue: 150.5,
      online_revenue: 100.5,
      physical_revenue: 50.0,
      total_tickets_paid: 150,
      total_tickets_pending: 3,
      total_users: 42,
      active_raffles: 2,
      finished_raffles: 1,
      raffles: [
        {
          raffle: {
            id: 'raffle-samuel-01',
            title: '1º Sorteio Solidário',
            range_mode: 'fixed',
            range_start: 1,
            range_end: 100,
            status: 'active',
          },
          paid_count: 100,
          pending_count: 2,
          online_revenue: 80,
          physical_revenue: 20,
          total_revenue: 100,
        },
      ],
    });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'adm-1', name: 'Admin', role: 'admin' }}>
            <MemoryRouter initialEntries={['/admin']}>
              <Routes>
                <Route path="/admin" element={<AdminDashboardPage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Dashboard Financeiro')).toBeInTheDocument();
      expect(screen.getByText('R$ 150,50')).toBeInTheDocument();
      expect(screen.getByText('R$ 50,00')).toBeInTheDocument();
      expect(screen.getByText('1º Sorteio Solidário')).toBeInTheDocument();
    });
  });
});
