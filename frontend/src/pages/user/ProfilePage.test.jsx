import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { ThemeModeProvider } from '../../contexts/ThemeModeContext';
import { AuthProvider } from '../../contexts/AuthContext';
import ProfilePage from './ProfilePage';
import * as api from '../../services/api';

describe('ProfilePage (/perfil)', () => {
  it('exibe dados do usuário logado e lista participações na aba correspondente', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getMe').mockResolvedValueOnce({
      user: {
        id: 'u1',
        name: 'Carlos Mendes',
        cpf: '52998224725',
        email: 'carlos@teste.com',
        whatsapp: '11999990000',
        role: 'user',
      },
      tickets: [
        { id: 'res-1', number: 15, amount: 1.0, status: 'paid' },
      ],
    });

    render(
      <ThemeModeProvider initialMode="light">
        <AuthProvider initialUser={{ id: 'u1', name: 'Carlos Mendes', cpf: '52998224725', email: 'carlos@teste.com', whatsapp: '11999990000' }}>
          <MemoryRouter initialEntries={['/perfil']}>
            <Routes>
              <Route path="/perfil" element={<ProfilePage />} />
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </ThemeModeProvider>
    );

    await waitFor(() => {
      expect(screen.getByDisplayValue('Carlos Mendes')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('tab', { name: /Minhas Participações/i }));
    expect(screen.getByText('Bilhete #15')).toBeInTheDocument();
  });
});
