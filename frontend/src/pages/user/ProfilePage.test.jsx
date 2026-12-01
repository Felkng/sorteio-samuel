import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { ThemeModeProvider } from '../../contexts/ThemeModeContext';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import ProfilePage from './ProfilePage';
import * as api from '../../services/api';

describe('ProfilePage (/perfil)', () => {
  it('abre direto em Minhas Participações com comprovantes e permite editar Meus Dados na segunda aba', async () => {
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
      receipts: [
        {
          id: 'rc-1',
          raffle_id: 'raffle-samuel-01',
          raffle_title: '1º Sorteio Solidário',
          number: 22,
          buyer_name: 'Carlos Mendes',
          buyer_cpf: '52998224725',
          auth_hash: 'abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890',
          issued_at: '2026-11-30T18:00:00Z',
        },
      ],
    });

    render(
      <ThemeModeProvider initialMode="light">
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'u1', name: 'Carlos Mendes', cpf: '52998224725', email: 'carlos@teste.com', whatsapp: '11999990000' }}>
            <MemoryRouter initialEntries={['/perfil']}>
              <Routes>
                <Route path="/perfil" element={<ProfilePage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeModeProvider>
    );

    // Já abre diretamente nas participações e comprovantes (aba padrão)
    await waitFor(() => {
      expect(screen.getByText('1º Sorteio Solidário')).toBeInTheDocument();
      expect(screen.getByText('Bilhete #22')).toBeInTheDocument();
      expect(screen.getByText('Bilhete #15')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Ver Comprovante/i }));
    await waitFor(() => {
      expect(screen.getByText('Comprovante Oficial')).toBeInTheDocument();
      expect(screen.getByText('abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Fechar/i }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });

    // Alterna para Meus Dados e confere formulário preenchido
    await user.click(screen.getByRole('tab', { name: /Meus Dados/i }));
    expect(screen.getByDisplayValue('Carlos Mendes')).toBeInTheDocument();
  });
});
