import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';
import { ThemeModeProvider } from '../../contexts/ThemeModeContext';
import { AuthProvider } from '../../contexts/AuthContext';
import RegisterPage from './RegisterPage';
import * as api from '../../services/api';

describe('RegisterPage (/cadastro)', () => {
  it('formata CPF e WhatsApp com DDD entre parênteses, valida confirmação de senha e redireciona para /sorteios', async () => {
    const user = userEvent.setup();
    const registerSpy = vi.spyOn(api, 'registerUser').mockResolvedValueOnce({
      token: 'jwt-456',
      user: { id: 'u2', name: 'Ana Paula', email: 'ana@teste.com', role: 'user' },
    });

    render(
      <ThemeModeProvider initialMode="light">
        <AuthProvider initialUser={null}>
          <MemoryRouter initialEntries={['/cadastro']}>
            <Routes>
              <Route path="/cadastro" element={<RegisterPage />} />
              <Route path="/sorteios" element={<div>Lista de Sorteios</div>} />
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </ThemeModeProvider>
    );

    await user.type(screen.getByLabelText(/Nome completo/i), 'Ana Paula');
    await user.type(screen.getByLabelText(/CPF/i), '52998224725');
    expect(screen.getByLabelText(/CPF/i)).toHaveValue('529.982.247-25');

    const whatsInput = screen.getByLabelText(/WhatsApp com DDD/i);
    await user.type(whatsInput, '11988887777');
    expect(whatsInput).toHaveValue('(11) 98888-7777');

    await user.type(screen.getByLabelText(/E-mail/i), 'ana@teste.com');
    await user.type(screen.getByLabelText(/^Senha/i), 'minhaSenha123');
    await user.type(screen.getByLabelText(/Confirmar senha/i), 'minhaSenha123');
    await user.click(screen.getByRole('button', { name: /Cadastrar e Entrar/i }));

    await waitFor(() => {
      expect(registerSpy).toHaveBeenCalledTimes(1);
      expect(screen.getByText('Lista de Sorteios')).toBeInTheDocument();
    });
  });

  it('bloqueia cadastro quando o e-mail não contém @ ou as senhas não conferem', async () => {
    const user = userEvent.setup();
    render(
      <ThemeModeProvider initialMode="light">
        <AuthProvider initialUser={null}>
          <MemoryRouter initialEntries={['/cadastro']}>
            <RegisterPage />
          </MemoryRouter>
        </AuthProvider>
      </ThemeModeProvider>
    );

    await user.type(screen.getByLabelText(/Nome completo/i), 'Ana Paula');
    await user.type(screen.getByLabelText(/CPF/i), '52998224725');
    await user.type(screen.getByLabelText(/WhatsApp com DDD/i), '11988887777');
    await user.type(screen.getByLabelText(/E-mail/i), 'anateste.com');
    await user.type(screen.getByLabelText(/^Senha/i), 'minhaSenha123');
    await user.type(screen.getByLabelText(/Confirmar senha/i), 'outraSenha999');
    await user.click(screen.getByRole('button', { name: /Cadastrar e Entrar/i }));

    expect(screen.getByText(/e-mail válido contendo @/i)).toBeInTheDocument();
    expect(screen.getByText(/As senhas não conferem/i)).toBeInTheDocument();
  });
});
