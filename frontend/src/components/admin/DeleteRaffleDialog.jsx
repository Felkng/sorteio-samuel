import React, { useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';

export default function DeleteRaffleDialog({
  open,
  raffle,
  deleting = false,
  onClose,
  onConfirm,
}) {
  const [confirmText, setConfirmText] = useState('');

  useEffect(() => {
    if (open) {
      setConfirmText('');
    }
  }, [open, raffle?.id]);

  const isConfirmed = confirmText.trim() === 'APAGAR';

  const handleSubmit = (e) => {
    e.preventDefault();
    if (!isConfirmed || deleting || !raffle) return;
    onConfirm(raffle);
  };

  return (
    <Dialog
      open={open}
      onClose={() => !deleting && onClose()}
      maxWidth="xs"
      fullWidth
    >
      <Box component="form" onSubmit={handleSubmit}>
        <DialogTitle sx={{ fontWeight: 700, color: 'error.main' }}>
          Apagar Sorteio
        </DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 0.5 }}>
            <Alert severity="error">
              Esta ação é <strong>permanente e irreversível</strong>. Todos os pedidos, bilhetes e comprovantes vinculados a este sorteio serão removidos.
            </Alert>

            <Typography variant="body2" color="text.secondary">
              Você está prestes a apagar o sorteio{' '}
              <Box component="span" sx={{ fontWeight: 700, color: 'text.primary' }}>
                {raffle?.title || ''}
              </Box>
              .
            </Typography>

            <Typography variant="body2" color="text.secondary">
              Para confirmar, digite{' '}
              <Box
                component="span"
                sx={{
                  fontWeight: 800,
                  color: 'error.main',
                  letterSpacing: '0.04em',
                }}
              >
                APAGAR
              </Box>{' '}
              no campo abaixo:
            </Typography>

            <TextField
              label="Digite APAGAR para confirmar"
              placeholder="APAGAR"
              fullWidth
              autoFocus
              disabled={deleting}
              value={confirmText}
              onChange={(e) => setConfirmText(e.target.value)}
              inputProps={{ 'aria-label': 'Confirmação para apagar sorteio' }}
            />
          </Stack>
        </DialogContent>
        <DialogActions sx={{ p: 2.5, pt: 1 }}>
          <Button onClick={onClose} disabled={deleting}>
            Cancelar
          </Button>
          <Button
            type="submit"
            variant="contained"
            color="error"
            disabled={!isConfirmed || deleting}
            startIcon={
              deleting ? (
                <CircularProgress size={16} color="inherit" />
              ) : (
                <DeleteOutlineIcon fontSize="small" />
              )
            }
            sx={{ borderRadius: 2, px: 2.5 }}
          >
            {deleting ? 'Apagando...' : 'Apagar Sorteio'}
          </Button>
        </DialogActions>
      </Box>
    </Dialog>
  );
}
