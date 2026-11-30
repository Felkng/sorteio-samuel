import React, { useCallback, useState } from 'react';
import {
  Box,
  Button,
  Chip,
  CircularProgress,
  Container,
  Divider,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import QrCodeScannerIcon from '@mui/icons-material/QrCodeScanner';
import StopCircleOutlinedIcon from '@mui/icons-material/StopCircleOutlined';
import VerifiedUserOutlinedIcon from '@mui/icons-material/VerifiedUserOutlined';
import GppBadOutlinedIcon from '@mui/icons-material/GppBadOutlined';
import SearchIcon from '@mui/icons-material/Search';
import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import { Link as RouterLink, Navigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { useNotification } from '../../contexts/NotificationContext';
import { validateAdminReceipt } from '../../services/api';
import { formatCPF, formatWhatsApp } from '../../utils/masks';
import QrScanner from '../../components/common/QrScanner';

function formatDateTime(value) {
  if (!value) return '—';
  try {
    return new Date(value).toLocaleString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch {
    return String(value);
  }
}

export default function AdminReceiptValidatorPage() {
  const { user, isAuthenticated, loading: authLoading } = useAuth();
  const { notifyError, notifySuccess } = useNotification();

  const [cameraActive, setCameraActive] = useState(false);
  const [hashInput, setHashInput] = useState('');
  const [validating, setValidating] = useState(false);
  const [result, setResult] = useState(null);

  const runValidation = useCallback(
    async (rawHash) => {
      const cleaned = String(rawHash || '').trim();
      if (!cleaned) {
        notifyError('Informe ou escaneie o código SHA-256 do comprovante.');
        return;
      }
      setHashInput(cleaned);
      setValidating(true);
      setResult(null);
      try {
        const data = await validateAdminReceipt(cleaned);
        setResult(data);
        if (data.valid) {
          notifySuccess(`Comprovante #${data.receipt?.number} autenticado com sucesso!`);
        } else {
          notifyError(data.reason || 'Comprovante inválido.');
        }
      } catch (err) {
        notifyError(err.message || 'Erro ao validar comprovante.');
      } finally {
        setValidating(false);
      }
    },
    [notifyError, notifySuccess]
  );

  const handleScan = useCallback(
    (decodedText) => {
      setCameraActive(false);
      runValidation(decodedText);
    },
    [runValidation]
  );

  const handleSubmit = (e) => {
    e.preventDefault();
    runValidation(hashInput);
  };

  if (authLoading) {
    return (
      <Container maxWidth="md" sx={{ py: 10, textAlign: 'center' }}>
        <CircularProgress />
      </Container>
    );
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: '/admin/validar' }} replace />;
  }

  if (user?.role !== 'admin') {
    return (
      <Container maxWidth="sm" sx={{ py: 10 }}>
        <Paper variant="outlined" sx={{ p: 4, borderRadius: 4, textAlign: 'center' }}>
          <LockOutlinedIcon color="error" sx={{ fontSize: 44, mb: 1.5 }} />
          <Typography variant="h5" fontWeight={700} gutterBottom>
            Acesso restrito
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
            A validação de comprovantes por câmera e hash SHA-256 é exclusiva para administradores.
          </Typography>
          <Button component={RouterLink} to="/sorteios" variant="contained">
            Voltar aos Sorteios
          </Button>
        </Paper>
      </Container>
    );
  }

  return (
    <Container maxWidth="md" sx={{ py: { xs: 4, md: 6 } }}>
      <Stack spacing={4}>
        <Box>
          <Typography variant="overline" color="primary" fontWeight={700}>
            Painel Administrativo · Antifraude
          </Typography>
          <Typography variant="h4" fontWeight={700} sx={{ mt: 0.5 }}>
            Validador de Comprovantes
          </Typography>
          <Typography variant="body1" color="text.secondary" sx={{ mt: 1 }}>
            Aponte a câmera para o QR Code do comprovante ou cole a assinatura HMAC-SHA256 para conferir a autenticidade em tempo real.
          </Typography>
        </Box>

        <Paper variant="outlined" sx={{ p: { xs: 2.5, sm: 3.5 }, borderRadius: 4 }}>
          <Stack spacing={3}>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5} alignItems={{ sm: 'center' }} justifyContent="space-between">
              <Box>
                <Typography variant="subtitle1" fontWeight={700}>
                  Leitor por Câmera (QR Code)
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  Usa a câmera do dispositivo para leitura instantânea do comprovante.
                </Typography>
              </Box>
              <Button
                variant={cameraActive ? 'outlined' : 'contained'}
                color={cameraActive ? 'error' : 'primary'}
                startIcon={cameraActive ? <StopCircleOutlinedIcon /> : <QrCodeScannerIcon />}
                onClick={() => setCameraActive((prev) => !prev)}
                sx={{ borderRadius: 9999, px: 3 }}
              >
                {cameraActive ? 'Parar Câmera' : 'Ativar Câmera'}
              </Button>
            </Stack>

            <QrScanner active={cameraActive} onScan={handleScan} />

            <Divider>ou valide manualmente</Divider>

            <Box component="form" onSubmit={handleSubmit}>
              <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5}>
                <TextField
                  label="Código SHA-256 do Comprovante"
                  placeholder="Cole aqui o hash de 64 caracteres..."
                  value={hashInput}
                  onChange={(e) => setHashInput(e.target.value)}
                  fullWidth
                  size="small"
                />
                <Button
                  type="submit"
                  variant="contained"
                  disabled={validating}
                  startIcon={validating ? <CircularProgress size={16} color="inherit" /> : <SearchIcon />}
                  sx={{ minWidth: 160, borderRadius: 9999 }}
                >
                  {validating ? 'Validando...' : 'Validar'}
                </Button>
              </Stack>
            </Box>
          </Stack>
        </Paper>

        {result && (
          <Paper
            variant="outlined"
            sx={{
              p: { xs: 2.5, sm: 3.5 },
              borderRadius: 4,
              borderWidth: 2,
              borderColor: result.valid ? 'primary.main' : 'error.main',
            }}
          >
            {result.valid ? (
              <Stack spacing={2.5}>
                <Stack direction="row" spacing={1.5} alignItems="center" justifyContent="space-between" flexWrap="wrap">
                  <Stack direction="row" spacing={1.5} alignItems="center">
                    <VerifiedUserOutlinedIcon color="primary" sx={{ fontSize: 36 }} />
                    <Box>
                      <Typography variant="h6" fontWeight={700} color="primary.main">
                        Comprovante Autêntico
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        Assinatura HMAC-SHA256 verificada com sucesso na base oficial.
                      </Typography>
                    </Box>
                  </Stack>
                  <Chip
                    label={`Número #${result.receipt?.number}`}
                    color="primary"
                    sx={{ fontWeight: 700, fontSize: '0.95rem' }}
                  />
                </Stack>

                <Divider />

                <Stack spacing={1.25}>
                  <Typography variant="body2">
                    <strong>Sorteio:</strong> {result.raffle?.title || result.receipt?.raffle_title || result.receipt?.raffle_id}
                  </Typography>
                  <Typography variant="body2">
                    <strong>Participante:</strong> {result.buyer?.name || result.receipt?.buyer_name || '—'}
                  </Typography>
                  <Typography variant="body2">
                    <strong>CPF:</strong> {formatCPF(result.buyer?.cpf || result.receipt?.buyer_cpf || '') || '—'}
                  </Typography>
                  <Typography variant="body2">
                    <strong>WhatsApp:</strong> {formatWhatsApp(result.buyer?.whatsapp || result.receipt?.buyer_whatsapp || '') || '—'}
                  </Typography>
                  <Typography variant="body2">
                    <strong>E-mail:</strong> {result.buyer?.email || result.receipt?.buyer_email || '—'}
                  </Typography>
                  <Typography variant="body2">
                    <strong>Emitido em:</strong> {formatDateTime(result.receipt?.issued_at)}
                  </Typography>
                </Stack>
              </Stack>
            ) : (
              <Stack direction="row" spacing={1.5} alignItems="center">
                <GppBadOutlinedIcon color="error" sx={{ fontSize: 36 }} />
                <Box>
                  <Typography variant="h6" fontWeight={700} color="error.main">
                    Comprovante Inválido
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {result.reason || 'Este código não corresponde a nenhum comprovante oficial válido.'}
                  </Typography>
                </Box>
              </Stack>
            )}
          </Paper>
        )}
      </Stack>
    </Container>
  );
}
