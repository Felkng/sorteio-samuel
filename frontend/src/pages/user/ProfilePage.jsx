import React, { useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Paper,
  Stack,
  Tab,
  Tabs,
  TextField,
  Typography,
} from '@mui/material';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import { Navigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { useNotification } from '../../contexts/NotificationContext';
import { getMe, updatePassword, updateProfile } from '../../services/api';
import StatusBadge from '../../components/common/StatusBadge';
import PasswordField from '../../components/common/PasswordField';
import ReceiptCard from '../../components/common/ReceiptCard';
import { formatCPF, formatWhatsApp, isValidEmail, isValidWhatsApp } from '../../utils/masks';

export default function ProfilePage() {
  const { user, isAuthenticated, setUser, logout } = useAuth();
  const { notifySuccess, notifyError } = useNotification();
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

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: '/perfil', notice: 'Entre na sua conta para acessar seu perfil.' }} replace />;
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

  return (
    <Container maxWidth="md" sx={{ mt: 5 }}>
      <Stack direction="row" justifyContent="space-between" alignItems="center" mb={3}>
        <Box>
          <Typography variant="h4" component="h1">
            Meu Perfil
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Gerencie seus dados pessoais, senha e acompanhe suas participações.
          </Typography>
        </Box>
        <Button variant="outlined" color="error" onClick={logout} sx={{ borderRadius: 9999 }}>
          Sair
        </Button>
      </Stack>

      <Paper elevation={0} sx={{ borderRadius: 4, border: '1px solid', borderColor: 'divider', overflow: 'hidden' }}>
        <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ borderBottom: '1px solid', borderColor: 'divider', px: 2 }}>
          <Tab label="Meus Dados" />
          <Tab label="Alterar Senha" />
          <Tab label={`Minhas Participações (${receipts.length + tickets.length})`} />
        </Tabs>

        <Box sx={{ p: { xs: 3, md: 4 } }}>
          {tab === 0 && (
            <Box component="form" onSubmit={handleSaveProfile} maxWidth={460}>
              <Stack spacing={2.5}>
                <TextField label="Nome completo" required fullWidth value={name} onChange={(e) => setName(e.target.value)} />
                <TextField label="CPF" fullWidth value={formatCPF(user?.cpf || '')} disabled helperText="O CPF não pode ser alterado" />
                <TextField label="E-mail" type="email" required fullWidth value={email} onChange={(e) => setEmail(e.target.value)} />
                <TextField
                  label="WhatsApp"
                  required
                  fullWidth
                  value={whatsapp}
                  onChange={(e) => setWhatsapp(formatWhatsApp(e.target.value))}
                  inputProps={{ maxLength: 15, inputMode: 'numeric' }}
                />
                <Button type="submit" variant="contained" color="primary" disabled={savingProfile} sx={{ borderRadius: 9999, alignSelf: 'flex-start', px: 4 }}>
                  {savingProfile ? <CircularProgress size={20} color="inherit" /> : 'Salvar Alterações'}
                </Button>
              </Stack>
            </Box>
          )}

          {tab === 1 && (
            <Box component="form" onSubmit={handleSavePassword} maxWidth={460}>
              <Stack spacing={2.5}>
                <PasswordField label="Senha atual" required fullWidth value={currentPassword} onChange={(e) => setCurrentPassword(e.target.value)} />
                <PasswordField label="Nova senha" required fullWidth value={newPassword} onChange={(e) => setNewPassword(e.target.value)} helperText="Mínimo de 6 caracteres" />
                <PasswordField label="Confirmar nova senha" required fullWidth value={confirmPassword} onChange={(e) => setConfirmPassword(e.target.value)} />
                <Button type="submit" variant="contained" color="primary" disabled={savingPass} sx={{ borderRadius: 9999, alignSelf: 'flex-start', px: 4 }}>
                  {savingPass ? <CircularProgress size={20} color="inherit" /> : 'Alterar Senha'}
                </Button>
              </Stack>
            </Box>
          )}

          {tab === 2 && (
            <Box>
              {loading ? (
                <Box display="flex" justifyContent="center" py={4}>
                  <CircularProgress color="primary" />
                </Box>
              ) : receipts.length === 0 && tickets.length === 0 ? (
                <Alert severity="info">
                  Você ainda não possui rifas reservadas ou pagas. Participe em /sorteios!
                </Alert>
              ) : (
                <Stack spacing={1.5}>
                  {receipts.map((rc) => (
                    <Paper
                      key={rc.id}
                      variant="outlined"
                      sx={{
                        p: 2,
                        borderRadius: 2.5,
                        display: 'flex',
                        justifyContent: 'space-between',
                        alignItems: 'center',
                        flexWrap: 'wrap',
                        gap: 1.5,
                      }}
                    >
                      <Box>
                        <Typography variant="subtitle1" fontWeight={700}>
                          Bilhete #{rc.number}
                          {rc.raffle_title ? ` · ${rc.raffle_title}` : ''}
                        </Typography>
                        <Typography variant="caption" color="text.secondary" sx={{ fontFamily: 'monospace' }}>
                          SHA: {rc.auth_hash?.slice(0, 16)}...
                        </Typography>
                      </Box>
                      <Stack direction="row" spacing={1} alignItems="center">
                        <StatusBadge status="paid" />
                        <Button
                          size="small"
                          variant="outlined"
                          startIcon={<QrCode2Icon fontSize="small" />}
                          onClick={() => setSelectedReceipt(rc)}
                          sx={{ borderRadius: 9999 }}
                        >
                          Ver Comprovante
                        </Button>
                      </Stack>
                    </Paper>
                  ))}

                  {tickets.map((tk) => (
                    <Paper
                      key={tk.id}
                      variant="outlined"
                      sx={{ p: 2, borderRadius: 2.5, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}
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
                </Stack>
              )}
            </Box>
          )}
        </Box>
      </Paper>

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
          <Button onClick={() => setSelectedReceipt(null)} variant="contained" sx={{ borderRadius: 9999 }}>
            Fechar
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  );
}
