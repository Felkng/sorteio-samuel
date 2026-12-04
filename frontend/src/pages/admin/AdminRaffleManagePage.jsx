import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  Card,
  CardContent,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Grid,
  IconButton,
  InputAdornment,
  MenuItem,
  Paper,
  Radio,
  RadioGroup,
  FormControlLabel,
  Stack,
  Tab,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Tabs,
  TextField,
  Typography,
} from '@mui/material';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import EmojiEventsIcon from '@mui/icons-material/EmojiEvents';
import StorefrontOutlinedIcon from '@mui/icons-material/StorefrontOutlined';
import BlockOutlinedIcon from '@mui/icons-material/BlockOutlined';
import CasinoOutlinedIcon from '@mui/icons-material/CasinoOutlined';
import SearchIcon from '@mui/icons-material/Search';
import CloseIcon from '@mui/icons-material/Close';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import EmailOutlinedIcon from '@mui/icons-material/EmailOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import { Link as RouterLink, useNavigate, useParams } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import StatusBadge from '../../components/common/StatusBadge';
import ReceiptCard from '../../components/common/ReceiptCard';
import DeleteRaffleDialog from '../../components/admin/DeleteRaffleDialog';
import {
  closeAdminRaffle,
  createAdminPhysicalSale,
  deleteAdminRaffle,
  drawAdminRaffle,
  getAdminRaffleParticipants,
  getAdminUsers,
} from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';
import { formatCPF, formatWhatsApp, isValidEmail, isValidWhatsApp, onlyDigits } from '../../utils/masks';
import { BRAND_COLORS } from '../../theme/theme';

function formatBRL(value) {
  return `R$ ${Number(value || 0).toFixed(2).replace('.', ',')}`;
}

export default function AdminRaffleManagePage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { notifySuccess, notifyError } = useNotification();
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [deletingRaffle, setDeletingRaffle] = useState(false);

  const [tab, setTab] = useState(0);
  const [raffle, setRaffle] = useState(null);
  const [participants, setParticipants] = useState([]);
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);

  // Venda Física state
  const [selectedNumbers, setSelectedNumbers] = useState([]);
  const [quantity, setQuantity] = useState(1);
  const [numberSearch, setNumberSearch] = useState('');
  const [debouncedNumberSearch, setDebouncedNumberSearch] = useState('');
  const [buyerMode, setBuyerMode] = useState('new'); // 'new' | 'existing'

  useEffect(() => {
    const handle = setTimeout(() => {
      setDebouncedNumberSearch(numberSearch.replace(/\D/g, '').trim());
    }, 300);
    return () => clearTimeout(handle);
  }, [numberSearch]);
  const [selectedUserId, setSelectedUserId] = useState('');
  const [buyerName, setBuyerName] = useState('');
  const [buyerCPF, setBuyerCPF] = useState('');
  const [buyerWhatsApp, setBuyerWhatsApp] = useState('');
  const [buyerEmail, setBuyerEmail] = useState('');
  const [submittingSale, setSubmittingSale] = useState(false);
  const [issuedReceipts, setIssuedReceipts] = useState([]);

  // Participantes filter
  const [search, setSearch] = useState('');

  // Encerramento & Apuração state
  const [closing, setClosing] = useState(false);
  const [drawMethod, setDrawMethod] = useState('system_random');
  const [externalNumber, setExternalNumber] = useState('');
  const [drawNotes, setDrawNotes] = useState('');
  const [drawing, setDrawing] = useState(false);
  const [drawResult, setDrawResult] = useState(null);

  const loadData = useCallback(async () => {
    try {
      const [partData, usersData] = await Promise.all([
        getAdminRaffleParticipants(id),
        getAdminUsers(),
      ]);
      setRaffle(partData.raffle);
      setParticipants(partData.participants || []);
      setUsers(usersData.users || []);
    } catch (err) {
      notifyError(err.message || 'Erro ao carregar dados do sorteio.');
    } finally {
      setLoading(false);
    }
  }, [id, notifyError]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const ticketMap = useMemo(() => {
    const map = {};
    participants.forEach((p) => {
      map[p.number] = p;
    });
    return map;
  }, [participants]);

  const filteredParticipants = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return participants;
    return participants.filter(
      (p) =>
        String(p.number).includes(q) ||
        (p.buyer_name || '').toLowerCase().includes(q) ||
        (p.buyer_cpf || '').includes(q) ||
        (p.buyer_email || '').toLowerCase().includes(q)
    );
  }, [participants, search]);

  const isUnlimited = raffle?.range_mode === 'unlimited';
  const rangeStart = raffle?.range_start || 1;
  const rangeEnd = raffle?.range_end || 100;
  const totalFixed = isUnlimited ? 0 : Math.max(0, rangeEnd - rangeStart + 1);
  const ticketPrice = Number(raffle?.ticket_price || 1);

  const handleToggleNumber = (num) => {
    const existing = ticketMap[num];
    if (existing) return;
    setSelectedNumbers((prev) =>
      prev.includes(num) ? prev.filter((n) => n !== num) : [...prev, num].sort((a, b) => a - b)
    );
  };

  const handlePhysicalSaleSubmit = async (e) => {
    e.preventDefault();
    if (!isUnlimited && selectedNumbers.length === 0) {
      notifyError('Selecione ao menos um número disponível na grade.');
      return;
    }
    if (isUnlimited && (!quantity || Number(quantity) < 1)) {
      notifyError('Informe ao menos 1 cota.');
      return;
    }

    let buyerPayload;
    if (buyerMode === 'existing') {
      if (!selectedUserId) {
        notifyError('Selecione um participante cadastrado.');
        return;
      }
      buyerPayload = { user_id: selectedUserId };
    } else {
      if (!buyerName.trim() || !buyerCPF.trim()) {
        notifyError('Informe nome e CPF do comprador.');
        return;
      }
      if (!buyerEmail.includes('@') || !isValidEmail(buyerEmail)) {
        notifyError('Informe um e-mail válido.');
        return;
      }
      if (!isValidWhatsApp(buyerWhatsApp)) {
        notifyError('Informe um WhatsApp válido com DDD.');
        return;
      }
      buyerPayload = {
        name: buyerName.trim(),
        cpf: buyerCPF,
        whatsapp: buyerWhatsApp,
        email: buyerEmail.trim(),
      };
    }

    setSubmittingSale(true);
    try {
      const data = await createAdminPhysicalSale(id, {
        buyer: buyerPayload,
        numbers: isUnlimited ? [] : selectedNumbers,
        quantity: isUnlimited ? Number(quantity) : 0,
      });
      notifySuccess(data.message || 'Venda física registrada com sucesso!');
      setSelectedNumbers([]);
      setBuyerName('');
      setBuyerCPF('');
      setBuyerWhatsApp('');
      setBuyerEmail('');
      setIssuedReceipts(data.receipts || []);
      await loadData();
    } catch (err) {
      notifyError(err.message || 'Erro ao registrar venda física.');
    } finally {
      setSubmittingSale(false);
    }
  };

  const handleCloseRaffle = async () => {
    setClosing(true);
    try {
      const data = await closeAdminRaffle(id);
      setRaffle(data.raffle);
      notifySuccess('Sorteio encerrado para novas compras!');
    } catch (err) {
      notifyError(err.message || 'Erro ao encerrar sorteio.');
    } finally {
      setClosing(false);
    }
  };

  const handleDrawSubmit = async (e) => {
    e.preventDefault();
    if (drawMethod === 'physical_external' && (!externalNumber || parseInt(externalNumber, 10) <= 0)) {
      notifyError('Informe o número vencedor sorteado externamente.');
      return;
    }

    setDrawing(true);
    try {
      const res = await drawAdminRaffle(id, {
        method: drawMethod,
        external_number: drawMethod === 'physical_external' ? parseInt(externalNumber, 10) : null,
        notes: drawNotes.trim(),
      });
      setDrawResult(res);
      setRaffle(res.raffle);
      notifySuccess(`Vencedor apurado: Número #${res.winner_number}!`);
    } catch (err) {
      notifyError(err.message || 'Erro ao realizar apuração.');
    } finally {
      setDrawing(false);
    }
  };

  const winnerParticipant = useMemo(() => {
    if (raffle?.winner_number == null) return null;
    return ticketMap[raffle.winner_number] || null;
  }, [raffle, ticketMap]);

  const winnerName = drawResult?.winner_user?.name || winnerParticipant?.buyer_name || '';
  const winnerWhatsApp = drawResult?.winner_user?.whatsapp || winnerParticipant?.buyer_whatsapp || '';
  const winnerEmail = drawResult?.winner_user?.email || winnerParticipant?.buyer_email || '';

  const winnerWhatsAppUrl = useMemo(() => {
    const digits = onlyDigits(winnerWhatsApp);
    if (!digits) return '';
    const phone = digits.startsWith('55') && digits.length >= 12 ? digits : `55${digits}`;
    const msg = `Olá${winnerName ? `, ${winnerName}` : ''}! Parabéns! Você foi o vencedor do sorteio "${raffle?.title || ''}" com o número #${raffle?.winner_number}!`;
    return `https://wa.me/${phone}?text=${encodeURIComponent(msg)}`;
  }, [winnerWhatsApp, winnerName, raffle]);

  const winnerEmailUrl = useMemo(() => {
    if (!winnerEmail) return '';
    const subject = `Parabéns! Você venceu o sorteio ${raffle?.title || ''}`;
    const body = `Olá${winnerName ? `, ${winnerName}` : ''}!\n\nParabéns! Seu bilhete #${raffle?.winner_number} foi o grande vencedor do sorteio "${raffle?.title || ''}".\n\nEntre em contato para combinarmos a entrega do seu prêmio!`;
    return `mailto:${winnerEmail}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
  }, [winnerEmail, winnerName, raffle]);

  return (
    <AdminLayout
      title={raffle ? raffle.title : 'Gerenciar Sorteio'}
      subtitle={raffle ? `Operação de venda física, lista de participantes e apuração oficial.` : undefined}
      action={
        <Button
          component={RouterLink}
          to="/admin/sorteios"
          startIcon={<ArrowBackIcon />}
          sx={{ borderRadius: 2 }}
        >
          Voltar aos Sorteios
        </Button>
      }
    >
      {loading ? (
        <Box display="flex" justifyContent="center" py={8}>
          <CircularProgress />
        </Box>
      ) : !raffle ? (
        <Alert severity="error">Sorteio não encontrado.</Alert>
      ) : (
        <Stack spacing={3}>
          <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap>
            <StatusBadge status={raffle.status} />
            <Chip
              size="small"
              variant="outlined"
              label={isUnlimited ? 'Faixa Ilimitada' : `Faixa ${rangeStart}–${rangeEnd}`}
            />
            <Chip
              size="small"
              color="secondary"
              label={`Cota: ${formatBRL(ticketPrice)}`}
              sx={{ fontWeight: 700 }}
            />
            <Chip
              size="small"
              color="primary"
              variant="outlined"
              label={`Pagas: ${participants.filter((p) => p.status === 'paid').length}`}
            />
          </Stack>

          <Paper variant="outlined" sx={{ borderRadius: 2, overflow: 'hidden' }}>
            <Tabs
              value={tab}
              onChange={(_, v) => setTab(v)}
              sx={{ borderBottom: '1px solid', borderColor: 'divider', px: 2 }}
            >
              <Tab label="Venda Física" />
              <Tab label={`Participantes (${participants.length})`} />
              <Tab label="Encerrar & Apurar" />
            </Tabs>

            <Box sx={{ p: { xs: 2.5, md: 3.5 } }}>
              {/* ABA 0 — VENDA FÍSICA */}
              {tab === 0 && (
                <Box component="form" onSubmit={handlePhysicalSaleSubmit}>
                  {raffle.status !== 'active' ? (
                    <Alert severity="info">
                      Este sorteio não está ativo. Apenas sorteios com status <strong>Ativo</strong> aceitam novas vendas físicas.
                    </Alert>
                  ) : (
                    <Stack spacing={3.5}>
                      <Box>
                        <Typography variant="subtitle1" fontWeight={700} gutterBottom>
                          1. Selecione {isUnlimited ? 'a quantidade de cotas' : 'os números vendidos fisicamente'}
                        </Typography>
                        {isUnlimited ? (
                          <Stack direction="row" spacing={2} alignItems="center" maxWidth={360}>
                            <TextField
                              label="Quantidade de cotas"
                              type="number"
                              size="small"
                              fullWidth
                              value={quantity}
                              onChange={(e) => setQuantity(Math.max(1, Math.min(500, parseInt(e.target.value || '1', 10))))}
                              inputProps={{ min: 1, max: 500 }}
                            />
                            <Typography variant="subtitle1" fontWeight={700} color="primary.main" noWrap>
                              {formatBRL(quantity * ticketPrice)}
                            </Typography>
                          </Stack>
                        ) : (
                          <>
                            <TextField
                              size="small"
                              placeholder="Pesquisar número (ex: 42)..."
                              value={numberSearch}
                              onChange={(e) => setNumberSearch(e.target.value)}
                              inputProps={{ inputMode: 'numeric', 'aria-label': 'Pesquisar número físico' }}
                              sx={{ mb: 2, width: { xs: '100%', sm: 260 } }}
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
                                      onClick={() => {
                                        setNumberSearch('');
                                        setDebouncedNumberSearch('');
                                      }}
                                    >
                                      <CloseIcon fontSize="small" />
                                    </IconButton>
                                  </InputAdornment>
                                ) : null,
                              }}
                            />
                            <Grid container spacing={1}>
                              {Array.from({ length: totalFixed }, (_, i) => rangeStart + i)
                                .filter((num) => !debouncedNumberSearch || String(num).includes(debouncedNumberSearch))
                                .map((num) => {
                                const existing = ticketMap[num];
                                const isPaid = existing?.status === 'paid';
                                const isPending = existing?.status === 'pending';
                                const isSelected = selectedNumbers.includes(num);
                                const disabled = Boolean(existing);

                                return (
                                  <Grid item xs={3} sm={2} md={1.2} key={num}>
                                    <Card
                                      onClick={() => handleToggleNumber(num)}
                                      sx={(t) => {
                                        const isDark = t.palette.mode === 'dark';
                                        let bg = isDark ? t.palette.background.paper : '#ffffff';
                                        let border = isDark ? 'rgba(255,255,255,0.14)' : '#cbd5e1';
                                        let color = t.palette.text.primary;

                                        if (isPaid) {
                                          bg = isDark ? 'rgba(117, 184, 128, 0.2)' : '#e6f4e8';
                                          border = BRAND_COLORS.primary;
                                        } else if (isPending) {
                                          bg = isDark ? 'rgba(230, 222, 6, 0.16)' : '#fcfad2';
                                          border = BRAND_COLORS.warning;
                                        } else if (isSelected) {
                                          bg = BRAND_COLORS.primary;
                                          border = BRAND_COLORS.primary;
                                          color = '#0B0F0D';
                                        }

                                        return {
                                          backgroundColor: bg,
                                          border: `2px solid ${border}`,
                                          color,
                                          cursor: disabled ? 'not-allowed' : 'pointer',
                                          opacity: disabled ? 0.65 : 1,
                                        };
                                      }}
                                    >
                                      <CardContent sx={{ p: '8px !important', textAlign: 'center' }}>
                                        <Typography variant="body2" fontWeight={700} color="inherit">
                                          #{num}
                                        </Typography>
                                      </CardContent>
                                    </Card>
                                  </Grid>
                                );
                              })}
                            </Grid>
                            {selectedNumbers.length > 0 && (
                              <Typography variant="body2" fontWeight={600} color="primary.main" sx={{ mt: 1.5 }}>
                                Selecionados ({selectedNumbers.length}): {selectedNumbers.map((n) => `#${n}`).join(', ')} · Total:{' '}
                                {formatBRL(selectedNumbers.length * ticketPrice)}
                              </Typography>
                            )}
                          </>
                        )}
                      </Box>

                      <Divider />

                      <Box>
                        <Typography variant="subtitle1" fontWeight={700} gutterBottom>
                          2. Dados do Comprador
                        </Typography>
                        <RadioGroup
                          row
                          value={buyerMode}
                          onChange={(e) => setBuyerMode(e.target.value)}
                          sx={{ mb: 2 }}
                        >
                          <FormControlLabel value="new" control={<Radio />} label="Informar dados do comprador" />
                          <FormControlLabel value="existing" control={<Radio />} label="Selecionar usuário cadastrado" />
                        </RadioGroup>

                        {buyerMode === 'existing' ? (
                          <TextField
                            select
                            label="Participante cadastrado"
                            fullWidth
                            value={selectedUserId}
                            onChange={(e) => setSelectedUserId(e.target.value)}
                            sx={{ maxWidth: 480 }}
                          >
                            {users.map((u) => (
                              <MenuItem key={u.id} value={u.id}>
                                {u.name} ({formatCPF(u.cpf)} · {u.email})
                              </MenuItem>
                            ))}
                          </TextField>
                        ) : (
                          <Box
                            sx={{
                              display: 'grid',
                              gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' },
                              gap: 2,
                              width: '100%',
                              maxWidth: 720,
                            }}
                          >
                            <TextField
                              label="Nome completo"
                              required
                              fullWidth
                              size="small"
                              value={buyerName}
                              onChange={(e) => setBuyerName(e.target.value)}
                            />
                            <TextField
                              label="CPF"
                              required
                              fullWidth
                              size="small"
                              value={buyerCPF}
                              onChange={(e) => setBuyerCPF(formatCPF(e.target.value))}
                              inputProps={{ maxLength: 14 }}
                            />
                            <TextField
                              label="WhatsApp com DDD"
                              required
                              fullWidth
                              size="small"
                              value={buyerWhatsApp}
                              onChange={(e) => setBuyerWhatsApp(formatWhatsApp(e.target.value))}
                              inputProps={{ maxLength: 15 }}
                            />
                            <TextField
                              label="E-mail"
                              type="email"
                              required
                              fullWidth
                              size="small"
                              value={buyerEmail}
                              onChange={(e) => setBuyerEmail(e.target.value)}
                            />
                          </Box>
                        )}
                      </Box>

                      <Box>
                        <Button
                          type="submit"
                          variant="contained"
                          size="large"
                          disabled={submittingSale}
                          startIcon={submittingSale ? <CircularProgress size={18} color="inherit" /> : <StorefrontOutlinedIcon />}
                          sx={{ borderRadius: 2, px: 4 }}
                        >
                          {submittingSale ? 'Registrando...' : 'Registrar Venda Física e Emitir Comprovantes'}
                        </Button>
                      </Box>
                    </Stack>
                  )}
                </Box>
              )}

              {/* ABA 1 — PARTICIPANTES */}
              {tab === 1 && (
                <Stack spacing={2.5}>
                  <TextField
                    size="small"
                    placeholder="Buscar por número, nome, CPF ou e-mail..."
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    sx={{ maxWidth: 420 }}
                  />
                  <TableContainer>
                    <Table size="small">
                      <TableHead>
                        <TableRow>
                          <TableCell>Número</TableCell>
                          <TableCell>Participante</TableCell>
                          <TableCell>Contato</TableCell>
                          <TableCell>Origem</TableCell>
                          <TableCell>Status</TableCell>
                        </TableRow>
                      </TableHead>
                      <TableBody>
                        {filteredParticipants.map((p) => (
                          <TableRow key={p.ticket_id} hover>
                            <TableCell>
                              <Typography variant="body2" fontWeight={700}>
                                #{p.number}
                              </Typography>
                            </TableCell>
                            <TableCell>
                              <Typography variant="body2" fontWeight={600}>
                                {p.buyer_name || '—'}
                              </Typography>
                              <Typography variant="caption" color="text.secondary">
                                {formatCPF(p.buyer_cpf || '')}
                              </Typography>
                            </TableCell>
                            <TableCell>
                              <Typography variant="caption" display="block">
                                {formatWhatsApp(p.buyer_whatsapp || '')}
                              </Typography>
                              <Typography variant="caption" color="text.secondary">
                                {p.buyer_email}
                              </Typography>
                            </TableCell>
                            <TableCell>
                              <Chip
                                size="small"
                                variant="outlined"
                                label={p.origin === 'physical_manual' ? 'Venda Física' : 'PIX Online'}
                              />
                            </TableCell>
                            <TableCell>
                              <StatusBadge status={p.status} />
                            </TableCell>
                          </TableRow>
                        ))}
                        {filteredParticipants.length === 0 && (
                          <TableRow>
                            <TableCell colSpan={5} align="center" sx={{ py: 4 }}>
                              <Typography variant="body2" color="text.secondary">
                                Nenhum participante encontrado.
                              </Typography>
                            </TableCell>
                          </TableRow>
                        )}
                      </TableBody>
                    </Table>
                  </TableContainer>
                </Stack>
              )}

              {/* ABA 2 — ENCERRAMENTO & APURAÇÃO */}
              {tab === 2 && (
                <Stack spacing={3}>
                  {raffle.status === 'drawn' ? (
                    <Paper
                      variant="outlined"
                      sx={{
                        p: 4,
                        borderRadius: 2,
                        borderWidth: 2,
                        borderColor: 'primary.main',
                        textAlign: 'center',
                      }}
                    >
                      <EmojiEventsIcon color="primary" sx={{ fontSize: 56, mb: 1 }} />
                      <Typography variant="overline" color="primary" fontWeight={700} display="block">
                        Vencedor Oficial Apurado
                      </Typography>
                      <Typography variant="h4" fontWeight={700} gutterBottom>
                        Número #{raffle.winner_number}
                      </Typography>
                      {(drawResult?.winner_user || winnerParticipant) && (
                        <Typography variant="body1" sx={{ mb: 1 }}>
                          <strong>Titular:</strong>{' '}
                          {drawResult?.winner_user?.name || winnerParticipant?.buyer_name} ·{' '}
                          {formatWhatsApp(drawResult?.winner_user?.whatsapp || winnerParticipant?.buyer_whatsapp || '')}
                        </Typography>
                      )}
                      <Typography variant="body2" color="text.secondary">
                        Método: {raffle.draw_method === 'system_random' ? 'Sorteio Automático pelo Sistema' : 'Sorteio Físico'}
                        {raffle.draw_notes ? ` · ${raffle.draw_notes}` : ''}
                      </Typography>

                      {(winnerWhatsAppUrl || winnerEmailUrl) && (
                        <Stack
                          direction={{ xs: 'column', sm: 'row' }}
                          spacing={1.5}
                          justifyContent="center"
                          sx={{ mt: 3 }}
                        >
                          {winnerWhatsAppUrl && (
                            <Button
                              component="a"
                              href={winnerWhatsAppUrl}
                              target="_blank"
                              rel="noopener noreferrer"
                              variant="contained"
                              color="primary"
                              startIcon={<WhatsAppIcon />}
                              sx={{ borderRadius: 2 }}
                            >
                              Contatar via WhatsApp
                            </Button>
                          )}
                          {winnerEmailUrl && (
                            <Button
                              component="a"
                              href={winnerEmailUrl}
                              variant="outlined"
                              color="primary"
                              startIcon={<EmailOutlinedIcon />}
                              sx={{ borderRadius: 2 }}
                            >
                              Contatar por E-mail
                            </Button>
                          )}
                        </Stack>
                      )}
                    </Paper>
                  ) : (
                    <>
                      {raffle.status === 'active' && (
                        <Paper variant="outlined" sx={{ p: 2.5, borderRadius: 3 }}>
                          <Stack
                            direction={{ xs: 'column', sm: 'row' }}
                            spacing={2}
                            alignItems={{ sm: 'center' }}
                            justifyContent="space-between"
                          >
                            <Box>
                              <Typography variant="subtitle1" fontWeight={700}>
                                Encerrar vendas deste sorteio
                              </Typography>
                              <Typography variant="body2" color="text.secondary">
                                Bloqueia novas compras online e físicas antes da apuração oficial.
                              </Typography>
                            </Box>
                            <Button
                              variant="outlined"
                              color="warning"
                              disabled={closing}
                              startIcon={<BlockOutlinedIcon />}
                              onClick={handleCloseRaffle}
                              sx={{ borderRadius: 2 }}
                            >
                              {closing ? 'Encerrando...' : 'Encerrar Sorteio'}
                            </Button>
                          </Stack>
                        </Paper>
                      )}

                      <Box component="form" onSubmit={handleDrawSubmit}>
                        <Stack spacing={2.5} maxWidth={560}>
                          <Typography variant="subtitle1" fontWeight={700}>
                            Apurar Vencedor
                          </Typography>
                          <RadioGroup
                            value={drawMethod}
                            onChange={(e) => setDrawMethod(e.target.value)}
                          >
                            <FormControlLabel
                              value="system_random"
                              control={<Radio />}
                              label="Sorteio Automático pelo Sistema "
                            />
                            <FormControlLabel
                              value="physical_external"
                              control={<Radio />}
                              label="Sorteio Físico"
                            />
                          </RadioGroup>

                          {drawMethod === 'physical_external' && (
                            <TextField
                              label="Número sorteado"
                              type="number"
                              required
                              size="small"
                              value={externalNumber}
                              onChange={(e) => setExternalNumber(e.target.value)}
                            />
                          )}

                          <TextField
                            label="Observação / Auditoria (opcional)"
                            placeholder="Ex: Apurado ao vivo no Instagram"
                            multiline
                            minRows={2}
                            size="small"
                            value={drawNotes}
                            onChange={(e) => setDrawNotes(e.target.value)}
                          />

                          <Button
                            type="submit"
                            variant="contained"
                            size="large"
                            disabled={drawing}
                            startIcon={drawing ? <CircularProgress size={18} color="inherit" /> : <CasinoOutlinedIcon />}
                            sx={{ borderRadius: 2, alignSelf: 'flex-start', px: 4 }}
                          >
                            {drawing ? 'Apurando...' : 'Confirmar Apuração'}
                          </Button>
                        </Stack>
                      </Box>
                    </>
                  )}

                  <Divider />

                  <Paper
                    variant="outlined"
                    sx={{
                      p: 2.5,
                      borderRadius: 2,
                      borderColor: 'error.main',
                    }}
                  >
                    <Stack
                      direction={{ xs: 'column', sm: 'row' }}
                      justifyContent="space-between"
                      alignItems={{ xs: 'flex-start', sm: 'center' }}
                      spacing={2}
                    >
                      <Box>
                        <Typography variant="subtitle1" fontWeight={700} color="error.main">
                          Apagar este sorteio
                        </Typography>
                        <Typography variant="body2" color="text.secondary">
                          Remove permanentemente o sorteio, pedidos, bilhetes e comprovantes vinculados.
                        </Typography>
                      </Box>
                      <Button
                        variant="outlined"
                        color="error"
                        startIcon={<DeleteOutlineIcon fontSize="small" />}
                        onClick={() => setDeleteDialogOpen(true)}
                        sx={{ borderRadius: 2, flexShrink: 0 }}
                      >
                        Apagar Sorteio
                      </Button>
                    </Stack>
                  </Paper>
                </Stack>
              )}
            </Box>
          </Paper>
        </Stack>
      )}

      {/* Modal de Comprovantes Emitidos na Venda Física */}
      <Dialog
        open={issuedReceipts.length > 0}
        onClose={() => setIssuedReceipts([])}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle sx={{ fontWeight: 700 }}>
          Comprovantes Oficiais Emitidos ({issuedReceipts.length})
        </DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ mt: 1 }}>
            <Alert severity="success">
              Venda física confirmada! Compartilhe ou imprima os comprovantes abaixo para o comprador.
            </Alert>
            {issuedReceipts.map((rc) => (
              <ReceiptCard key={rc.id} receipt={rc} />
            ))}
          </Stack>
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setIssuedReceipts([])} variant="contained" sx={{ borderRadius: 2 }}>
            Fechar
          </Button>
        </DialogActions>
      </Dialog>

      <DeleteRaffleDialog
        open={deleteDialogOpen}
        raffle={raffle}
        deleting={deletingRaffle}
        onClose={() => setDeleteDialogOpen(false)}
        onConfirm={async (rf) => {
          setDeletingRaffle(true);
          try {
            await deleteAdminRaffle(rf.id);
            notifySuccess(`Sorteio "${rf.title}" apagado com sucesso.`);
            setDeleteDialogOpen(false);
            navigate('/admin/sorteios', { replace: true });
          } catch (err) {
            notifyError(err.message || 'Erro ao apagar sorteio.');
          } finally {
            setDeletingRaffle(false);
          }
        }}
      />
    </AdminLayout>
  );
}
