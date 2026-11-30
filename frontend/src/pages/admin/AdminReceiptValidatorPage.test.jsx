import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminReceiptValidatorPage from './AdminReceiptValidatorPage';
import * as api from '../../services/api';

vi.mock('../../components/common/QrScanner', () => ({
  default: ({ active, onScan }) =>
    active ? (
      <button type="button" onClick={() => onScan('deadbeef1234')}>
        Simular Leitura QR
      </button>
    ) : null,
}));

function renderValidator(initialUser) {
  return render(
    <ThemeProvider theme={theme}>
      <NotificationProvider>
        <AuthProvider initialUser={initialUser}>
          <MemoryRouter initialEntries={['/admin/validar']}>
            <Routes>
              <Route path="/admin/validar" element={<AdminReceiptValidatorPage />} />
              <Route path="/login" element={<div>Tela de Login</div>} />
            </Routes>
          </MemoryRouter>
        </AuthProvider>
      </NotificationProvider>
    </ThemeProvider>
  );
}

describe('AdminReceiptValidatorPage (/admin/validar)', () => {
  it('bloqueia acesso para usuário comum (não admin)', () => {
    renderValidator({ id: 'u1', name: 'Carlos', role: 'user' });
    expect(screen.getByText(/Acesso restrito/i)).toBeInTheDocument();
  });

  it('permite ao admin validar comprovante autêntico via leitura de câmera ou manual', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'validateAdminReceipt').mockResolvedValueOnce({
      valid: true,
      receipt: {
        id: 'rc-1',
        number: 7,
        auth_hash: 'deadbeef1234',
        issued_at: '2026-11-30T18:00:00Z',
      },
      raffle: { id: 'raffle-samuel-01', title: '1º Sorteio Solidário' },
      buyer: {
        name: 'Maria Silva',
        cpf: '52998224725',
        whatsapp: '11999998888',
        email: 'maria@teste.com',
      },
    });

    renderValidator({ id: 'adm-1', name: 'Admin', role: 'admin' });

    await user.click(screen.getByRole('button', { name: /Ativar Câmera/i }));
    await user.click(screen.getByRole('button', { name: /Simular Leitura QR/i }));

    await waitFor(() => {
      expect(screen.getByText('Comprovante Autêntico')).toBeInTheDocument();
      expect(screen.getByText(/Maria Silva/i)).toBeInTheDocument();
      expect(screen.getByText('Número #7')).toBeInTheDocument();
    });
  });

  it('exibe alerta de comprovante inválido quando o hash não é autêntico', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'validateAdminReceipt').mockResolvedValueOnce({
      valid: false,
      reason: 'comprovante não encontrado na base oficial',
    });

    renderValidator({ id: 'adm-1', name: 'Admin', role: 'admin' });

    await user.type(screen.getByLabelText(/Código SHA-256 do Comprovante/i), 'hashinvalido');
    await user.click(screen.getByRole('button', { name: /^Validar$/i }));

    await waitFor(() => {
      expect(screen.getByText('Comprovante Inválido')).toBeInTheDocument();
    });
  });
});
