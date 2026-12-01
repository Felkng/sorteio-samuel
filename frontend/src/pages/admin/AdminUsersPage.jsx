import React, { useCallback, useEffect, useState } from 'react';
import {
  Box,
  Button,
  Chip,
  CircularProgress,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  MenuItem,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material';
import EditOutlinedIcon from '@mui/icons-material/EditOutlined';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import SearchIcon from '@mui/icons-material/Search';
import AdminLayout from '../../components/layout/AdminLayout';
import PasswordField from '../../components/common/PasswordField';
import { getAdminUsers, updateAdminUser } from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';
import { formatCPF, formatWhatsApp, isValidEmail, isValidWhatsApp, onlyDigits } from '../../utils/masks';

function buildWhatsAppLink(phone) {
  const digits = onlyDigits(phone || '');
  if (!digits) return '';
  const withCountry = digits.startsWith('55') && digits.length >= 12 ? digits : `55${digits}`;
  return `https://wa.me/${withCountry}`;
}

export default function AdminUsersPage() {
  const { notifySuccess, notifyError } = useNotification();
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState('');

  // Modal de edição
  const [editingUser, setEditingUser] = useState(null);
  const [name, setName] = useState('');
  const [cpf, setCpf] = useState('');
  const [whatsapp, setWhatsapp] = useState('');
  const [email, setEmail] = useState('');
  const [role, setRole] = useState('user');
  const [newPassword, setNewPassword] = useState('');
  const [saving, setSaving] = useState(false);

  const loadUsers = useCallback(
    async (query = '') => {
      try {
        const data = await getAdminUsers(query);
        setUsers(data.users || []);
      } catch (err) {
        notifyError(err.message || 'Erro ao carregar usuários.');
      } finally {
        setLoading(false);
      }
    },
    [notifyError]
  );

  useEffect(() => {
    loadUsers('');
  }, [loadUsers]);

  const handleSearchSubmit = (e) => {
    e.preventDefault();
    setLoading(true);
    loadUsers(search);
  };

  const handleOpenEdit = (u) => {
    setEditingUser(u);
    setName(u.name || '');
    setCpf(formatCPF(u.cpf || ''));
    setWhatsapp(formatWhatsApp(u.whatsapp || ''));
    setEmail(u.email || '');
    setRole(u.role || 'user');
    setNewPassword('');
  };

  const handleCloseEdit = () => {
    if (saving) return;
    setEditingUser(null);
  };

  const handleSave = async (e) => {
    e.preventDefault();
    if (name.trim().length < 2) {
      notifyError('Informe o nome completo do usuário.');
      return;
    }
    if (onlyDigits(cpf).length !== 11) {
      notifyError('Informe um CPF com 11 dígitos.');
      return;
    }
    if (!email.includes('@') || !isValidEmail(email)) {
      notifyError('Informe um e-mail válido contendo @.');
      return;
    }
    if (!isValidWhatsApp(whatsapp)) {
      notifyError('Informe um WhatsApp válido com DDD e 8 ou 9 dígitos.');
      return;
    }
    if (newPassword && newPassword.length < 6) {
      notifyError('A nova senha deve ter no mínimo 6 caracteres.');
      return;
    }

    setSaving(true);
    try {
      const payload = {
        name: name.trim(),
        cpf,
        email: email.trim(),
        whatsapp,
        role,
      };
      if (newPassword.trim()) {
        payload.new_password = newPassword;
      }
      await updateAdminUser(editingUser.id, payload);
      notifySuccess('Dados do usuário atualizados com sucesso!');
      setEditingUser(null);
      await loadUsers(search);
    } catch (err) {
      notifyError(err.message || 'Erro ao atualizar usuário.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <AdminLayout
      title="Gestão de Usuários"
      subtitle="Consulte participantes, inicie contato pelo WhatsApp e edite qualquer dado cadastral (incluindo CPF, perfil e senha)."
    >
      <Stack spacing={3}>
        <Box component="form" onSubmit={handleSearchSubmit}>
          <Stack direction={{ xs: 'column', sm: 'row' }} spacing={1.5} maxWidth={560}>
            <TextField
              size="small"
              fullWidth
              placeholder="Buscar por nome, CPF, e-mail ou WhatsApp..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            <Button
              type="submit"
              variant="contained"
              startIcon={<SearchIcon />}
              sx={{ borderRadius: 9999, px: 3 }}
            >
              Buscar
            </Button>
          </Stack>
        </Box>

        <Paper variant="outlined" sx={{ borderRadius: 3.5, overflow: 'hidden' }}>
          {loading ? (
            <Box display="flex" justifyContent="center" py={6}>
              <CircularProgress />
            </Box>
          ) : (
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Nome</TableCell>
                    <TableCell>CPF</TableCell>
                    <TableCell>Contato</TableCell>
                    <TableCell>Perfil</TableCell>
                    <TableCell align="right">Ações</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {users.map((u) => {
                    const waLink = buildWhatsAppLink(u.whatsapp);
                    return (
                      <TableRow key={u.id} hover>
                        <TableCell>
                          <Typography variant="body2" fontWeight={600}>
                            {u.name}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Typography variant="body2" sx={{ fontFamily: 'monospace' }}>
                            {formatCPF(u.cpf || '')}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Typography variant="caption" display="block">
                            {formatWhatsApp(u.whatsapp || '')}
                          </Typography>
                          <Typography variant="caption" color="text.secondary">
                            {u.email}
                          </Typography>
                        </TableCell>
                        <TableCell>
                          <Chip
                            size="small"
                            color={u.role === 'admin' ? 'primary' : 'default'}
                            variant={u.role === 'admin' ? 'filled' : 'outlined'}
                            label={u.role === 'admin' ? 'Admin' : 'Participante'}
                            sx={{ fontWeight: 600 }}
                          />
                        </TableCell>
                        <TableCell align="right">
                          <Stack direction="row" spacing={0.5} justifyContent="flex-end">
                            {waLink && (
                              <Tooltip title="Contatar no WhatsApp">
                                <IconButton
                                  size="small"
                                  color="primary"
                                  component="a"
                                  href={waLink}
                                  target="_blank"
                                  rel="noopener noreferrer"
                                  aria-label={`Contatar ${u.name} no WhatsApp`}
                                >
                                  <WhatsAppIcon fontSize="small" />
                                </IconButton>
                              </Tooltip>
                            )}
                            <Button
                              size="small"
                              variant="outlined"
                              startIcon={<EditOutlinedIcon fontSize="small" />}
                              onClick={() => handleOpenEdit(u)}
                              sx={{ borderRadius: 9999 }}
                            >
                              Editar
                            </Button>
                          </Stack>
                        </TableCell>
                      </TableRow>
                    );
                  })}
                  {users.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={5} align="center" sx={{ py: 4 }}>
                        <Typography variant="body2" color="text.secondary">
                          Nenhum usuário encontrado.
                        </Typography>
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </TableContainer>
          )}
        </Paper>
      </Stack>

      <Dialog open={Boolean(editingUser)} onClose={handleCloseEdit} maxWidth="sm" fullWidth>
        <Box component="form" onSubmit={handleSave}>
          <DialogTitle sx={{ fontWeight: 700 }}>
            Editar Usuário
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2.25} sx={{ mt: 1 }}>
              <TextField
                label="Nome completo"
                required
                fullWidth
                value={name}
                onChange={(e) => setName(e.target.value)}
              />
              <TextField
                label="CPF"
                required
                fullWidth
                value={cpf}
                onChange={(e) => setCpf(formatCPF(e.target.value))}
                inputProps={{ maxLength: 14, inputMode: 'numeric' }}
                helperText="Editável pelo administrador (validado matematicamente)"
              />
              <TextField
                label="WhatsApp com DDD"
                required
                fullWidth
                value={whatsapp}
                onChange={(e) => setWhatsapp(formatWhatsApp(e.target.value))}
                inputProps={{ maxLength: 15, inputMode: 'numeric' }}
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
                select
                label="Perfil de acesso"
                fullWidth
                value={role}
                onChange={(e) => setRole(e.target.value)}
              >
                <MenuItem value="user">Participante</MenuItem>
                <MenuItem value="admin">Administrador</MenuItem>
              </TextField>
              <PasswordField
                label="Nova senha (opcional)"
                fullWidth
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                helperText="Deixe em branco para manter a senha atual do usuário"
              />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ p: 2.5 }}>
            <Button onClick={handleCloseEdit} disabled={saving}>
              Cancelar
            </Button>
            <Button type="submit" variant="contained" disabled={saving} sx={{ borderRadius: 9999, px: 3 }}>
              {saving ? 'Salvando...' : 'Salvar Alterações'}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>
    </AdminLayout>
  );
}
