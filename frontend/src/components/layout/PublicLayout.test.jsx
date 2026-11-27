import React from 'react';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it } from 'vitest';
import theme from '../../theme/theme';
import PublicLayout from './PublicLayout';

describe('PublicLayout — Navbar Transparente', () => {
  it('renderiza a barra de navegação transparente e links discretos com destaque em Sorteios', () => {
    render(
      <ThemeProvider theme={theme}>
        <MemoryRouter initialEntries={['/']}>
          <PublicLayout>
            <div>Conteúdo teste</div>
          </PublicLayout>
        </MemoryRouter>
      </ThemeProvider>
    );

    const header = screen.getByRole('banner');
    expect(header).toHaveStyle({ backgroundColor: 'rgba(0, 0, 0, 0)' });

    expect(screen.getByRole('link', { name: 'História' })).toHaveAttribute('href', '/');
    expect(screen.getByRole('link', { name: 'Sorteios' })).toHaveAttribute('href', '/sorteios');
    expect(screen.getByText('Conteúdo teste')).toBeInTheDocument();
    expect(screen.queryByRole('contentinfo')).not.toBeInTheDocument();
  });
});
