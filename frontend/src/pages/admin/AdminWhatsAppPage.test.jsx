import React from 'react';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { AuthProvider } from '../../contexts/AuthContext';
import { NotificationProvider } from '../../contexts/NotificationContext';
import AdminWhatsAppPage from './AdminWhatsAppPage';
import * as api from '../../services/api';

describe('AdminWhatsAppPage (/admin/whatsapp)', () => {
  it('exibe QR Code de pareamento quando pendente e permite reenviar comprovante quando conectado', async () => {
    const user = userEvent.setup();
    vi.spyOn(api, 'getAdminWhatsAppStatus')
      .mockResolvedValueOnce({
        whatsapp: {
          status: 'qr_pending',
          connected: false,
          qr_code_base64: 'iVBORw0KGgo=',
        },
        receipts: [],
      })
      .mockResolvedValue({
        whatsapp: {
          status: 'connected',
          connected: true,
          phone: '5511999990000',
        },
        receipts: [
          {
            id: 'rc-1',
            number: 14,
            raffle_title: '1º Sorteio Solidário',
            buyer_name: 'Maria Silva',
            buyer_whatsapp: '11988887777',
            whatsapp_status: 'failed',
          },
        ],
      });

    const resendSpy = vi.spyOn(api, 'resendAdminReceiptWhatsApp').mockResolvedValueOnce({
      message: 'Comprovante reenviado!',
    });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <AuthProvider initialUser={{ id: 'adm-1', name: 'Admin', role: 'admin' }}>
            <MemoryRouter initialEntries={['/admin/whatsapp']}>
              <Routes>
                <Route path="/admin/whatsapp" element={<AdminWhatsAppPage />} />
              </Routes>
            </MemoryRouter>
          </AuthProvider>
        </NotificationProvider>
      </ThemeProvider>
    );

    await waitFor(() => {
      expect(screen.getByAltText(/QR Code de pareamento do WhatsApp/i)).toBeInTheDocument();
    });

    // Atualiza status para conectado e testa botão Reenviar
    await user.click(screen.getByRole('button', { name: /Atualizar/i }));

    await waitFor(() => {
      expect(screen.getByText('Conectado')).toBeInTheDocument();
      expect(screen.getByText('Maria Silva')).toBeInTheDocument();
    });

    await user.click(screen.getByRole('button', { name: /Reenviar/i }));
    await waitFor(() => {
      expect(resendSpy).toHaveBeenCalledWith('rc-1');
    });
  });
});
