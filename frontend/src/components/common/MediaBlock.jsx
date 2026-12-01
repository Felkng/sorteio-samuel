import React from 'react';
import { Box, Typography } from '@mui/material';

export function toEmbedVideoUrl(url) {
  if (!url) return '';
  try {
    const parsed = new URL(url);
    if (parsed.hostname.includes('youtube.com') && parsed.searchParams.get('v')) {
      return `https://www.youtube.com/embed/${parsed.searchParams.get('v')}`;
    }
    if (parsed.hostname === 'youtu.be') {
      const id = parsed.pathname.replace('/', '');
      return `https://www.youtube.com/embed/${id}`;
    }
    if (parsed.hostname.includes('vimeo.com')) {
      const id = parsed.pathname.split('/').filter(Boolean).pop();
      return `https://player.vimeo.com/video/${id}`;
    }
    return url;
  } catch {
    return url;
  }
}

export function isDirectVideoUrl(url) {
  if (!url) return false;
  return url.startsWith('/uploads/') || /\.(mp4|webm|mov)(\?.*)?$/i.test(url);
}

export default function MediaBlock({ block }) {
  if (!block) return null;

  if (block.type === 'image') {
    return (
      <Box
        sx={{
          borderRadius: 3,
          overflow: 'hidden',
          border: '1px solid',
          borderColor: 'divider',
        }}
      >
        <Box
          component="img"
          src={block.content}
          alt={block.title || 'Imagem da história do Samuel'}
          sx={{ width: '100%', maxHeight: 460, objectFit: 'cover', display: 'block' }}
        />
        {block.title && (
          <Box sx={{ px: 2.5, py: 1.5, bgcolor: 'background.paper' }}>
            <Typography variant="subtitle2" color="text.secondary" fontWeight={500}>
              {block.title}
            </Typography>
          </Box>
        )}
      </Box>
    );
  }

  if (block.type === 'video') {
    const isDirect = isDirectVideoUrl(block.content);
    const embedUrl = isDirect ? block.content : toEmbedVideoUrl(block.content);
    return (
      <Box>
        {block.title && (
          <Typography variant="h5" gutterBottom sx={{ mb: 2 }}>
            {block.title}
          </Typography>
        )}
        {isDirect ? (
          <Box
            sx={{
              borderRadius: 2,
              overflow: 'hidden',
              bgcolor: '#111827',
              border: '1px solid',
              borderColor: 'divider',
            }}
          >
            <Box
              component="video"
              src={block.content}
              controls
              sx={{ width: '100%', maxHeight: 520, display: 'block' }}
            />
          </Box>
        ) : (
          <Box
            sx={{
              position: 'relative',
              paddingTop: '56.25%',
              borderRadius: 2,
              overflow: 'hidden',
              bgcolor: '#111827',
              boxShadow: '0 20px 45px -20px rgba(17, 24, 39, 0.22)',
            }}
          >
            <Box
              component="iframe"
              src={embedUrl}
              title={block.title || 'Vídeo da história do Samuel'}
              allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
              allowFullScreen
              sx={{
                position: 'absolute',
                top: 0,
                left: 0,
                width: '100%',
                height: '100%',
                border: 0,
              }}
            />
          </Box>
        )}
      </Box>
    );
  }

  // Bloco de texto editorial minimalista
  return (
    <Box
      sx={{
        pl: { xs: 2.5, md: 3.5 },
        borderLeft: '3px solid',
        borderColor: 'primary.main',
      }}
    >
      {block.title && (
        <Typography variant="h4" gutterBottom sx={{ fontSize: { xs: '1.5rem', md: '1.85rem' } }}>
          {block.title}
        </Typography>
      )}
      <Typography
        variant="body1"
        color="text.secondary"
        sx={{ whiteSpace: 'pre-line', fontSize: '1.08rem', lineHeight: 1.85 }}
      >
        {block.content}
      </Typography>
    </Box>
  );
}
