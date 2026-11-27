import React, { useEffect, useState } from 'react';
import {
  Alert,
  Box,
  CircularProgress,
  Container,
  Divider,
  Grid,
  Typography,
} from '@mui/material';
import { getRaffles } from '../../services/api';
import RaffleCard from '../../components/common/RaffleCard';

export default function RafflesListPage() {
  const [activeRaffles, setActiveRaffles] = useState([]);
  const [finishedRaffles, setFinishedRaffles] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    getRaffles()
      .then((data) => {
        if (!active) return;
        setActiveRaffles(data.active || []);
        setFinishedRaffles(data.finished || []);
      })
      .catch((err) => {
        if (active) setError(err.message || 'Erro ao carregar sorteios.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  return (
    <Container maxWidth="lg" sx={{ mt: 5 }}>
      <Box mb={4}>
        <Typography variant="h4" component="h1" color="primary.dark" gutterBottom>
          Sorteios
        </Typography>
        <Typography variant="body1" color="text.secondary">
          Escolha um sorteio em andamento para participar ou consulte o histórico de sorteios já encerrados.
        </Typography>
      </Box>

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
        <>
          {/* Sorteios Atuais */}
          <Typography variant="h5" gutterBottom>
            Sorteios Atuais
          </Typography>
          {activeRaffles.length === 0 ? (
            <Alert severity="info" sx={{ mb: 4 }}>
              Nenhum sorteio ativo no momento. Volte em breve!
            </Alert>
          ) : (
            <Grid container spacing={3} sx={{ mb: 5 }}>
              {activeRaffles.map((raffle) => (
                <Grid item xs={12} sm={6} md={4} key={raffle.id}>
                  <RaffleCard raffle={raffle} />
                </Grid>
              ))}
            </Grid>
          )}

          <Divider sx={{ my: 4 }} />

          {/* Sorteios Encerrados */}
          <Typography variant="h5" gutterBottom>
            Sorteios Encerrados
          </Typography>
          {finishedRaffles.length === 0 ? (
            <Typography variant="body2" color="text.secondary">
              Ainda não há sorteios encerrados no histórico.
            </Typography>
          ) : (
            <Grid container spacing={3}>
              {finishedRaffles.map((raffle) => (
                <Grid item xs={12} sm={6} md={4} key={raffle.id}>
                  <RaffleCard raffle={raffle} />
                </Grid>
              ))}
            </Grid>
          )}
        </>
      )}
    </Container>
  );
}
