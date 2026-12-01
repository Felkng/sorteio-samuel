import React, { useEffect, useMemo, useState } from 'react';
import {
  Box,
  Button,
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
  Stack,
  Tab,
  Tabs,
  TextField,
  Typography,
} from '@mui/material';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import ConfirmationNumberOutlinedIcon from '@mui/icons-material/ConfirmationNumberOutlined';
import ArrowForwardIcon from '@mui/icons-material/ArrowForward';
import LogoutIcon from '@mui/icons-material/Logout';
import VerifiedOutlinedIcon from '@mui/icons-material/VerifiedOutlined';
import { Link as RouterLink, Navigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { useNotification } from '../../contexts/NotificationContext';
import { getMe, updatePassword, updateProfile } from '../../services/api';
import StatusBadge from '../../components/common/StatusBadge';
import PasswordField from '../../components/common/PasswordField';
import ReceiptCard from '../../components/common/ReceiptCard';
import { formatCPF, formatWhatsApp, isValidEmail, isValidWhatsApp } from '../../utils/masks';

function formatTicketDate(value) {
  if (!value) return '';
  try {
    return new Date(value).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    });
  } catch {
    return '';
  }
}

export default function ProfilePage() {
  const { user, isAuthenticated, setUser, logout } = useAuth();
  const { notifySuccess, notifyError } = useNotification();

  // Aba 0 (padrão): Meus Sorteios e Comprovantes
  const [tab, setTab] = useState(0);
  const [tickets, setTickets] = useState([]);
  const [receipts, setReceipts] = useState([]);
  const [selectedReceipt, setSelectedReceipt] = useState(null);
  const [loading, setLoading] = useState(true);

  // Form Meus Dados
  const [name, setName] = useState(user?.name || '');
  const [email, setEmail] = useState(user?.email || '');
  const [whatsapp, setWhatsapp] = useState(formatWhatsApp(user?.whatsapp || ''));
  const [savingProfile, setSavingProfile] = useState(false);

  // Form Senha
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [savingPass, setSavingPass] = useState(false);

  useEffect(() => {
    if (!isAuthenticated) return;
    let active = true;
    getMe()
      .then((data) => {
        if (!active) return;
        if (data.user) {
          setUser(data.user);
          setName(data.user.name || '');
          setEmail(data.user.email || '');
          setWhatsapp(formatWhatsApp(data.user.whatsapp || ''));
        }
        setTickets(data.tickets || []);
        setReceipts(data.receipts || []);
      })
      .catch(() => {})
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [isAuthenticated, setUser]);

  // Agrupa comprovantes por sorteio para visualização clara
  const groupedRaffles = useMemo(() => {
    const groups = new Map();
    receipts.forEach((rc) => {
      const key = rc.raffle_id || 'outros';
      if (!groups.has(key)) {
        groups.set(key, {
          raffle_id: rc.raffle_id,
          raffle_title: rc.raffle_title || 'Sorteio Solidário',
          items: [],
        });
      }
      groups.get(key).items.push(rc);
    });
    return Array.from(groups.values());
  }, [receipts]);

  if (!isAuthenticated) {
    return (
      <Navigate
        to="/login"
        state={{ from: '/perfil', notice: 'Entre na sua conta para acessar seu perfil.' }}
        replace
      />
    );
  }

  const handleSaveProfile = async (e) => {
    e.preventDefault();
    if (!email.includes('@') || !isValidEmail(email)) {
      notifyError('Informe um e-mail válido contendo @.');
      return;
    }
    if (!isValidWhatsApp(whatsapp)) {
      notifyError('Informe um WhatsApp válido com DDD e 8 ou 9 dígitos.');
      return;
    }
    setSavingProfile(true);
    try {
      const data = await updateProfile({ name, email, whatsapp });
      setUser(data.user);
      notifySuccess('Dados atualizados com sucesso!');
    } catch (err) {
      notifyError(err.message || 'Erro ao atualizar dados.');
    } finally {
      setSavingProfile(false);
    }
  };

  const handleSavePassword = async (e) => {
    e.preventDefault();
    if (newPassword !== confirmPassword) {
      notifyError('A nova senha e a confirmação não conferem.');
      return;
    }
    setSavingPass(true);
    try {
      await updatePassword({ current_password: currentPassword, new_password: newPassword });
      notifySuccess('Senha alterada com sucesso!');
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
    } catch (err) {
      notifyError(err.message || 'Erro ao alterar senha.');
    } finally {
      setSavingPass(false);
    }
  };

  const totalParticipations = receipts.length + tickets.length;

  return (
    <Container maxWidth="lg" sx={{ py: { xs: 4, md: 5 } }}>
      <Stack spacing={4}>
        {/* Cabeçalho de página inteira (não modal) */}
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          justifyContent="space-between"
          alignItems={{ xs: 'flex-start', sm: 'center' }}
          spacing={2}
        >
          <Box>
            <Typography variant="h4" component="h1" fontWeight={700}>
              {user?.name || 'Meu Perfil'}
            </Typography>
            <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
              {user?.email} · {totalParticipations}{' '}
              {totalParticipations === 1 ? 'bilhete registrado' : 'bilhetes registrados'}
            </Typography>
          </Box>
          <Button
            variant="outlined"
            color="error"
            startIcon={<LogoutIcon fontSize="small" />}
            onClick={logout}
            sx={{ borderRadius: 2 }}
          >
            Sair
          </Button>
        </Stack>

        {/* Navegação em abas diretamente sobre a página */}
        <Box sx={{ borderBottom: '1px solid', borderColor: 'divider' }}>
          <Tabs
            value={tab}
            onChange={(_, v) => setTab(v)}
            variant="scrollable"
            scrollButtons="auto"
            allowScrollButtonsMobile
          >
            <Tab label={`Minhas Participações (${totalParticipations})`} />
            <Tab label="Meus Dados" />
            <Tab label="Alterar Senha" />
          </Tabs>
        </Box>

        {/* ABA 0 (PADRÃO): SORTEIOS E COMPROVANTES */}
        {tab === 0 && (
          <Box>
            {loading ? (
              <Box display="flex" justifyContent="center" py={6}>
                <CircularProgress color="primary" />
              </Box>
            ) : totalParticipations === 0 ? (
              <Paper
                variant="outlined"
                sx={{
                  p: { xs: 4, md: 6 },
                  borderRadius: 2,
                  textAlign: 'center',
                }}
              >
                <ConfirmationNumberOutlinedIcon sx={{ fontSize: 44, color: 'text.secondary', mb: 1.5 }} />
                <Typography variant="h6" fontWeight={700} gutterBottom>
                  Você ainda não participa de nenhum sorteio
                </Typography>
                <Typography variant="body2" color="text.secondary" sx={{ mb: 3, maxWidth: 420, mx: 'auto' }}>
                  Escolha seus números da sorte nos sorteios ativos e acompanhe seus comprovantes oficiais aqui.
                </Typography>
                <Button
                  component={RouterLink}
                  to="/sorteios"
                  variant="contained"
                  endIcon={<ArrowForwardIcon />}
                  sx={{ borderRadius: 2 }}
                >
                  Ver Sorteios Ativos
                </Button>
              </Paper>
            ) : (
              <Stack spacing={4}>
                {groupedRaffles.map((group) => (
                  <Box key={group.raffle_id || group.raffle_title}>
                    <Stack
                      direction={{ xs: 'column', sm: 'row' }}
                      justifyContent="space-between"
                      alignItems={{ xs: 'flex-start', sm: 'center' }}
                      spacing={1}
                      mb={2}
                    >
                      <Box>
                        <Typography variant="h6" fontWeight={700}>
                          {group.raffle_title}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {group.items.length} {group.items.length === 1 ? 'comprovante oficial' : 'comprovantes oficiais'}
                        </Typography>
                      </Box>
                      {group.raffle_id && (
                        <Button
                          component={RouterLink}
                          to={`/sorteios/${group.raffle_id}`}
                          size="small"
                          endIcon={<ArrowForwardIcon fontSize="small" />}
                        >
                          Abrir Sorteio
                        </Button>
                      )}
                    </Stack>

                    <Box
                      sx={{
                        display: 'grid',
                        gridTemplateColumns: { xs: '1fr', sm: 'repeat(2, 1fr)', md: 'repeat(3, 1fr)' },
                        gap: 2,
                        width: '100%',
                      }}
                    >
                      {group.items.map((rc) => (
                        <Paper
                          key={rc.id}
                          variant="outlined"
                          sx={{
                            borderRadius: 2,
                            overflow: 'hidden',
                            height: '100%',
                            display: 'flex',
                            flexDirection: 'column',
                            justifyContent: 'space-between',
                            minWidth: 0,
                            borderLeft: '4px solid',
                            borderLeftColor: 'primary.main',
                            transition: 'border-color 0.2s ease, transform 0.2s ease',
                            '&:hover': {
                              borderColor: 'primary.main',
                              transform: 'translateY(-2px)',
                            },
                          }}
                        >
                          <Box sx={{ p: 2.25 }}>
                            <Stack direction="row" justifyContent="space-between" alignItems="flex-start" spacing={1}>
                              <Box>
                                <Typography variant="caption" color="text.secondary" sx={{ display: 'block', lineHeight: 1.2 }}>
                                  Número da sorte
                                </Typography>
                                <Typography variant="h5" fontWeight={800} color="text.primary" sx={{ mt: 0.25 }}>
                                  Bilhete #{rc.number}
                                </Typography>
                              </Box>
                              <StatusBadge status="paid" />
                            </Stack>

                            <Stack direction="row" spacing={0.75} alignItems="center" sx={{ mt: 2 }}>
                              <VerifiedOutlinedIcon sx={{ fontSize: 16, color: 'primary.main' }} />
                              <Typography variant="caption" color="text.secondary">
                                {rc.issued_at
                                  ? `Confirmado em ${formatTicketDate(rc.issued_at)}`
                                  : 'Comprovante oficial disponível'}
                              </Typography>
                            </Stack>
                          </Box>

                          <Box sx={{ px: 2.25, pb: 2.25, pt: 1.5, borderTop: '1px dashed', borderColor: 'divider' }}>
                            <Button
                              size="small"
                              variant="outlined"
                              color="primary"
                              fullWidth
                              startIcon={<QrCode2Icon fontSize="small" />}
                              onClick={() => setSelectedReceipt(rc)}
                              sx={{ borderRadius: 2 }}
                            >
                              Ver Comprovante
                            </Button>
                          </Box>
                        </Paper>
                      ))}
                    </Box>
                  </Box>
                ))}

                {tickets.length > 0 && (
                  <Box>
                    {groupedRaffles.length > 0 && <Divider sx={{ mb: 3 }} />}
                    <Typography variant="subtitle1" fontWeight={700} mb={2}>
                      Outras Reservas
                    </Typography>
                    <Box
                      sx={{
                        display: 'grid',
                        gridTemplateColumns: { xs: '1fr', sm: 'repeat(2, 1fr)', md: 'repeat(3, 1fr)' },
                        gap: 2,
                        width: '100%',
                      }}
                    >
                      {tickets.map((tk) => (
                        <Paper
                          key={tk.id}
                          variant="outlined"
                          sx={{
                            p: 2,
                            borderRadius: 2,
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            minWidth: 0,
                          }}
                        >
                          <Box>
                            <Typography variant="subtitle1" fontWeight={700}>
                              Bilhete #{tk.number}
                            </Typography>
                            <Typography variant="caption" color="text.secondary">
                              Valor: R$ {Number(tk.amount || 1).toFixed(2).replace('.', ',')}
                            </Typography>
                          </Box>
                          <StatusBadge status={tk.status} />
                        </Paper>
                      ))}
                    </Box>
                  </Box>
                )}
              </Stack>
            )}
          </Box>
        )}

        {/* ABA 1: MEUS DADOS */}
        {tab === 1 && (
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: { xs: '1fr', md: '1fr 2fr' },
              gap: { xs: 3, md: 4 },
              width: '100%',
            }}
          >
            <Box sx={{ minWidth: 0 }}>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                Dados Pessoais
              </Typography>
              <Typography variant="body2" color="text.secondary">
                Mantenha seu e-mail e WhatsApp atualizados para receber notificações e comprovantes das suas participações.
              </Typography>
            </Box>
            <Box component="form" onSubmit={handleSaveProfile} sx={{ width: '100%', maxWidth: 540, minWidth: 0 }}>
              <Stack spacing={2.5} sx={{ width: '100%' }}>
                <TextField
                  label="Nome completo"
                  required
                  fullWidth
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                />
                <TextField
                  label="CPF"
                  fullWidth
                  value={formatCPF(user?.cpf || '')}
                  disabled
                  helperText="Para corrigir o CPF, entre em contato com o administrador"
                />
                <TextField
                  label="E-mail"
                  type="email"
                  required
                  fullWidth
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                />
                <TextField
                  label="WhatsApp"
                  required
                  fullWidth
                  value={whatsapp}
                  onChange={(e) => setWhatsapp(formatWhatsApp(e.target.value))}
                  inputProps={{ maxLength: 15, inputMode: 'numeric' }}
                />
                <Button
                  type="submit"
                  variant="contained"
                  color="primary"
                  disabled={savingProfile}
                  sx={{ borderRadius: 2, alignSelf: 'flex-start', px: 4 }}
                >
                  {savingProfile ? <CircularProgress size={20} color="inherit" /> : 'Salvar Alterações'}
                </Button>
              </Stack>
            </Box>
          </Box>
        )}

        {/* ABA 2: ALTERAR SENHA */}
        {tab === 2 && (
          <Box
            sx={{
              display: 'grid',
              gridTemplateColumns: { xs: '1fr', md: '1fr 2fr' },
              gap: { xs: 3, md: 4 },
              width: '100%',
            }}
          >
            <Box sx={{ minWidth: 0 }}>
              <Typography variant="h6" fontWeight={700} gutterBottom>
                Segurança da Conta
              </Typography>
              <Typography variant="body2" color="text.secondary">
                Escolha uma senha com pelo menos 6 caracteres para proteger o acesso aos seus comprovantes.
              </Typography>
            </Box>
            <Box component="form" onSubmit={handleSavePassword} sx={{ width: '100%', maxWidth: 540, minWidth: 0 }}>
              <Stack spacing={2.5} sx={{ width: '100%' }}>
                <PasswordField
                  label="Senha atual"
                  required
                  fullWidth
                  value={currentPassword}
                  onChange={(e) => setCurrentPassword(e.target.value)}
                />
                <PasswordField
                  label="Nova senha"
                  required
                  fullWidth
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  helperText="Mínimo de 6 caracteres"
                />
                <PasswordField
                  label="Confirmar nova senha"
                  required
                  fullWidth
                  value={confirmPassword}
                  onChange={(e) => setConfirmPassword(e.target.value)}
                />
                <Button
                  type="submit"
                  variant="contained"
                  color="primary"
                  disabled={savingPass}
                  sx={{ borderRadius: 2, alignSelf: 'flex-start', px: 4 }}
                >
                  {savingPass ? <CircularProgress size={20} color="inherit" /> : 'Alterar Senha'}
                </Button>
              </Stack>
            </Box>
          </Box>
        )}
      </Stack>

      <Dialog
        open={Boolean(selectedReceipt)}
        onClose={() => setSelectedReceipt(null)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle sx={{ fontWeight: 700 }}>
          Comprovante do Bilhete #{selectedReceipt?.number}
        </DialogTitle>
        <DialogContent>
          <ReceiptCard receipt={selectedReceipt} />
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setSelectedReceipt(null)} variant="contained" sx={{ borderRadius: 2 }}>
            Fechar
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  );
}
