import React from 'react';
import { render, screen } from '@testing-library/react';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it } from 'vitest';
import theme from '../../theme/theme';
import MediaBlock, { toEmbedVideoUrl } from './MediaBlock';

function renderWithTheme(ui) {
  return render(<ThemeProvider theme={theme}>{ui}</ThemeProvider>);
}

describe('MediaBlock', () => {
  it('renderiza bloco de texto com título e conteúdo', () => {
    renderWithTheme(
      <MediaBlock block={{ id: '1', type: 'text', title: 'História', content: 'Texto sobre Samuel' }} />
    );
    expect(screen.getByText('História')).toBeInTheDocument();
    expect(screen.getByText('Texto sobre Samuel')).toBeInTheDocument();
  });

  it('renderiza bloco de imagem a partir de URL externa', () => {
    renderWithTheme(
      <MediaBlock block={{ id: '2', type: 'image', title: 'Foto', content: 'https://exemplo.com/foto.jpg' }} />
    );
    const img = screen.getByRole('img', { name: 'Foto' });
    expect(img).toHaveAttribute('src', 'https://exemplo.com/foto.jpg');
  });

  it('converte URL do YouTube para embed e renderiza iframe', () => {
    expect(toEmbedVideoUrl('https://www.youtube.com/watch?v=abc123')).toBe('https://www.youtube.com/embed/abc123');
    expect(toEmbedVideoUrl('https://youtu.be/xyz789')).toBe('https://www.youtube.com/embed/xyz789');

    renderWithTheme(
      <MediaBlock block={{ id: '3', type: 'video', title: 'Vídeo Samuel', content: 'https://www.youtube.com/watch?v=abc123' }} />
    );
    const iframe = screen.getByTitle('Vídeo Samuel');
    expect(iframe).toHaveAttribute('src', 'https://www.youtube.com/embed/abc123');
  });

  it('renderiza player <video> nativo para vídeos enviados via upload (/uploads/*.mp4)', () => {
    const { container } = renderWithTheme(
      <MediaBlock block={{ id: '4', type: 'video', title: 'Vídeo Local', content: '/uploads/clip.mp4' }} />
    );
    const video = container.querySelector('video');
    expect(video).toBeTruthy();
    expect(video).toHaveAttribute('src', '/uploads/clip.mp4');
  });
});
