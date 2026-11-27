import React, { useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Stack,
  Typography,
} from '@mui/material';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';
import FavoriteBorderIcon from '@mui/icons-material/FavoriteBorder';
import { Link as RouterLink } from 'react-router-dom';
import { getLandingBlocks } from '../../services/api';
import MediaBlock from '../../components/common/MediaBlock';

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

  return (
    <Box>
      {/* Hero Banner */}
      <Box
        sx={{
          bgcolor: 'secondary.main',
          color: 'secondary.contrastText',
          py: { xs: 6, md: 9 },
          px: 2,
          borderBottom: '4px solid',
          borderColor: 'primary.main',
        }}
      >
        <Container maxWidth="md" sx={{ textAlign: 'center' }}>
          <FavoriteBorderIcon sx={{ fontSize: 48, color: 'primary.dark', mb: 1 }} />
          <Typography variant="h3" component="h1" gutterBottom>
            Conheça a História do Samuel
          </Typography>
          <Typography variant="h6" fontWeight={400} sx={{ mb: 4, opacity: 0.9 }}>
            Acompanhe nossa jornada e participe dos sorteios solidários para apoiar essa causa.
          </Typography>
          <Button
            component={RouterLink}
            to="/sorteios"
            variant="contained"
            color="primary"
            size="large"
            startIcon={<ConfirmationNumberIcon />}
            sx={{ px: 4, py: 1.5, fontSize: '1.05rem' }}
          >
            Ir para os Sorteios
          </Button>
        </Container>
      </Box>

      {/* Conteúdo dinâmico (textos, imagens e vídeos externos) */}
      <Container maxWidth="md" sx={{ mt: 5 }}>
        {loading && (
          <Box display="flex" justifyContent="center" py={6}>
            <CircularProgress color="primary" />
          </Box>
        )}

        {error && (
          <Alert severity="error" sx={{ mb: 3 }}>
            {error}
          </Alert>
        )}

        {!loading && !error && (
          <Stack spacing={4}>
            {blocks.map((block) => (
              <MediaBlock key={block.id} block={block} />
            ))}
          </Stack>
        )}

        {/* CTA final */}
        <Box
          sx={{
            mt: 6,
            p: 4,
            borderRadius: 3,
            bgcolor: 'primary.main',
            color: 'primary.contrastText',
            textAlign: 'center',
          }}
        >
          <Typography variant="h5" gutterBottom>
            Quer ajudar e ainda concorrer a prêmios?
          </Typography>
          <Typography variant="body1" sx={{ mb: 3, opacity: 0.95 }}>
            Veja os sorteios disponíveis agora e escolha seus números da sorte.
          </Typography>
          <Button
            component={RouterLink}
            to="/sorteios"
            variant="contained"
            color="secondary"
            size="large"
            startIcon={<ConfirmationNumberIcon />}
          >
            Ver Sorteios Disponíveis
          </Button>
        </Box>
      </Container>
    </Box>
  );
}
