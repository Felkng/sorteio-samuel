import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminLandingPage from './AdminLandingPage';
import * as api from '../../services/api';

describe('AdminLandingPage (/admin/landing)', () => {
  it('lista blocos da história, cria novo bloco de texto e permite excluir', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getAdminLandingBlocks').mockResolvedValue({
      blocks: [
        {
          id: 'b-1',
          type: 'text',
          title: 'Quem é o Samuel',
          content: 'História inspiradora.',
          display_order: 1,
          active: true,
        },
      ],
    });
    const createSpy = vi.spyOn(api, 'createAdminLandingBlock').mockResolvedValueOnce({
      block: { id: 'b-2', type: 'text', title: 'Novo Capítulo', content: 'Texto novo', active: true },
    });
    const deleteSpy = vi.spyOn(api, 'deleteAdminLandingBlock').mockResolvedValueOnce({ message: 'ok' });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'adm-1', name: 'Admin', role: 'admin' }}>
            <MemoryRouter initialEntries={['/admin/landing']}>
              <Routes>
                <Route path="/admin/landing" element={<AdminLandingPage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Quem é o Samuel')).toBeInTheDocument();
    });

    // Criar novo bloco de texto
    await user.click(screen.getByRole('button', { name: /Novo Bloco/i }));
    await user.type(screen.getByLabelText(/Título da seção/i), 'Novo Capítulo');
    await user.type(screen.getByRole('textbox', { name: /^Texto/i }), 'Texto novo');
    await user.click(screen.getByRole('button', { name: /Adicionar Bloco/i }));

    await waitFor(() => {
      expect(createSpy).toHaveBeenCalledWith(
        expect.objectContaining({
          type: 'text',
          title: 'Novo Capítulo',
          content: 'Texto novo',
          active: true,
        })
      );
    });

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    // Excluir bloco existente
    await user.click(screen.getByRole('button', { name: /Excluir Quem é o Samuel/i }));
    await user.click(screen.getByRole('button', { name: /^Excluir$/i }));

    await waitFor(() => {
      expect(deleteSpy).toHaveBeenCalledWith('b-1');
    });
  });
});
