import React from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it } from 'vitest';
import theme from '../../theme/theme';
import PasswordField from './PasswordField';

describe('PasswordField', () => {
  it('alterna entre ocultar e mostrar a senha ao clicar no visor', async () => {
    const user = userEvent.setup();
    render(
      <ThemeProvider theme={theme}>
        <PasswordField label="Senha" defaultValue="segredo123" />
      </ThemeProvider>
    );

    const input = screen.getByLabelText(/^Senha$/i);
    expect(input).toHaveAttribute('type', 'password');

    await user.click(screen.getByRole('button', { name: /Mostrar senha/i }));
    expect(input).toHaveAttribute('type', 'text');

    await user.click(screen.getByRole('button', { name: /Ocultar senha/i }));
    expect(input).toHaveAttribute('type', 'password');
  });
});
