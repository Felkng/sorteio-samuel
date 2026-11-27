import React, { useState } from 'react';
import {
  Box,
  Dialog,
  DialogContent,
  Grid,
  IconButton,
  Typography,
} from '@mui/material';
import CloseIcon from '@mui/icons-material/Close';

export default function PhotoGallery({ images = [] }) {
  const [selected, setSelected] = useState(null);

  if (!images.length) return null;

  return (
    <>
      <Grid container spacing={2}>
        {images.map((img, index) => {
          // Layout estilo Bento Grid responsivo: primeira imagem maior quando há 3+ fotos
          const isFeatured = images.length >= 3 && index === 0;
          const mdCols = images.length === 1 ? 12 : isFeatured ? 8 : images.length === 2 ? 6 : 4;
          const itemHeight = isFeatured ? { xs: 240, md: 360 } : { xs: 200, md: images.length >= 3 && index === 1 ? 360 : 250 };

          return (
            <Grid item xs={12} sm={images.length === 1 ? 12 : 6} md={mdCols} key={img.id || index}>
              <Box
                role="button"
                tabIndex={0}
                aria-label={`Ampliar foto ${img.title || index + 1}`}
                onClick={() => setSelected(img)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' || e.key === ' ') {
                    e.preventDefault();
                    setSelected(img);
                  }
                }}
                sx={{
                  position: 'relative',
                  height: itemHeight,
                  borderRadius: 3,
                  overflow: 'hidden',
                  cursor: 'pointer',
                  bgcolor: 'action.hover',
                  border: '1px solid',
                  borderColor: 'divider',
                  '&:hover img': {
                    transform: 'scale(1.05)',
                  },
                  '&:hover .photo-caption': {
                    opacity: 1,
                  },
                }}
              >
                <Box
                  component="img"
                  src={img.content}
                  alt={img.title || 'Foto da história do Samuel'}
                  loading="lazy"
                  sx={{
                    width: '100%',
                    height: '100%',
                    objectFit: 'cover',
                    display: 'block',
                    transition: 'transform 0.55s cubic-bezier(0.22, 1, 0.36, 1)',
                  }}
                />

                {img.title && (
                  <Box
                    className="photo-caption"
                    sx={{
                      position: 'absolute',
                      inset: 0,
                      display: 'flex',
                      alignItems: 'flex-end',
                      p: 2.5,
                      background: 'linear-gradient(to top, rgba(17,24,39,0.68) 0%, rgba(17,24,39,0.0) 55%)',
                      opacity: { xs: 1, md: 0.85 },
                      transition: 'opacity 0.3s ease',
                    }}
                  >
                    <Typography variant="subtitle2" sx={{ color: '#ffffff', fontWeight: 600 }}>
                      {img.title}
                    </Typography>
                  </Box>
                )}
              </Box>
            </Grid>
          );
        })}
      </Grid>

      {/* Lightbox Modal */}
      <Dialog
        open={Boolean(selected)}
        onClose={() => setSelected(null)}
        maxWidth="md"
        fullWidth
        PaperProps={{
          sx: {
            borderRadius: 3,
            overflow: 'hidden',
            bgcolor: '#111827',
            color: '#ffffff',
          },
        }}
      >
        <IconButton
          aria-label="Fechar visualização"
          onClick={() => setSelected(null)}
          sx={{
            position: 'absolute',
            top: 12,
            right: 12,
            zIndex: 2,
            bgcolor: 'rgba(17, 24, 39, 0.6)',
            color: '#ffffff',
            '&:hover': { bgcolor: 'rgba(17, 24, 39, 0.85)' },
          }}
        >
          <CloseIcon />
        </IconButton>
        {selected && (
          <DialogContent sx={{ p: 0 }}>
            <Box
              component="img"
              src={selected.content}
              alt={selected.title || 'Foto ampliada'}
              sx={{
                width: '100%',
                maxHeight: '75vh',
                objectFit: 'contain',
                display: 'block',
                bgcolor: '#000000',
              }}
            />
            {selected.title && (
              <Box sx={{ p: 2.5 }}>
                <Typography variant="subtitle1" fontWeight={600}>
                  {selected.title}
                </Typography>
              </Box>
            )}
          </DialogContent>
        )}
      </Dialog>
    </>
  );
}
