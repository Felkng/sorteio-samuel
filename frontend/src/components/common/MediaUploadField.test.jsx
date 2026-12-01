import React from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it, vi } from 'vitest';
import theme from '../../theme/theme';
import { NotificationProvider } from '../../contexts/NotificationContext';
import MediaUploadField from './MediaUploadField';
import * as api from '../../services/api';

describe('MediaUploadField', () => {
  it('faz upload de imagem selecionada e rejeita arquivo acima de 15MB', async () => {
    const onChange = vi.fn();
    const uploadSpy = vi.spyOn(api, 'uploadAdminMedia').mockResolvedValueOnce({
      url: '/uploads/premio.png',
      type: 'image',
    });

    render(
      <ThemeProvider theme={theme}>
        <NotificationProvider>
          <MediaUploadField value={[]} onChange={onChange} />
        </NotificationProvider>
      </ThemeProvider>
    );

    const input = screen.getByTestId('media-file-input');
    const validFile = new File(['png-bytes'], 'premio.png', { type: 'image/png' });
    fireEvent.change(input, { target: { files: [validFile] } });

    await waitFor(() => {
      expect(uploadSpy).toHaveBeenCalledWith(validFile);
      expect(onChange).toHaveBeenCalledWith([{ url: '/uploads/premio.png', type: 'image' }]);
    });

    // Arquivo > 15MB deve ser bloqueado no cliente sem chamar API
    const hugeFile = new File(['x'], 'grande.mp4', { type: 'video/mp4' });
    Object.defineProperty(hugeFile, 'size', { value: 16 * 1024 * 1024 });
    fireEvent.change(input, { target: { files: [hugeFile] } });

    await waitFor(() => {
      expect(screen.getByText(/excede o limite de 15 MB/i)).toBeInTheDocument();
    });
    expect(uploadSpy).toHaveBeenCalledTimes(1);
  });
});
