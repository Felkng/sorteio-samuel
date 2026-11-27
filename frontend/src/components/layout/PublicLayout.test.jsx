import React from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { ThemeModeProvider } from '../../contexts/ThemeModeContext';
import PublicLayout from './PublicLayout';

describe('PublicLayout — Navbar Transparente e Modo Escuro', () => {
  it('renderiza a barra transparente, sem footer, e alterna modo escuro com persistência', async () => {
    const user = userEvent.setup();
    window.localStorage.clear();

    render(
      <ThemeModeProvider initialMode="light">
        <MemoryRouter initialEntries={['/']}>
          <PublicLayout>
            <div>Conteúdo teste</div>
          </PublicLayout>
        </MemoryRouter>
      </ThemeModeProvider>
    );

    const header = screen.getByRole('banner');
    expect(header).toHaveStyle({ backgroundColor: 'rgba(0, 0, 0, 0)' });

    expect(screen.getByRole('link', { name: 'História' })).toHaveAttribute('href', '/');
    expect(screen.getByRole('link', { name: 'Sorteios' })).toHaveAttribute('href', '/sorteios');
    expect(screen.getByText('Conteúdo teste')).toBeInTheDocument();
    expect(screen.queryByRole('contentinfo')).not.toBeInTheDocument();

    const toggleBtn = screen.getByRole('button', { name: /Alternar modo escuro/i });
    await user.click(toggleBtn);
    expect(window.localStorage.getItem('sorteio_samuel_theme_mode')).toBe('dark');
  });
});
