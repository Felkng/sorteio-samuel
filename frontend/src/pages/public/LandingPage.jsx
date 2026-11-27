import React, { useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Stack,
  Typography,
} from '@mui/material';
import { keyframes } from '@mui/system';
import ArrowForwardIcon from '@mui/icons-material/ArrowForward';
import { Link as RouterLink } from 'react-router-dom';
import { getLandingBlocks } from '../../services/api';
import MediaBlock from '../../components/common/MediaBlock';
import PhotoGallery from '../../components/common/PhotoGallery';
import AnimatedReveal from '../../components/common/AnimatedReveal';

const fadeUp = keyframes`
  from {
    opacity: 0;
    transform: translateY(18px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
`;

const pulseSoft = keyframes`
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.45;
    transform: scale(1.25);
  }
`;

function groupContentBlocks(blocks) {
  const sections = [];
  let imageBuffer = [];

  const flushImages = () => {
    if (imageBuffer.length > 0) {
      sections.push({ kind: 'gallery', key: `gallery-${imageBuffer[0].id}`, images: imageBuffer });
      imageBuffer = [];
    }
  };

  blocks.forEach((block) => {
    if (block.type === 'image') {
      imageBuffer.push(block);
    } else {
      flushImages();
      sections.push({ kind: 'single', key: block.id, block });
    }
  });
  flushImages();

  return sections;
}

export default function LandingPage() {
  const [blocks, setBlocks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    getLandingBlocks()
      .then((data) => {
        if (active) setBlocks(data.blocks || []);
      })
      .catch((err) => {
        if (active) setError(err.message || 'Não foi possível carregar a história.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  const sections = useMemo(() => groupContentBlocks(blocks), [blocks]);

  return (
    <Box sx={{ position: 'relative', overflow: 'hidden' }}>
      {/* Halo radial muito sutil usando a cor secundária sem poluir */}
      <Box
        aria-hidden="true"
        sx={{
          position: 'absolute',
          top: -120,
          left: '50%',
          transform: 'translateX(-50%)',
          width: { xs: 420, md: 760 },
          height: { xs: 360, md: 480 },
          borderRadius: '50%',
          background: (t) =>
            t.palette.mode === 'dark'
              ? 'radial-gradient(circle, rgba(117, 184, 128, 0.14) 0%, rgba(11, 15, 13, 0) 70%)'
              : 'radial-gradient(circle, rgba(255, 214, 214, 0.38) 0%, rgba(255, 255, 255, 0) 70%)',
          pointerEvents: 'none',
          zIndex: 0,
        }}
      />

      {/* Hero Editorial Minimalista */}
      <Container maxWidth="md" sx={{ position: 'relative', zIndex: 1, pt: { xs: 7, md: 11 }, pb: { xs: 6, md: 9 }, textAlign: 'center' }}>
        <Box
          sx={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: 1,
            px: 2,
            py: 0.75,
            mb: 3,
            borderRadius: 9999,
            border: '1px solid',
            borderColor: 'divider',
            bgcolor: 'background.paper',
            animation: `${fadeUp} 0.6s ease-out both`,
          }}
        >
          <Box
            sx={{
              width: 8,
              height: 8,
              borderRadius: '50%',
              bgcolor: 'primary.main',
              animation: `${pulseSoft} 2.4s ease-in-out infinite`,
            }}
          />
          <Typography variant="caption" fontWeight={600} color="text.secondary" letterSpacing="0.03em">
            CAMPANHA SOLIDÁRIA
          </Typography>
        </Box>

        <Typography
          variant="h2"
          component="h1"
          sx={{
            fontSize: { xs: '2.35rem', sm: '3.2rem', md: '3.85rem' },
            lineHeight: 1.12,
            mb: 2.5,
            animation: `${fadeUp} 0.75s ease-out 0.12s both`,
          }}
        >
          A história do{' '}
          <Box
            component="span"
            sx={{
              color: 'primary.dark',
              position: 'relative',
              display: 'inline-block',
              '&::after': {
                content: '""',
                position: 'absolute',
                left: 0,
                right: 0,
                bottom: 4,
                height: 8,
                bgcolor: 'rgba(117, 184, 128, 0.24)',
                borderRadius: 4,
                zIndex: -1,
              },
            }}
          >
            Samuel
          </Box>
        </Typography>

        <Typography
          variant="h6"
          color="text.secondary"
          fontWeight={400}
          sx={{
            maxWidth: 600,
            mx: 'auto',
            mb: 4.5,
            lineHeight: 1.65,
            fontSize: { xs: '1.02rem', md: '1.15rem' },
            animation: `${fadeUp} 0.75s ease-out 0.24s both`,
          }}
        >
          Cada gesto faz diferença. Conheça nossa jornada e participe dos sorteios solidários de forma simples e transparente.
        </Typography>

        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          spacing={2}
          justifyContent="center"
          sx={{ animation: `${fadeUp} 0.75s ease-out 0.36s both` }}
        >
          <Button
            component={RouterLink}
            to="/sorteios"
            variant="contained"
            color="primary"
            size="large"
            endIcon={<ArrowForwardIcon />}
            sx={{
              borderRadius: 9999,
              px: 4,
              py: 1.4,
              fontSize: '1rem',
              transition: 'transform 0.2s ease, background-color 0.2s ease',
              '&:hover': {
                bgcolor: 'primary.dark',
                transform: 'translateY(-2px)',
              },
              '&:hover .MuiButton-endIcon': {
                transform: 'translateX(4px)',
              },
              '& .MuiButton-endIcon': {
                transition: 'transform 0.2s ease',
              },
            }}
          >
            Ir para os Sorteios
          </Button>
        </Stack>
      </Container>

      {/* Seções dinâmicas da história (Textos, Grade de Fotos, Vídeos) */}
      <Container maxWidth="md" sx={{ position: 'relative', zIndex: 1 }}>
        {loading && (
          <Box display="flex" justifyContent="center" py={6}>
            <CircularProgress color="primary" />
          </Box>
        )}

        {error && (
          <Alert severity="error" sx={{ mb: 4 }}>
            {error}
          </Alert>
        )}

        {!loading && !error && (
          <Stack spacing={7}>
            {sections.map((section, idx) => (
              <AnimatedReveal key={section.key} delay={idx * 80}>
                {section.kind === 'gallery' ? (
                  <Box>
                    <Typography variant="overline" color="text.secondary" fontWeight={700} letterSpacing="0.08em" sx={{ display: 'block', mb: 1.5 }}>
                      GALERIA DE MOMENTOS
                    </Typography>
                    <PhotoGallery images={section.images} />
                  </Box>
                ) : (
                  <MediaBlock block={section.block} />
                )}
              </AnimatedReveal>
            ))}
          </Stack>
        )}

        {/* CTA Final Minimalista */}
        <AnimatedReveal delay={120}>
          <Box
            sx={{
              mt: 9,
              p: { xs: 4, md: 6 },
              borderRadius: 4,
              bgcolor: (t) => (t.palette.mode === 'dark' ? 'background.paper' : '#f9fafb'),
              border: '1px solid',
              borderColor: 'divider',
              textAlign: 'center',
            }}
          >
            <Typography variant="h4" gutterBottom sx={{ fontSize: { xs: '1.5rem', md: '2rem' } }}>
              Pronto para participar?
            </Typography>
            <Typography variant="body1" color="text.secondary" sx={{ maxWidth: 480, mx: 'auto', mb: 3.5 }}>
              Confira os sorteios em andamento, escolha seus números da sorte e acompanhe tudo em tempo real.
            </Typography>
            <Button
              component={RouterLink}
              to="/sorteios"
              variant="contained"
              color="primary"
              size="large"
              endIcon={<ArrowForwardIcon />}
              sx={{
                borderRadius: 9999,
                px: 4,
                py: 1.3,
              }}
            >
              Ver Sorteios Disponíveis
            </Button>
          </Box>
        </AnimatedReveal>
      </Container>
    </Box>
  );
}
