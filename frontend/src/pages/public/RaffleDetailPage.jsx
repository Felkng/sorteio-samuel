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
  IconButton,
  InputAdornment,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import HourglassEmptyIcon from '@mui/icons-material/HourglassEmpty';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import SearchIcon from '@mui/icons-material/Search';
import CloseIcon from '@mui/icons-material/Close';
import CollectionsOutlinedIcon from '@mui/icons-material/CollectionsOutlined';
import ShuffleIcon from '@mui/icons-material/Shuffle';
import TouchAppOutlinedIcon from '@mui/icons-material/TouchAppOutlined';
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom';
import {
  createRaffleOrder,
  getOrderStatus,
  getRaffleById,
  getRaffleTickets,
} from '../../services/api';
import { useAuth } from '../../contexts/AuthContext';
import { useNotification } from '../../contexts/NotificationContext';
import StatusBadge from '../../components/common/StatusBadge';
import ReceiptCard from '../../components/common/ReceiptCard';
import { copyTextToClipboard } from '../../utils/clipboard';
import { BRAND_COLORS } from '../../theme/theme';

function formatBRL(value) {
  return `R$ ${Number(value || 0).toFixed(2).replace('.', ',')}`;
}

export default function RaffleDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { isAuthenticated } = useAuth();
  const { notifySuccess, notifyError } = useNotification();

  const [raffle, setRaffle] = useState(null);
  const [tickets, setTickets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [pageError, setPageError] = useState('');

  // Seleção múltipla (modo fixed) e quantidade (modo unlimited)
  const [selectedNumbers, setSelectedNumbers] = useState([]);
  const [quantity, setQuantity] = useState(5);
  const [submitting, setSubmitting] = useState(false);

  // Busca automática com debounce na grade fixa e galeria de mídias do prêmio
  const [numberSearch, setNumberSearch] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const [openGalleryDialog, setOpenGalleryDialog] = useState(false);

  useEffect(() => {
    const handle = setTimeout(() => {
      setDebouncedSearch(numberSearch.replace(/\D/g, '').trim());
    }, 300);
    return () => clearTimeout(handle);
  }, [numberSearch]);

  // Modal do QR Code Unificado & Comprovantes
  const [openQrDialog, setOpenQrDialog] = useState(false);
  const [activeOrder, setActiveOrder] = useState(null);
  const [orderTickets, setOrderTickets] = useState([]);
  const [orderReceipts, setOrderReceipts] = useState([]);
  const [isPaidSuccess, setIsPaidSuccess] = useState(false);
  const [timeLeft, setTimeLeft] = useState(180);
  const [isExpired, setIsExpired] = useState(false);

  const fetchTickets = useCallback(async () => {
    try {
      const data = await getRaffleTickets(id);
      setTickets(data.tickets || []);
    } catch (err) {
      console.error('Erro ao buscar bilhetes do sorteio:', err);
    }
  }, [id]);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setPageError('');
    setSelectedNumbers([]);

    getRaffleById(id)
      .then(async (data) => {
        if (!active) return;
        setRaffle(data.raffle);
        if (data.raffle?.status === 'active') {
          await fetchTickets();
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
  }, [id, fetchTickets]);

  useEffect(() => {
    if (raffle?.status !== 'active') return undefined;
    const interval = setInterval(fetchTickets, 5000);
    return () => clearInterval(interval);
  }, [raffle, fetchTickets]);

  useEffect(() => {
    if (!openQrDialog || isPaidSuccess || isExpired) return undefined;
    const timer = setInterval(() => {
      setTimeLeft((prev) => {
        if (prev <= 1) {
          setIsExpired(true);
          fetchTickets();
          return 0;
        }
        return prev - 1;
      });
    }, 1000);
    return () => clearInterval(timer);
  }, [openQrDialog, isPaidSuccess, isExpired, fetchTickets]);

  useEffect(() => {
    const orderId = activeOrder?.id;
    if (!openQrDialog || !orderId || isPaidSuccess || isExpired) return undefined;

    const pollInterval = setInterval(async () => {
      try {
        const data = await getOrderStatus(orderId);
        if (data.is_paid) {
          setIsPaidSuccess(true);
          setActiveOrder(data.order || activeOrder);
          setOrderTickets(data.tickets || orderTickets);
          setOrderReceipts(data.receipts || []);
          fetchTickets();
        }
      } catch (err) {
        console.error('Erro no polling do pedido:', err);
      }
    }, 3000);

    return () => clearInterval(pollInterval);
  }, [openQrDialog, activeOrder, orderTickets, isPaidSuccess, isExpired, fetchTickets]);

  const ticketMap = useMemo(() => {
    const map = {};
    tickets.forEach((t) => {
      map[t.number] = t;
    });
    return map;
  }, [tickets]);

  const rangeStart = raffle?.range_start || 1;
  const rangeEnd = raffle?.range_end || 100;
  const isUnlimited = raffle?.range_mode === 'unlimited';
  const totalFixedNumbers = isUnlimited ? 0 : Math.max(0, rangeEnd - rangeStart + 1);
  const ticketPrice = Number(raffle?.ticket_price || 1);

  const raffleMedia = useMemo(() => {
    if (!raffle) return [];
    const items = [];
    const seen = new Set();
    try {
      const meta = JSON.parse(raffle.metadata_json || '{}');
      if (Array.isArray(meta.media)) {
        meta.media.forEach((m) => {
          if (m?.url && !seen.has(m.url)) {
            seen.add(m.url);
            items.push({ url: m.url, type: m.type || 'image' });
          }
        });
      }
    } catch {
      // ignore invalid json
    }
    if (raffle.cover_image_url && !seen.has(raffle.cover_image_url)) {
      items.unshift({ url: raffle.cover_image_url, type: 'image' });
    }
    return items;
  }, [raffle]);

  const coverImage = useMemo(() => {
    if (raffle?.cover_image_url) return raffle.cover_image_url;
    return raffleMedia.find((m) => m.type === 'image')?.url || '';
  }, [raffle, raffleMedia]);

  const visibleFixedNumbers = useMemo(() => {
    if (isUnlimited) return [];
    const all = Array.from({ length: totalFixedNumbers }, (_, i) => rangeStart + i);
    if (!debouncedSearch) return all;
    const exact = all.filter((n) => String(n) === debouncedSearch);
    const partial = all.filter((n) => String(n) !== debouncedSearch && String(n).includes(debouncedSearch));
    return [...exact, ...partial];
  }, [isUnlimited, totalFixedNumbers, rangeStart, debouncedSearch]);

  const countPaid = tickets.filter((t) => t.status === 'paid').length;
  const countPending = tickets.filter((t) => t.status === 'pending').length;
  const countAvailable = Math.max(0, totalFixedNumbers - countPaid - countPending);

  const formatTimer = (seconds) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
  };

  const handleToggleNumber = (num) => {
    if (raffle?.status !== 'active') return;
    const ticket = ticketMap[num];
    if (ticket?.status === 'paid' || ticket?.status === 'pending') return;

    setSelectedNumbers((prev) =>
      prev.includes(num) ? prev.filter((n) => n !== num) : [...prev, num].sort((a, b) => a - b)
    );
  };

  const handleCheckout = async () => {
    if (!isAuthenticated) {
      navigate('/login', {
        state: {
          from: `/sorteios/${id}`,
          notice: 'Entre ou crie sua conta para reservar seus números e gerar o PIX.',
        },
      });
      return;
    }

    const payload = isUnlimited ? { quantity: Number(quantity) } : { numbers: selectedNumbers };
    if (!isUnlimited && selectedNumbers.length === 0) {
      notifyError('Selecione ao menos um número disponível.');
      return;
    }
    if (isUnlimited && (!quantity || Number(quantity) < 1)) {
      notifyError('Informe ao menos 1 cota para participar.');
      return;
    }

    setSubmitting(true);
    try {
      const data = await createRaffleOrder(id, payload);
      setSelectedNumbers([]);
      setActiveOrder(data.order);
      setOrderTickets(data.tickets || []);
      setOrderReceipts([]);
      setIsPaidSuccess(false);
      setTimeLeft(180);
      setIsExpired(false);
      setOpenQrDialog(true);
      fetchTickets();
    } catch (err) {
      notifyError(err.message || 'Erro ao gerar o PIX unificado.');
      fetchTickets();
    } finally {
      setSubmitting(false);
    }
  };

  const copyToClipboard = async (text) => {
    if (!text) return;
    const ok = await copyTextToClipboard(text);
    if (ok) {
      notifySuccess('Código PIX Copia e Cola copiado com sucesso!');
    } else {
      notifyError('Não foi possível copiar o código PIX.');
    }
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
  const selectedTotal = selectedNumbers.length * ticketPrice;
  const unlimitedTotal = Math.max(0, Number(quantity || 0)) * ticketPrice;

  return (
    <Container maxWidth="lg" sx={{ mt: 4, pb: selectedNumbers.length > 0 ? 12 : 4 }}>
      <Button
        component={RouterLink}
        to="/sorteios"
        startIcon={<ArrowBackIcon />}
        sx={{ mb: 2 }}
      >
        Voltar para Sorteios
      </Button>

      {/* Cabeçalho do sorteio com imagem de capa acima do título */}
      <Paper
        elevation={0}
        sx={{ mb: 4, borderRadius: 2, border: '1px solid', borderColor: 'divider', overflow: 'hidden' }}
      >
        {coverImage && (
          <Box
            component="img"
            src={coverImage}
            alt={`Capa do sorteio ${raffle.title}`}
            onClick={() => raffleMedia.length > 0 && setOpenGalleryDialog(true)}
            sx={{
              width: '100%',
              height: { xs: 200, sm: 260, md: 320 },
              objectFit: 'cover',
              display: 'block',
              cursor: raffleMedia.length > 0 ? 'pointer' : 'default',
              borderBottom: '1px solid',
              borderColor: 'divider',
            }}
          />
        )}

        <Box sx={{ p: 3 }}>
          <Grid container spacing={2} alignItems="center">
            <Grid item xs={12} md={7}>
              <Stack direction="row" spacing={1.5} alignItems="center" mb={1} flexWrap="wrap" useFlexGap>
                <StatusBadge status={raffle.status} />
                <Chip
                  label={`PIX de ${formatBRL(ticketPrice)} por cota`}
                  color="secondary"
                  size="small"
                  sx={{ fontWeight: 700 }}
                />
                <Chip
                  size="small"
                  variant="outlined"
                  color={isUnlimited ? 'info' : 'default'}
                  icon={isUnlimited ? <ShuffleIcon fontSize="small" /> : <TouchAppOutlinedIcon fontSize="small" />}
                  label={isUnlimited ? 'Rifas aleatórias' : 'Rifas escolhidas'}
                  sx={{ fontWeight: 600 }}
                />
              </Stack>
              <Typography variant="h4" component="h1" gutterBottom>
                {raffle.title}
              </Typography>
              <Typography variant="body1" color="text.secondary" sx={{ whiteSpace: 'pre-line' }}>
                {raffle.description}
              </Typography>

              {raffleMedia.length > 0 && (
                <Button
                  variant="outlined"
                  size="small"
                  startIcon={<CollectionsOutlinedIcon fontSize="small" />}
                  onClick={() => setOpenGalleryDialog(true)}
                  sx={{ mt: 2, borderRadius: 2 }}
                >
                  {raffleMedia.length > 1
                    ? `Visualizar imagens da premiação (${raffleMedia.length})`
                    : 'Visualizar imagens da premiação'}
                </Button>
              )}
            </Grid>

            {isActive && (
              <Grid item xs={12} md={5}>
                <Stack
                  direction="row"
                  spacing={1}
                  flexWrap="wrap"
                  justifyContent={{ xs: 'flex-start', md: 'flex-end' }}
                  useFlexGap
                >
                  {!isUnlimited && (
                    <Chip
                      icon={<ConfirmationNumberIcon />}
                      label={`Disponíveis: ${countAvailable}`}
                      color="primary"
                      variant="outlined"
                      sx={{ fontWeight: 700 }}
                    />
                  )}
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
        </Box>
      </Paper>

      {/* Sorteio encerrado / sorteado */}
      {!isActive ? (
        <Paper
          elevation={0}
          sx={{ p: 4, borderRadius: 3, border: '1px solid', borderColor: 'info.main', textAlign: 'center' }}
        >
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
      ) : isUnlimited ? (
        /* Modo Faixa Ilimitada: Seção integrada em largura total */
        <Paper
          elevation={0}
          sx={{
            p: { xs: 2.5, md: 3.5 },
            borderRadius: 2,
            border: '1px solid',
            borderColor: 'divider',
            width: '100%',
          }}
        >
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: { xs: '1fr', md: '1.35fr 1fr' },
              gap: { xs: 3, md: 4 },
              alignItems: 'center',
            }}
          >
            {/* Coluna esquerda: seleção de quantidade */}
            <Stack spacing={2.5} sx={{ minWidth: 0 }}>
              <Box>
                <Typography variant="h6" fontWeight={700} gutterBottom>
                  Escolha quantas cotas deseja comprar
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  Seus números da sorte exclusivos serão gerados automaticamente no ato da reserva, com 1 QR Code PIX unificado e comprovantes individuais.
                </Typography>
              </Box>

              <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
                {[1, 5, 10, 20, 50].map((preset) => (
                  <Button
                    key={preset}
                    variant={Number(quantity) === preset ? 'contained' : 'outlined'}
                    onClick={() => setQuantity(preset)}
                    sx={{ borderRadius: 2, minWidth: 68 }}
                  >
                    +{preset}
                  </Button>
                ))}
              </Stack>

              <TextField
                label="Quantidade de cotas"
                type="number"
                size="small"
                value={quantity}
                onChange={(e) => setQuantity(Math.max(1, Math.min(500, parseInt(e.target.value || '1', 10))))}
                inputProps={{ min: 1, max: 500 }}
                sx={{ maxWidth: 260 }}
              />
            </Stack>

            {/* Coluna direita: resumo e ação PIX */}
            <Box
              sx={{
                p: { xs: 2.5, md: 3 },
                borderRadius: 2,
                border: '1px solid',
                borderColor: 'divider',
                bgcolor: 'action.hover',
              }}
            >
              <Stack spacing={2}>
                <Stack direction="row" justifyContent="space-between" alignItems="center">
                  <Typography variant="body2" color="text.secondary">
                    Quantidade
                  </Typography>
                  <Typography variant="body2" fontWeight={600}>
                    {quantity} {Number(quantity) === 1 ? 'cota' : 'cotas'}
                  </Typography>
                </Stack>
                <Stack direction="row" justifyContent="space-between" alignItems="center">
                  <Typography variant="body2" color="text.secondary">
                    Valor unitário
                  </Typography>
                  <Typography variant="body2" fontWeight={600}>
                    {formatBRL(ticketPrice)}
                  </Typography>
                </Stack>
                <Divider />
                <Stack direction="row" justifyContent="space-between" alignItems="baseline">
                  <Typography variant="subtitle2" color="text.secondary">
                    Total a pagar
                  </Typography>
                  <Typography variant="h5" fontWeight={700} color="primary.main">
                    {formatBRL(unlimitedTotal)}
                  </Typography>
                </Stack>
                <Button
                  variant="contained"
                  size="large"
                  fullWidth
                  disabled={submitting}
                  onClick={handleCheckout}
                  startIcon={submitting ? <CircularProgress size={18} color="inherit" /> : <QrCode2Icon />}
                  sx={{ borderRadius: 2, py: 1.25 }}
                >
                  {submitting ? 'Gerando PIX...' : 'Gerar PIX Unificado'}
                </Button>
              </Stack>
            </Box>
          </Box>
        </Paper>
      ) : (
        /* Modo Faixa Fixa: Grade com Seleção Múltipla e Busca Automática (Debounce) */
        <Box>
          <Stack spacing={1.25} sx={{ mb: 2.5 }}>
            <TextField
              size="small"
              placeholder="Pesquisar número (ex: 42)..."
              value={numberSearch}
              onChange={(e) => setNumberSearch(e.target.value)}
              inputProps={{ inputMode: 'numeric', 'aria-label': 'Pesquisar número' }}
              sx={{ width: { xs: '100%', sm: 340 } }}
              InputProps={{
                startAdornment: (
                  <InputAdornment position="start">
                    <SearchIcon fontSize="small" color="action" />
                  </InputAdornment>
                ),
                endAdornment: numberSearch ? (
                  <InputAdornment position="end">
                    <IconButton
                      size="small"
                      aria-label="Limpar pesquisa"
                      onClick={() => {
                        setNumberSearch('');
                        setDebouncedSearch('');
                      }}
                    >
                      <CloseIcon fontSize="small" />
                    </IconButton>
                  </InputAdornment>
                ) : null,
              }}
            />
            <Typography variant="body2" color="text.secondary">
              Toque em um ou mais números disponíveis para selecioná-los e pagar tudo em um único QR Code PIX.
            </Typography>
          </Stack>

          {visibleFixedNumbers.length === 0 ? (
            <Paper variant="outlined" sx={{ p: 4, borderRadius: 2, textAlign: 'center' }}>
              <Typography variant="body2" color="text.secondary">
                Nenhum número encontrado para &quot;{debouncedSearch}&quot; na faixa {rangeStart}–{rangeEnd}.
              </Typography>
            </Paper>
          ) : (
            <Grid container spacing={1.5}>
              {visibleFixedNumbers.map((num) => {
              const ticket = ticketMap[num];
              const isPaid = ticket?.status === 'paid';
              const isPending = ticket?.status === 'pending';
              const isSelected = selectedNumbers.includes(num);

              const statusLabel = isPaid
                ? 'PAGO'
                : isPending
                ? 'Reservado'
                : isSelected
                ? 'Selecionado'
                : 'Disponível';

              return (
                <Grid item xs={3} sm={2.4} md={1.2} key={num}>
                  <Card
                    onClick={() => handleToggleNumber(num)}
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
                      } else if (isSelected) {
                        bgColor = BRAND_COLORS.primary;
                        borderColor = BRAND_COLORS.primary;
                        textColor = '#0B0F0D';
                      }

                      const disabled = isPaid || isPending;

                      return {
                        backgroundColor: bgColor,
                        border: `2px solid ${borderColor}`,
                        color: textColor,
                        cursor: disabled ? 'not-allowed' : 'pointer',
                        transition: 'all 0.2s ease',
                        '&:hover': {
                          transform: disabled ? 'none' : 'translateY(-3px)',
                          boxShadow: disabled ? 0 : 3,
                          borderColor: disabled ? borderColor : BRAND_COLORS.primary,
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
        </Box>
      )}

      {/* Barra flutuante de checkout múltiplo (modo fixo) */}
      {isActive && !isUnlimited && selectedNumbers.length > 0 && (
        <Box
          sx={{
            position: 'fixed',
            bottom: 16,
            left: 0,
            right: 0,
            zIndex: 1200,
            px: 2,
            pointerEvents: 'none',
          }}
        >
          <Container maxWidth="md" sx={{ pointerEvents: 'auto' }}>
            <Paper
              elevation={8}
              sx={{
                p: 2,
                borderRadius: 2,
                border: '1px solid',
                borderColor: 'primary.main',
                bgcolor: 'background.paper',
              }}
            >
              <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={2}
                alignItems={{ xs: 'stretch', sm: 'center' }}
                justifyContent="space-between"
              >
                <Box sx={{ minWidth: 0 }}>
                  <Typography variant="subtitle2" fontWeight={700}>
                    {selectedNumbers.length}{' '}
                    {selectedNumbers.length === 1 ? 'número selecionado' : 'números selecionados'} ·{' '}
                    <Box component="span" sx={{ color: 'primary.main' }}>
                      {formatBRL(selectedTotal)}
                    </Box>
                  </Typography>
                  <Stack direction="row" spacing={0.5} flexWrap="wrap" useFlexGap sx={{ mt: 0.75 }}>
                    {selectedNumbers.slice(0, 10).map((n) => (
                      <Chip
                        key={n}
                        label={`#${n}`}
                        size="small"
                        onDelete={() => handleToggleNumber(n)}
                      />
                    ))}
                    {selectedNumbers.length > 10 && (
                      <Chip label={`+${selectedNumbers.length - 10}`} size="small" variant="outlined" />
                    )}
                  </Stack>
                </Box>

                <Stack direction="row" spacing={1} justifyContent="flex-end" flexShrink={0}>
                  <Button
                    variant="text"
                    color="inherit"
                    size="small"
                    startIcon={<DeleteOutlineIcon />}
                    onClick={() => setSelectedNumbers([])}
                    disabled={submitting}
                  >
                    Limpar
                  </Button>
                  <Button
                    variant="contained"
                    color="primary"
                    disabled={submitting}
                    onClick={handleCheckout}
                    startIcon={submitting ? <CircularProgress size={18} color="inherit" /> : <QrCode2Icon />}
                    sx={{ borderRadius: 2, px: 3 }}
                  >
                    {submitting ? 'Gerando PIX...' : `Gerar PIX Unificado (${formatBRL(selectedTotal)})`}
                  </Button>
                </Stack>
              </Stack>
            </Paper>
          </Container>
        </Box>
      )}

      {/* Modal: QR Code PIX Unificado & Comprovantes Individuais */}
      <Dialog open={openQrDialog} onClose={() => setOpenQrDialog(false)} maxWidth="sm" fullWidth>
        <DialogTitle sx={{ fontWeight: 'bold', textAlign: 'center' }}>
          {isPaidSuccess
            ? 'Pagamento Confirmado!'
            : `PIX Unificado — ${orderTickets.length} ${orderTickets.length === 1 ? 'Cota' : 'Cotas'}`}
        </DialogTitle>
        <DialogContent>
          {isPaidSuccess ? (
            <Stack spacing={2.5} py={1}>
              <Box textAlign="center">
                <CheckCircleOutlineIcon sx={{ fontSize: 64, color: 'primary.main', mb: 1 }} />
                <Typography variant="h6" fontWeight="bold" color="primary.main">
                  Seus bilhetes estão confirmados!
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  Abaixo estão seus comprovantes individuais com QR Code e código de autenticidade. Eles também ficam salvos no seu Perfil.
                </Typography>
              </Box>
              {orderReceipts.map((rc) => (
                <ReceiptCard key={rc.id} receipt={rc} compact />
              ))}
            </Stack>
          ) : (
            <Box sx={{ textAlign: 'center' }}>
              <Stack direction="row" spacing={0.75} justifyContent="center" flexWrap="wrap" useFlexGap sx={{ mb: 1.5 }}>
                {orderTickets.map((t) => (
                  <Chip key={t.id || t.number} label={`#${t.number}`} size="small" color="primary" variant="outlined" />
                ))}
              </Stack>

              <Typography variant="subtitle1" fontWeight={700} gutterBottom>
                Valor total: {formatBRL(activeOrder?.total_amount)}
              </Typography>

              <Typography variant="body2" color="text.secondary" gutterBottom>
                Escaneie o QR Code abaixo com o aplicativo do seu banco:
              </Typography>

              <Box my={1.5}>
                {isExpired ? (
                  <Alert severity="error">
                    <strong>Tempo de reserva esgotado (3 minutos).</strong> Os bilhetes foram liberados para outros participantes.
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

              {activeOrder?.qr_code_base64 && (
                <Box
                  component="img"
                  src={`data:image/png;base64,${activeOrder.qr_code_base64}`}
                  alt="QR Code PIX Unificado"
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
                onClick={() => copyToClipboard(activeOrder?.qr_code)}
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

      {/* Modal Galeria de Imagens e Vídeos da Premiação */}
      <Dialog
        open={openGalleryDialog}
        onClose={() => setOpenGalleryDialog(false)}
        maxWidth="md"
        fullWidth
      >
        <DialogTitle sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontWeight: 700 }}>
          <span>Premiação — {raffle.title}</span>
          <IconButton size="small" onClick={() => setOpenGalleryDialog(false)} aria-label="Fechar galeria">
            <CloseIcon fontSize="small" />
          </IconButton>
        </DialogTitle>
        <DialogContent dividers>
          <Stack spacing={2.5}>
            {raffleMedia.map((item, idx) => (
              <Paper
                key={`${item.url}-${idx}`}
                variant="outlined"
                sx={{ borderRadius: 2, overflow: 'hidden', bgcolor: 'action.hover' }}
              >
                {item.type === 'video' ? (
                  <Box
                    component="video"
                    src={item.url}
                    controls
                    sx={{ width: '100%', maxHeight: '70vh', display: 'block', bgcolor: '#000' }}
                  />
                ) : (
                  <Box
                    component="img"
                    src={item.url}
                    alt={`${raffle.title} - foto ${idx + 1}`}
                    sx={{ width: '100%', maxHeight: '70vh', objectFit: 'contain', display: 'block', mx: 'auto' }}
                  />
                )}
              </Paper>
            ))}
          </Stack>
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setOpenGalleryDialog(false)} variant="contained" sx={{ borderRadius: 2 }}>
            Fechar
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  );
}
