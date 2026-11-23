import React, { useState, useEffect, useCallback } from 'react';
import {
  Container,
  Box,
  Typography,
  AppBar,
  Toolbar,
  Card,
  CardContent,
  Grid,
  Button,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Chip,
  Alert,
  CircularProgress,
  Snackbar,
  Stack,
  Paper,
  Divider,
} from '@mui/material';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import HourglassEmptyIcon from '@mui/icons-material/HourglassEmpty';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import EmailIcon from '@mui/icons-material/Email';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const TOTAL_NUMBERS = 100;

export default function App() {
  const [tickets, setTickets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [selectedNumber, setSelectedNumber] = useState(null);

  // Form de Reserva
  const [openReserveDialog, setOpenReserveDialog] = useState(false);
  const [email, setEmail] = useState('');
  const [whatsapp, setWhatsapp] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [reserveError, setReserveError] = useState('');

  // Dialog do QR Code
  const [openQrDialog, setOpenQrDialog] = useState(false);
  const [paymentData, setPaymentData] = useState(null);
  const [isPaidSuccess, setIsPaidSuccess] = useState(false);
  const [timeLeft, setTimeLeft] = useState(180); // 3 minutos = 180 segundos
  const [isExpired, setIsExpired] = useState(false);

  // Feedback Toast
  const [snackbarMessage, setSnackbarMessage] = useState('');

  // Buscar os números
  const fetchNumbers = useCallback(async () => {
    try {
      const res = await fetch(`${API_BASE_URL}/api/numbers`);
      if (res.ok) {
        const data = await res.json();
        setTickets(data.tickets || []);
      }
    } catch (err) {
      console.error('Erro ao buscar números:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  // Contagem regressiva do modal de pagamento (3 minutos)
  useEffect(() => {
    let timer = null;
    if (openQrDialog && !isPaidSuccess && !isExpired) {
      timer = setInterval(() => {
        setTimeLeft((prev) => {
          if (prev <= 1) {
            setIsExpired(true);
            clearInterval(timer);
            fetchNumbers();
            return 0;
          }
          return prev - 1;
        });
      }, 1000);
    }
    return () => {
      if (timer) clearInterval(timer);
    };
  }, [openQrDialog, isPaidSuccess, isExpired, fetchNumbers]);

  const formatTimer = (seconds) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
  };
  }, []);

  useEffect(() => {
    fetchNumbers();
    const interval = setInterval(fetchNumbers, 5000);
    return () => clearInterval(interval);
  }, [fetchNumbers]);

  // Polling quando o modal de QR code estiver aberto
  useEffect(() => {
    let pollInterval = null;
    if (openQrDialog && paymentData?.mp_payment_data?.id && !isPaidSuccess) {
      pollInterval = setInterval(async () => {
        try {
          const res = await fetch(`${API_BASE_URL}/api/payments/${paymentData.mp_payment_data.id}`);
          if (res.ok) {
            const data = await res.json();
            if (data.is_paid) {
              setIsPaidSuccess(true);
              fetchNumbers();
            }
          }
        } catch (err) {
          console.error('Erro no polling do pagamento:', err);
        }
      }, 3000);
    }
    return () => {
      if (pollInterval) clearInterval(pollInterval);
    };
  }, [openQrDialog, paymentData, isPaidSuccess, fetchNumbers]);

  // Mapa de status rápido
  const ticketMap = React.useMemo(() => {
    const map = {};
    tickets.forEach((t) => {
      map[t.number] = t;
    });
    return map;
  }, [tickets]);

  // Contadores
  const countPaid = tickets.filter((t) => t.status === 'paid').length;
  const countPending = tickets.filter((t) => t.status === 'pending').length;
  const countAvailable = TOTAL_NUMBERS - countPaid - countPending;

  const handleCardClick = (num) => {
    const ticket = ticketMap[num];
    if (ticket?.status === 'paid') {
      return; // Já comprado
    }
    if (ticket?.status === 'pending' && ticket.qr_code_base64) {
      // Reabrir o QR code existente
      setPaymentData({
        ticket: ticket,
        mp_payment_data: { id: ticket.transaction_id },
      });
      setIsPaidSuccess(false);
      setOpenQrDialog(true);
      return;
    }

    // Disponível -> Abrir formulário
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
      const res = await fetch(`${API_BASE_URL}/api/payments/pix`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          number: selectedNumber,
          email: email.trim(),
          whatsapp: whatsapp.trim(),
        }),
      });

      const data = await res.json();
      if (!res.ok) {
        setReserveError(data.error || 'Erro ao gerar o PIX.');
        return;
      }

      setOpenReserveDialog(false);
      setPaymentData(data);
      setIsPaidSuccess(false);
      setTimeLeft(180);
      setIsExpired(false);
      setOpenQrDialog(true);
      fetchNumbers();
    } catch (err) {
      setReserveError('Falha na conexão com a API: ' + err.message);
    } finally {
      setSubmitting(false);
    }
  };

  const copyToClipboard = (text) => {
    if (!text) return;
    navigator.clipboard.writeText(text);
    setSnackbarMessage('Código PIX Copia e Cola copiado com sucesso!');
  };

  return (
    <Box sx={{ minHeight: '100vh', pb: 8 }}>
      {/* AppBar */}
      <AppBar position="sticky" elevation={0} sx={{ backgroundColor: '#0284c7' }}>
        <Toolbar sx={{ justifyContent: 'space-between' }}>
          <Stack direction="row" alignItems="center" spacing={1.5}>
            <ConfirmationNumberIcon sx={{ fontSize: 32 }} />
            <Typography variant="h6" fontWeight="bold">
              Sorteio Online — R$ 1,00 por Cota
            </Typography>
          </Stack>
          <Chip
            label="PIX Dinâmico Mercado Pago"
            sx={{ backgroundColor: '#ffffff', color: '#0369a1', fontWeight: 'bold' }}
          />
        </Toolbar>
      </AppBar>

      <Container maxWidth="lg" sx={{ mt: 4 }}>
        {/* Painel de Status / Placar */}
        <Paper elevation={0} sx={{ p: 3, mb: 4, borderRadius: 3, border: '1px solid #e2e8f0' }}>
          <Grid container spacing={2} alignItems="center">
            <Grid item xs={12} md={6}>
              <Typography variant="h5" fontWeight="bold" gutterBottom>
                Escolha o seu número da sorte!
              </Typography>
              <Typography variant="body2" color="text.secondary">
                Selecione qualquer cota disponível abaixo, preencha seus dados e efetue o pagamento de{' '}
                <strong>R$ 1,00</strong> via PIX. A confirmação é instantânea pelo Mercado Pago!
              </Typography>
            </Grid>
            <Grid item xs={12} md={6}>
              <Stack direction="row" spacing={2} justifyContent={{ xs: 'flex-start', md: 'flex-end' }}>
                <Chip
                  icon={<ConfirmationNumberIcon />}
                  label={`Disponíveis: ${countAvailable}`}
                  color="primary"
                  variant="outlined"
                  sx={{ fontWeight: 'bold' }}
                />
                <Chip
                  icon={<HourglassEmptyIcon />}
                  label={`Reservados: ${countPending}`}
                  color="warning"
                  sx={{ fontWeight: 'bold', color: '#ffffff' }}
                />
                <Chip
                  icon={<CheckCircleOutlineIcon />}
                  label={`Pagos: ${countPaid}`}
                  color="secondary"
                  sx={{ fontWeight: 'bold', color: '#ffffff' }}
                />
              </Stack>
            </Grid>
          </Grid>
        </Paper>

        {/* Grade de Números de 1 a 100 */}
        {loading ? (
          <Box display="flex" justifyContent="center" py={8}>
            <CircularProgress />
          </Box>
        ) : (
          <Grid container spacing={1.5}>
            {Array.from({ length: TOTAL_NUMBERS }, (_, i) => i + 1).map((num) => {
              const ticket = ticketMap[num];
              const isPaid = ticket?.status === 'paid';
              const isPending = ticket?.status === 'pending';

              let bgColor = '#ffffff';
              let borderColor = '#cbd5e1';
              let textColor = '#0f172a';
              let statusLabel = 'Disponível';

              if (isPaid) {
                bgColor = '#dcfce7';
                borderColor = '#86efac';
                textColor = '#166534';
                statusLabel = 'PAGO';
              } else if (isPending) {
                bgColor = '#fef3c7';
                borderColor = '#fde047';
                textColor = '#854d0e';
                statusLabel = 'Pendente';
              }

              return (
                <Grid item xs={3} sm={2.4} md={1.2} key={num}>
                  <Card
                    onClick={() => handleCardClick(num)}
                    sx={{
                      backgroundColor: bgColor,
                      border: `2px solid ${borderColor}`,
                      cursor: isPaid ? 'not-allowed' : 'pointer',
                      transition: 'all 0.2s ease',
                      '&:hover': {
                        transform: isPaid ? 'none' : 'translateY(-3px)',
                        boxShadow: isPaid ? 0 : 3,
                        borderColor: isPaid ? borderColor : '#0284c7',
                      },
                    }}
                  >
                    <CardContent sx={{ p: '12px !important', textAlign: 'center' }}>
                      <Typography variant="h6" fontWeight="bold" sx={{ color: textColor }}>
                        #{num}
                      </Typography>
                      <Typography variant="caption" sx={{ color: textColor, fontWeight: 500 }}>
                        {statusLabel}
                      </Typography>
                    </CardContent>
                  </Card>
                </Grid>
              );
            })}
          </Grid>
        )}
      </Container>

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
                  startAdornment: <WhatsAppIcon sx={{ color: '#25D366', mr: 1 }} />,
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
              disabled={submitting}
              startIcon={submitting ? <CircularProgress size={20} color="inherit" /> : <QrCode2Icon />}
            >
              {submitting ? 'Gerando PIX...' : 'Gerar PIX (R$ 1,00)'}
            </Button>
          </DialogActions>
        </form>
      </Dialog>

      {/* Modal 2: QR Code PIX */}
      <Dialog
        open={openQrDialog}
        onClose={() => setOpenQrDialog(false)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle sx={{ fontWeight: 'bold', textAlign: 'center' }}>
          {isPaidSuccess ? 'Pagamento Confirmado!' : `Pagamento PIX — Bilhete #${paymentData?.ticket?.number}`}
        </DialogTitle>
        <DialogContent sx={{ textAlign: 'center' }}>
          {isPaidSuccess ? (
            <Box py={3}>
              <CheckCircleOutlineIcon sx={{ fontSize: 72, color: '#10b981', mb: 2 }} />
              <Typography variant="h5" fontWeight="bold" color="secondary" gutterBottom>
                Parabéns!
              </Typography>
              <Typography variant="body1">
                Seu pagamento foi confirmado pelo Mercado Pago e o número{' '}
                <strong>#{paymentData?.ticket?.number}</strong> agora é oficialmente seu!
              </Typography>
            </Box>
          ) : (
            <Box>
              <Typography variant="body2" color="text.secondary" gutterBottom>
                Escaneie o QR Code abaixo com o aplicativo do seu banco:
              </Typography>

              {/* Cronômetro Regressivo de 3 Minutos */}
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

              {/* Renderização do QR Code */}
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

              {/* Botão Copia e Cola */}
              <Button
                variant="outlined"
                fullWidth
                size="large"
                startIcon={<ContentCopyIcon />}
                onClick={() => copyToClipboard(paymentData?.ticket?.qr_code)}
                sx={{ py: 1.5, fontWeight: 'bold' }}
              >
                Copiar Código PIX Copia e Cola
              </Button>

              <Stack direction="row" spacing={1} justifyContent="center" alignItems="center" sx={{ mt: 3 }}>
                <CircularProgress size={16} />
                <Typography variant="caption" color="text.secondary">
                  Aguardando confirmação do pagamento pelo Mercado Pago...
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

      {/* Snackbar Toast */}
      <Snackbar
        open={Boolean(snackbarMessage)}
        autoHideDuration={3000}
        onClose={() => setSnackbarMessage('')}
        message={snackbarMessage}
      />
    </Box>
  );
}
