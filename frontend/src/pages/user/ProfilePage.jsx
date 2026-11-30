import React, { useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Paper,
  Stack,
  Tab,
  Tabs,
  TextField,
  Typography,
} from '@mui/material';
import { Navigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import { getMe, updatePassword, updateProfile } from '../../services/api';
import StatusBadge from '../../components/common/StatusBadge';
import PasswordField from '../../components/common/PasswordField';
import { formatCPF, formatWhatsApp, isValidEmail, isValidWhatsApp } from '../../utils/masks';

export default function ProfilePage() {
  const { user, isAuthenticated, setUser, logout } = useAuth();
  const [tab, setTab] = useState(0);
  const [tickets, setTickets] = useState([]);
  const [loading, setLoading] = useState(true);

  // Form Meus Dados
  const [name, setName] = useState(user?.name || '');
  const [email, setEmail] = useState(user?.email || '');
  const [whatsapp, setWhatsapp] = useState(formatWhatsApp(user?.whatsapp || ''));
  const [profileMsg, setProfileMsg] = useState('');
  const [profileErr, setProfileErr] = useState('');
  const [savingProfile, setSavingProfile] = useState(false);

  // Form Senha
  const [currentPassword, setCurrentPassword] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [passMsg, setPassMsg] = useState('');
  const [passErr, setPassErr] = useState('');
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
    setProfileMsg('');
    setProfileErr('');
    if (!email.includes('@') || !isValidEmail(email)) {
      setProfileErr('Informe um e-mail válido contendo @.');
      return;
    }
    if (!isValidWhatsApp(whatsapp)) {
      setProfileErr('Informe um WhatsApp válido com DDD e 8 ou 9 dígitos.');
      return;
    }
    setSavingProfile(true);
    try {
      const data = await updateProfile({ name, email, whatsapp });
      setUser(data.user);
      setProfileMsg('Dados atualizados com sucesso!');
    } catch (err) {
      setProfileErr(err.message || 'Erro ao atualizar dados.');
    } finally {
      setSavingProfile(false);
    }
  };

  const handleSavePassword = async (e) => {
    e.preventDefault();
    setPassMsg('');
    setPassErr('');
    if (newPassword !== confirmPassword) {
      setPassErr('A nova senha e a confirmação não conferem.');
      return;
    }
    setSavingPass(true);
    try {
      await updatePassword({ current_password: currentPassword, new_password: newPassword });
      setPassMsg('Senha alterada com sucesso!');
      setCurrentPassword('');
      setNewPassword('');
      setConfirmPassword('');
    } catch (err) {
      setPassErr(err.message || 'Erro ao alterar senha.');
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
          <Tab label={`Minhas Participações (${tickets.length})`} />
        </Tabs>

        <Box sx={{ p: { xs: 3, md: 4 } }}>
          {tab === 0 && (
            <Box component="form" onSubmit={handleSaveProfile} maxWidth={460}>
              {profileMsg && <Alert severity="success" sx={{ mb: 2 }}>{profileMsg}</Alert>}
              {profileErr && <Alert severity="error" sx={{ mb: 2 }}>{profileErr}</Alert>}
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
              {passMsg && <Alert severity="success" sx={{ mb: 2 }}>{passMsg}</Alert>}
              {passErr && <Alert severity="error" sx={{ mb: 2 }}>{passErr}</Alert>}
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
              ) : tickets.length === 0 ? (
                <Alert severity="info">
                  Você ainda não possui rifas reservadas ou pagas. Participe em /sorteios!
                </Alert>
              ) : (
                <Stack spacing={1.5}>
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
    </Container>
  );
}
