import React from 'react';
import { Chip } from '@mui/material';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import HourglassEmptyIcon from '@mui/icons-material/HourglassEmpty';
import LockIcon from '@mui/icons-material/Lock';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';

const STATUS_CONFIG = {
  active: { label: 'Em Andamento', color: 'primary', icon: <ConfirmationNumberIcon /> },
  closed: { label: 'Encerrado', color: 'info', icon: <LockIcon /> },
  drawn: { label: 'Sorteado', color: 'info', icon: <EmojiEventsIcon /> },
  available: { label: 'Disponível', color: 'primary', variant: 'outlined', icon: <ConfirmationNumberIcon /> },
  pending: { label: 'Reservado', color: 'warning', icon: <HourglassEmptyIcon /> },
  paid: { label: 'Pago', color: 'primary', icon: <CheckCircleOutlineIcon /> },
};

export default function StatusBadge({ status, size = 'small', sx = {} }) {
  const cfg = STATUS_CONFIG[status] || { label: status, color: 'default' };
  return (
    <Chip
      icon={cfg.icon}
      label={cfg.label}
      color={cfg.color}
      variant={cfg.variant || 'filled'}
      size={size}
      sx={{ fontWeight: 700, ...sx }}
    />
  );
}
