import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { ThemeModeProvider } from '../../contexts/ThemeModeContext';
import { AuthProvider } from '../../contexts/AuthContext';
import LoginPage from './LoginPage';
import * as api from '../../services/api';

describe('LoginPage (/login)', () => {
  it('autentica usuário por E-mail ou CPF e redireciona para a rota de origem', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'loginUser').mockResolvedValueOnce({
      token: 'jwt-123',
      user: { id: 'u1', name: 'Samuel Silva', email: 'samuel@teste.com', role: 'user' },
    });

    render(
      <ThemeModeProvider initialMode="light">
        <AuthProvider initialUser={null}>
          <MemoryRouter initialEntries={[{ pathname: '/login', state: { from: '/sorteios/raffle-samuel-01' } }]}>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/sorteios/raffle-samuel-01" element={<div>Página do Sorteio</div>} />
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </ThemeModeProvider>
    );

    await user.type(screen.getByLabelText(/E-mail ou CPF/i), '52998224725');
    await user.type(screen.getByLabelText(/Senha/i), 'secret123');
    await user.click(screen.getByRole('button', { name: /^Entrar$/i }));

    await waitFor(() => {
      expect(screen.getByText('Página do Sorteio')).toBeInTheDocument();
    });
  });
});
