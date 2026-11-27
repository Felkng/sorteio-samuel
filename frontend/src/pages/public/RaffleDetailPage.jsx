import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Grid,
  Paper,
  Snackbar,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import EmailIcon from '@mui/icons-material/Email';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import HourglassEmptyIcon from '@mui/icons-material/HourglassEmpty';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import { Link as RouterLink, useParams } from 'react-router-dom';
import {
  createPixPayment,
  getNumbers,
  getPaymentStatus,
  getRaffleById,
} from '../../services/api';
import StatusBadge from '../../components/common/StatusBadge';
import { BRAND_COLORS } from '../../theme/theme';

const TOTAL_NUMBERS = 100;

export default function RaffleDetailPage() {
  const { id } = useParams();
  const [raffle, setRaffle] = useState(null);
  const [tickets, setTickets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [pageError, setPageError] = useState('');

  // Form de reserva
  const [selectedNumber, setSelectedNumber] = useState(null);
  const [openReserveDialog, setOpenReserveDialog] = useState(false);
  const [email, setEmail] = useState('');
  const [whatsapp, setWhatsapp] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [reserveError, setReserveError] = useState('');

  // Modal do QR Code
  const [openQrDialog, setOpenQrDialog] = useState(false);
  const [paymentData, setPaymentData] = useState(null);
  const [isPaidSuccess, setIsPaidSuccess] = useState(false);
  const [timeLeft, setTimeLeft] = useState(180);
  const [isExpired, setIsExpired] = useState(false);
  const [snackbarMessage, setSnackbarMessage] = useState('');

  const fetchNumbers = useCallback(async () => {
    try {
      const data = await getNumbers();
      setTickets(data.tickets || []);
    } catch (err) {
      console.error('Erro ao buscar números:', err);
    }
  }, []);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setPageError('');

    getRaffleById(id)
      .then(async (data) => {
        if (!active) return;
        setRaffle(data.raffle);
        if (data.raffle?.status === 'active') {
          await fetchNumbers();
        }
      })
      .catch((err) => {
        if (active) setPageError(err.message || 'Sorteio não encontrado.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [id, fetchNumbers]);

  // Atualização periódica dos números enquanto o sorteio estiver ativo
  useEffect(() => {
    if (raffle?.status !== 'active') return undefined;
    const interval = setInterval(fetchNumbers, 5000);
    return () => clearInterval(interval);
  }, [raffle, fetchNumbers]);

  // Cronômetro regressivo de 3 minutos
  useEffect(() => {
    if (!openQrDialog || isPaidSuccess || isExpired) return undefined;
    const timer = setInterval(() => {
      setTimeLeft((prev) => {
        if (prev <= 1) {
          setIsExpired(true);
          fetchNumbers();
          return 0;
        }
        return prev - 1;
      });
    }, 1000);
    return () => clearInterval(timer);
  }, [openQrDialog, isPaidSuccess, isExpired, fetchNumbers]);

  // Polling de confirmação de pagamento
  useEffect(() => {
    const paymentId = paymentData?.mp_payment_data?.id;
    if (!openQrDialog || !paymentId || isPaidSuccess || isExpired) return undefined;

    const pollInterval = setInterval(async () => {
      try {
        const data = await getPaymentStatus(paymentId);
        if (data.is_paid) {
          setIsPaidSuccess(true);
          fetchNumbers();
        }
      } catch (err) {
        console.error('Erro no polling do pagamento:', err);
      }
    }, 3000);

    return () => clearInterval(pollInterval);
  }, [openQrDialog, paymentData, isPaidSuccess, isExpired, fetchNumbers]);

  const ticketMap = useMemo(() => {
    const map = {};
    tickets.forEach((t) => {
      map[t.number] = t;
    });
    return map;
  }, [tickets]);

  const countPaid = tickets.filter((t) => t.status === 'paid').length;
  const countPending = tickets.filter((t) => t.status === 'pending').length;
  const countAvailable = TOTAL_NUMBERS - countPaid - countPending;

  const formatTimer = (seconds) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
  };

  const handleCardClick = (num) => {
    if (raffle?.status !== 'active') return;
    const ticket = ticketMap[num];
    if (ticket?.status === 'paid') return;

    if (ticket?.status === 'pending' && ticket.qr_code_base64) {
      setPaymentData({
        ticket,
        mp_payment_data: { id: ticket.transaction_id },
      });
      setIsPaidSuccess(false);
      setIsExpired(false);
      setOpenQrDialog(true);
      return;
    }

    setSelectedNumber(num);
    setEmail('');
    setWhatsapp('');
    setReserveError('');
    setOpenReserveDialog(true);
  };

  const handleReserveSubmit = async (e) => {
    e.preventDefault();
    if (!email || !whatsapp) {
      setReserveError('Por favor preencha o E-mail e o WhatsApp.');
      return;
    }

    setSubmitting(true);
    setReserveError('');
    try {
      const data = await createPixPayment({
        number: selectedNumber,
        email: email.trim(),
        whatsapp: whatsapp.trim(),
      });
      setOpenReserveDialog(false);
      setPaymentData(data);
      setIsPaidSuccess(false);
      setTimeLeft(180);
      setIsExpired(false);
      setOpenQrDialog(true);
      fetchNumbers();
    } catch (err) {
      setReserveError(err.message || 'Erro ao gerar o PIX.');
    } finally {
      setSubmitting(false);
    }
  };

  const copyToClipboard = (text) => {
    if (!text) return;
    navigator.clipboard.writeText(text);
    setSnackbarMessage('Código PIX Copia e Cola copiado com sucesso!');
  };

  if (loading) {
    return (
      <Box display="flex" justifyContent="center" py={10}>
        <CircularProgress color="primary" />
      </Box>
    );
  }

  if (pageError || !raffle) {
    return (
      <Container maxWidth="md" sx={{ mt: 5 }}>
        <Alert severity="error" sx={{ mb: 2 }}>
          {pageError || 'Sorteio não encontrado.'}
        </Alert>
        <Button component={RouterLink} to="/sorteios" startIcon={<ArrowBackIcon />}>
          Voltar para Sorteios
        </Button>
      </Container>
    );
  }

  const isActive = raffle.status === 'active';

  return (
    <Container maxWidth="lg" sx={{ mt: 4 }}>
      <Button
        component={RouterLink}
        to="/sorteios"
        startIcon={<ArrowBackIcon />}
        sx={{ mb: 2 }}
      >
        Voltar para Sorteios
      </Button>

      {/* Cabeçalho do sorteio */}
      <Paper elevation={0} sx={{ p: 3, mb: 4, borderRadius: 3, border: '1px solid', borderColor: 'divider' }}>
        <Grid container spacing={2} alignItems="center">
          <Grid item xs={12} md={7}>
            <Stack direction="row" spacing={1.5} alignItems="center" mb={1}>
              <StatusBadge status={raffle.status} />
              <Chip label="PIX de R$ 1,00" color="secondary" size="small" sx={{ fontWeight: 700 }} />
            </Stack>
            <Typography variant="h4" component="h1" gutterBottom>
              {raffle.title}
            </Typography>
            <Typography variant="body1" color="text.secondary">
              {raffle.description}
            </Typography>
          </Grid>

          {isActive && (
            <Grid item xs={12} md={5}>
              <Stack direction="row" spacing={1} flexWrap="wrap" justifyContent={{ xs: 'flex-start', md: 'flex-end' }} useFlexGap>
                <Chip
                  icon={<ConfirmationNumberIcon />}
                  label={`Disponíveis: ${countAvailable}`}
                  color="primary"
                  variant="outlined"
                  sx={{ fontWeight: 700 }}
                />
                <Chip
                  icon={<HourglassEmptyIcon />}
                  label={`Reservados: ${countPending}`}
                  color="warning"
                  sx={{ fontWeight: 700 }}
                />
                <Chip
                  icon={<CheckCircleOutlineIcon />}
                  label={`Pagos: ${countPaid}`}
                  color="primary"
                  sx={{ fontWeight: 700 }}
                />
              </Stack>
            </Grid>
          )}
        </Grid>
      </Paper>

      {/* Sorteio encerrado / sorteado */}
      {!isActive ? (
        <Paper elevation={0} sx={{ p: 4, borderRadius: 3, border: '1px solid', borderColor: 'info.main', textAlign: 'center' }}>
          <Alert severity="info" sx={{ mb: 3, justifyContent: 'center' }}>
            Este sorteio já foi encerrado e não aceita novas participações.
          </Alert>
          {raffle.winner_number != null && (
            <Box py={2}>
              <EmojiEventsIcon sx={{ fontSize: 64, color: 'primary.main', mb: 1 }} />
              <Typography variant="h5" gutterBottom>
                Número Vencedor: #{raffle.winner_number}
              </Typography>
              {raffle.draw_notes && (
                <Typography variant="body2" color="text.secondary">
                  {raffle.draw_notes}
                </Typography>
              )}
            </Box>
          )}
        </Paper>
      ) : (
        /* Grade de Números 1 a 100 */
        <Grid container spacing={1.5}>
          {Array.from({ length: TOTAL_NUMBERS }, (_, i) => i + 1).map((num) => {
            const ticket = ticketMap[num];
            const isPaid = ticket?.status === 'paid';
            const isPending = ticket?.status === 'pending';

            const statusLabel = isPaid ? 'PAGO' : isPending ? 'Pendente' : 'Disponível';

            return (
              <Grid item xs={3} sm={2.4} md={1.2} key={num}>
                <Card
                  onClick={() => handleCardClick(num)}
                  sx={(t) => {
                    const isDark = t.palette.mode === 'dark';
                    let bgColor = isDark ? t.palette.background.paper : '#ffffff';
                    let borderColor = isDark ? 'rgba(255,255,255,0.14)' : '#cbd5e1';
                    let textColor = t.palette.text.primary;

                    if (isPaid) {
                      bgColor = isDark ? 'rgba(117, 184, 128, 0.2)' : '#e6f4e8';
                      borderColor = BRAND_COLORS.primary;
                      textColor = isDark ? '#a7e0b0' : '#21572b';
                    } else if (isPending) {
                      bgColor = isDark ? 'rgba(230, 222, 6, 0.16)' : '#fcfad2';
                      borderColor = BRAND_COLORS.warning;
                      textColor = isDark ? '#f5ef7a' : '#5c5900';
                    }

                    return {
                      backgroundColor: bgColor,
                      border: `2px solid ${borderColor}`,
                      color: textColor,
                      cursor: isPaid ? 'not-allowed' : 'pointer',
                      transition: 'all 0.2s ease',
                      '&:hover': {
                        transform: isPaid ? 'none' : 'translateY(-3px)',
                        boxShadow: isPaid ? 0 : 3,
                        borderColor: isPaid ? borderColor : BRAND_COLORS.primary,
                      },
                    };
                  }}
                >
                  <CardContent sx={{ p: '12px !important', textAlign: 'center' }}>
                    <Typography variant="h6" fontWeight="bold" color="inherit">
                      #{num}
                    </Typography>
                    <Typography variant="caption" sx={{ color: 'inherit', fontWeight: 500 }}>
                      {statusLabel}
                    </Typography>
                  </CardContent>
                </Card>
              </Grid>
            );
          })}
        </Grid>
      )}

      {/* Modal 1: Dados de Reserva */}
      <Dialog
        open={openReserveDialog}
        onClose={() => !submitting && setOpenReserveDialog(false)}
        maxWidth="xs"
        fullWidth
      >
        <form onSubmit={handleReserveSubmit}>
          <DialogTitle sx={{ fontWeight: 'bold' }}>
            Reservar Bilhete #{selectedNumber}
          </DialogTitle>
          <DialogContent>
            <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
              Valor: <strong>R$ 1,00</strong>. Informe seu E-mail e WhatsApp para gerar o QR Code PIX.
            </Typography>

            {reserveError && (
              <Alert severity="error" sx={{ mb: 2 }}>
                {reserveError}
              </Alert>
            )}

            <Stack spacing={2} sx={{ mt: 1 }}>
              <TextField
                label="Seu E-mail"
                type="email"
                required
                fullWidth
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="exemplo@gmail.com"
                InputProps={{
                  startAdornment: <EmailIcon sx={{ color: 'action.active', mr: 1 }} />,
                }}
              />
              <TextField
                label="WhatsApp / Celular com DDD"
                type="tel"
                required
                fullWidth
                value={whatsapp}
                onChange={(e) => setWhatsapp(e.target.value)}
                placeholder="11999998888"
                InputProps={{
                  startAdornment: <WhatsAppIcon sx={{ color: BRAND_COLORS.primary, mr: 1 }} />,
                }}
              />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ p: 2 }}>
            <Button onClick={() => setOpenReserveDialog(false)} disabled={submitting}>
              Cancelar
            </Button>
            <Button
              type="submit"
              variant="contained"
              color="primary"
              disabled={submitting}
              startIcon={submitting ? <CircularProgress size={20} color="inherit" /> : <QrCode2Icon />}
            >
              {submitting ? 'Gerando PIX...' : 'Gerar PIX (R$ 1,00)'}
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      {/* Modal 2: QR Code PIX */}
      <Dialog open={openQrDialog} onClose={() => setOpenQrDialog(false)} maxWidth="sm" fullWidth>
        <DialogTitle sx={{ fontWeight: 'bold', textAlign: 'center' }}>
          {isPaidSuccess ? 'Pagamento Confirmado!' : `Pagamento PIX — Bilhete #${paymentData?.ticket?.number}`}
        </DialogTitle>
        <DialogContent sx={{ textAlign: 'center' }}>
          {isPaidSuccess ? (
            <Box py={3}>
              <CheckCircleOutlineIcon sx={{ fontSize: 72, color: 'primary.main', mb: 2 }} />
              <Typography variant="h5" fontWeight="bold" color="primary.dark" gutterBottom>
                Parabéns!
              </Typography>
              <Typography variant="body1">
                Seu pagamento foi confirmado. Número{' '}
                <strong>#{paymentData?.ticket?.number}</strong> agora é oficialmente seu!
              </Typography>
            </Box>
          ) : (
            <Box>
              <Typography variant="body2" color="text.secondary" gutterBottom>
                Escaneie o QR Code abaixo com o aplicativo do seu banco:
              </Typography>

              <Box my={1.5}>
                {isExpired ? (
                  <Alert severity="error">
                    <strong>Tempo de reserva esgotado (3 minutos).</strong> O bilhete foi liberado para outros participantes.
                  </Alert>
                ) : (
                  <Chip
                    icon={<HourglassEmptyIcon />}
                    label={`Tempo restante para pagar: ${formatTimer(timeLeft)}`}
                    color={timeLeft <= 30 ? 'error' : 'warning'}
                    sx={{ fontWeight: 'bold', fontSize: '0.9rem', py: 2, px: 1 }}
                  />
                )}
              </Box>

              {paymentData?.ticket?.qr_code_base64 && (
                <Box
                  component="img"
                  src={`data:image/png;base64,${paymentData.ticket.qr_code_base64}`}
                  alt="QR Code PIX"
                  sx={{
                    width: 240,
                    height: 240,
                    my: 2,
                    p: 1,
                    backgroundColor: '#ffffff',
                    border: '1px solid #e2e8f0',
                    borderRadius: 2,
                  }}
                />
              )}

              <Divider sx={{ my: 2 }}>ou copie o código PIX</Divider>

              <Button
                variant="outlined"
                color="primary"
                fullWidth
                size="large"
                disabled={isExpired}
                startIcon={<ContentCopyIcon />}
                onClick={() => copyToClipboard(paymentData?.ticket?.qr_code)}
                sx={{ py: 1.5, fontWeight: 'bold' }}
              >
                Copiar Código PIX Copia e Cola
              </Button>

              <Stack direction="row" spacing={1} justifyContent="center" alignItems="center" sx={{ mt: 3 }}>
                <CircularProgress size={16} />
                <Typography variant="caption" color="text.secondary">
                  Aguardando confirmação do pagamento
                </Typography>
              </Stack>
            </Box>
          )}
        </DialogContent>
        <DialogActions sx={{ p: 2, justifyContent: 'center' }}>
          <Button onClick={() => setOpenQrDialog(false)} variant={isPaidSuccess ? 'contained' : 'text'}>
            Fechar
          </Button>
        </DialogActions>
      </Dialog>

      <Snackbar
        open={Boolean(snackbarMessage)}
        autoHideDuration={3000}
        onClose={() => setSnackbarMessage('')}
        message={snackbarMessage}
      />
    </Container>
  );
}
