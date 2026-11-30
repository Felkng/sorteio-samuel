import React from 'react';
import { render, screen, act } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../theme/theme';
import { NotificationProvider, useNotification } from './NotificationContext';

function TriggerButtons() {
  const { notifySuccess, notifyError } = useNotification();
  return (
    <div>
      <button onClick={() => notifySuccess('Senha alterada com sucesso!', { duration: 3000 })}>
        Sucesso
      </button>
      <button onClick={() => notifyError('Erro ao salvar!', { duration: 3000 })}>
        Erro
      </button>
    </div>
  );
}

describe('NotificationContext — Notificações Flutuantes', () => {
  it('renderiza notificação flutuante no canto inferior direito e permite fechar manualmente', async () => {
    const user = userEvent.setup();
    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <TriggerButtons />
        </NotificationProvider>
      </ThemeProvider>
    );

    await user.click(screen.getByRole('button', { name: 'Sucesso' }));
    expect(screen.getByRole('alert')).toHaveTextContent('Senha alterada com sucesso!');

    await user.click(screen.getByRole('button', { name: /Fechar notificação/i }));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('remove a notificação automaticamente após o temporizador expirar', () => {
    vi.useFakeTimers();
    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <TriggerButtons />
        </NotificationProvider>
      </ThemeProvider>
    );

    act(() => {
      screen.getByRole('button', { name: 'Erro' }).click();
    });
    expect(screen.getByRole('alert')).toHaveTextContent('Erro ao salvar!');

    act(() => {
      vi.advanceTimersByTime(3100);
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    vi.useRealTimers();
  });
});
