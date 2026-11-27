import React from 'react';
import { Box, Card, CardContent, CardMedia, Typography } from '@mui/material';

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

export default function MediaBlock({ block }) {
  if (!block) return null;

  if (block.type === 'image') {
    return (
      <Card elevation={0} sx={{ border: '1px solid', borderColor: 'divider', overflow: 'hidden' }}>
        <CardMedia
          component="img"
          image={block.content}
          alt={block.title || 'Imagem da história do Samuel'}
          sx={{ maxHeight: 460, objectFit: 'cover' }}
        />
        {block.title && (
          <CardContent sx={{ bgcolor: 'secondary.main', color: 'secondary.contrastText', py: 1.5 }}>
            <Typography variant="subtitle1" fontWeight={600}>
              {block.title}
            </Typography>
          </CardContent>
        )}
      </Card>
    );
  }

  if (block.type === 'video') {
    const embedUrl = toEmbedVideoUrl(block.content);
    return (
      <Card elevation={0} sx={{ border: '1px solid', borderColor: 'divider', overflow: 'hidden' }}>
        {block.title && (
          <CardContent sx={{ pb: 1 }}>
            <Typography variant="h6">{block.title}</Typography>
          </CardContent>
        )}
        <Box sx={{ position: 'relative', paddingTop: '56.25%', bgcolor: '#000' }}>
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
      </Card>
    );
  }

  // Default: text block
  return (
    <Card elevation={0} sx={{ border: '1px solid', borderColor: 'divider', p: 1 }}>
      <CardContent>
        {block.title && (
          <Typography variant="h5" color="primary.dark" gutterBottom>
            {block.title}
          </Typography>
        )}
        <Typography variant="body1" color="text.secondary" sx={{ whiteSpace: 'pre-line', lineHeight: 1.75 }}>
          {block.content}
        </Typography>
      </CardContent>
    </Card>
  );
}
