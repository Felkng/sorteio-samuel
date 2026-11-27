import React from 'react';
import {
  Box,
  Button,
  Card,
  CardActions,
  CardContent,
  CardMedia,
  Stack,
  Typography,
} from '@mui/material';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';
import VisibilityIcon from '@mui/icons-material/Visibility';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import { Link as RouterLink } from 'react-router-dom';
import StatusBadge from './StatusBadge';

function formatCurrency(value) {
  return new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' }).format(value || 0);
}

export default function RaffleCard({ raffle }) {
  const isActive = raffle.status === 'active';

  return (
    <Card
      elevation={0}
      sx={{
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        border: '1px solid',
        borderColor: isActive ? 'primary.main' : 'divider',
        opacity: isActive ? 1 : 0.9,
      }}
    >
      {raffle.cover_image_url && (
        <CardMedia
          component="img"
          height="180"
          image={raffle.cover_image_url}
          alt={raffle.title}
        />
      )}

      <CardContent sx={{ flexGrow: 1 }}>
        <Stack direction="row" justifyContent="space-between" alignItems="center" mb={1.5}>
          <StatusBadge status={raffle.status} />
          <Typography variant="subtitle1" fontWeight={700} color="primary.dark">
            {formatCurrency(raffle.ticket_price)} / cota
          </Typography>
        </Stack>

        <Typography variant="h6" gutterBottom>
          {raffle.title}
        </Typography>

        <Typography variant="body2" color="text.secondary" sx={{ mb: 1.5 }}>
          {raffle.description}
        </Typography>

        {!isActive && raffle.winner_number != null && (
          <Box
            sx={{
              mt: 1,
              p: 1.25,
              borderRadius: 2,
              bgcolor: 'secondary.main',
              color: 'secondary.contrastText',
              display: 'flex',
              alignItems: 'center',
              gap: 1,
            }}
          >
            <EmojiEventsIcon fontSize="small" />
            <Typography variant="body2" fontWeight={700}>
              Número sorteado: #{raffle.winner_number}
            </Typography>
          </Box>
        )}
      </CardContent>

      <CardActions sx={{ p: 2, pt: 0 }}>
        {isActive ? (
          <Button
            component={RouterLink}
            to={`/sorteios/${raffle.id}`}
            variant="contained"
            color="primary"
            fullWidth
            startIcon={<ConfirmationNumberIcon />}
          >
            Participar Agora
          </Button>
        ) : (
          <Button
            component={RouterLink}
            to={`/sorteios/${raffle.id}`}
            variant="outlined"
            color="info"
            fullWidth
            startIcon={<VisibilityIcon />}
          >
            Ver Detalhes (Encerrado)
          </Button>
        )}
      </CardActions>
    </Card>
  );
}
