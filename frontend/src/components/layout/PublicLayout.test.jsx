import React from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { ThemeModeProvider } from '../../contexts/ThemeModeContext';
import { AuthProvider } from '../../contexts/AuthContext';
import PublicLayout from './PublicLayout';

describe('PublicLayout — Navbar Transparente, Modo Escuro e Auth', () => {
  it('renderiza barra transparente, link Entrar quando deslogado e alterna modo escuro', async () => {
    const user = userEvent.setup();
    window.localStorage.clear();

    render(
      <ThemeModeProvider initialMode="light">
        <AuthProvider initialUser={null}>
          <MemoryRouter initialEntries={['/']}>
            <PublicLayout>
              <div>Conteúdo teste</div>
            </PublicLayout>
          </MemoryRouter>
        </AuthProvider>
      </ThemeModeProvider>
    );

    const header = screen.getByRole('banner');
    expect(header).toHaveStyle({ backgroundColor: 'rgba(0, 0, 0, 0)' });

    const brandLink = screen.getByRole('link', { name: 'Ajude Samuel' });
    expect(brandLink).toHaveAttribute('href', '/');
    expect(screen.getByTestId('brand-dove-icon')).toBeInTheDocument();
    expect(screen.getByText('Ajude')).toBeInTheDocument();
    expect(screen.getByText('Samuel')).toBeInTheDocument();

    expect(screen.getByRole('link', { name: 'História' })).toHaveAttribute('href', '/');
    expect(screen.getByRole('link', { name: 'Entrar' })).toHaveAttribute('href', '/login');
    expect(screen.getByRole('link', { name: 'Sorteios' })).toHaveAttribute('href', '/sorteios');
    expect(screen.queryByRole('contentinfo')).not.toBeInTheDocument();

    const toggleBtn = screen.getByRole('button', { name: /Alternar modo escuro/i });
    await user.click(toggleBtn);
    expect(window.localStorage.getItem('sorteio_samuel_theme_mode')).toBe('dark');
  });

  it('exibe primeiro nome do usuário linkando para /perfil quando autenticado', () => {
    render(
      <ThemeModeProvider initialMode="light">
        <AuthProvider initialUser={{ id: 'u1', name: 'João Ferreira' }}>
          <MemoryRouter initialEntries={['/']}>
            <PublicLayout>
              <div>Conteúdo</div>
            </PublicLayout>
          </MemoryRouter>
        </AuthProvider>
      </ThemeModeProvider>
    );

    expect(screen.getByRole('link', { name: 'João' })).toHaveAttribute('href', '/perfil');
    expect(screen.queryByRole('link', { name: 'Entrar' })).not.toBeInTheDocument();
  });
});
