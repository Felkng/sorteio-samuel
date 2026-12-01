import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminUsersPage from './AdminUsersPage';
import * as api from '../../services/api';

describe('AdminUsersPage (/admin/usuarios)', () => {
  it('lista usuários e permite ao admin editar informações incluindo CPF', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getAdminUsers').mockResolvedValue({
      users: [
        {
          id: 'u-1',
          name: 'Maria Silva',
          cpf: '52998224725',
          whatsapp: '11999998888',
          email: 'maria@teste.com',
          role: 'user',
        },
      ],
    });
    const updateSpy = vi.spyOn(api, 'updateAdminUser').mockResolvedValueOnce({
      message: 'Usuário atualizado com sucesso',
      user: {
        id: 'u-1',
        name: 'Maria Souza',
        cpf: '15350946056',
        whatsapp: '(11) 99999-8888',
        email: 'maria@teste.com',
        role: 'user',
      },
    });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'adm-1', name: 'Admin', role: 'admin' }}>
            <MemoryRouter initialEntries={['/admin/usuarios']}>
              <Routes>
                <Route path="/admin/usuarios" element={<AdminUsersPage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByText('Maria Silva')).toBeInTheDocument();
      expect(screen.getByText('529.982.247-25')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Editar/i }));

    const cpfInput = screen.getByLabelText(/CPF/i);
    await user.clear(cpfInput);
    await user.type(cpfInput, '15350946056');
    expect(cpfInput).toHaveValue('153.509.460-56');

    const nameInput = screen.getByLabelText(/Nome completo/i);
    await user.clear(nameInput);
    await user.type(nameInput, 'Maria Souza');

    await user.click(screen.getByRole('button', { name: /Salvar Alterações/i }));

    await waitFor(() => {
      expect(updateSpy).toHaveBeenCalledWith('u-1', {
        name: 'Maria Souza',
        cpf: '153.509.460-56',
        email: 'maria@teste.com',
        whatsapp: '(11) 99999-8888',
        role: 'user',
      });
    });
  });
});
