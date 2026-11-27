import React from 'react';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { ThemeProvider } from '@mui/material';
import { describe, expect, it } from 'vitest';
import theme from '../../theme/theme';
import PhotoGallery from './PhotoGallery';

describe('PhotoGallery — Grade de Fotos & Lightbox', () => {
  it('renderiza múltiplas fotos em grade e abre o lightbox ao clicar', async () => {
    const user = userEvent.setup();
    const images = [
      { id: 'i1', title: 'Foto 1', content: 'https://exemplo.com/1.jpg' },
      { id: 'i2', title: 'Foto 2', content: 'https://exemplo.com/2.jpg' },
      { id: 'i3', title: 'Foto 3', content: 'https://exemplo.com/3.jpg' },
    ];

    render(
      <ThemeProvider theme={theme}>
        <PhotoGallery images={images} />
      </ThemeProvider>
    );

    expect(screen.getByRole('img', { name: 'Foto 1' })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Foto 2' })).toBeInTheDocument();
    expect(screen.getByRole('img', { name: 'Foto 3' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: /Ampliar foto Foto 1/i }));
    expect(screen.getByRole('button', { name: /Fechar visualização/i })).toBeInTheDocument();
  });
});
