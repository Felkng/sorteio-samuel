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
  MenuItem,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import EditOutlinedIcon from '@mui/icons-material/EditOutlined';
import SettingsOutlinedIcon from '@mui/icons-material/SettingsOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import { Link as RouterLink } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import StatusBadge from '../../components/common/StatusBadge';
import MediaUploadField from '../../components/common/MediaUploadField';
import DeleteRaffleDialog from '../../components/admin/DeleteRaffleDialog';
import { createAdminRaffle, deleteAdminRaffle, getAdminRaffles, updateAdminRaffle } from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';

const INITIAL_FORM = {
  title: '',
  description: '',
  cover_image_url: '',
  ticket_price: '1.00',
  range_mode: 'fixed',
  range_start: '1',
  range_end: '100',
  status: 'active',
  media: [],
};

function parseRaffleMedia(rf) {
  try {
    const meta = JSON.parse(rf.metadata_json || '{}');
    if (Array.isArray(meta.media) && meta.media.length > 0) {
      return meta.media;
    }
  } catch {
    // ignore invalid json
  }
  if (rf.cover_image_url) {
    return [{ url: rf.cover_image_url, type: 'image' }];
  }
  return [];
}

export default function AdminRafflesPage() {
  const { notifySuccess, notifyError } = useNotification();
  const [raffles, setRaffles] = useState([]);
  const [loading, setLoading] = useState(true);
  const [openModal, setOpenModal] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [form, setForm] = useState(INITIAL_FORM);
  const [saving, setSaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [deleting, setDeleting] = useState(false);

  const handleConfirmDelete = async (rf) => {
    setDeleting(true);
    try {
      await deleteAdminRaffle(rf.id);
      notifySuccess(`Sorteio "${rf.title}" apagado com sucesso.`);
      setDeleteTarget(null);
      await loadRaffles();
    } catch (err) {
      notifyError(err.message || 'Erro ao apagar sorteio.');
    } finally {
      setDeleting(false);
    }
  };

  const loadRaffles = useCallback(async () => {
    try {
      const data = await getAdminRaffles();
      setRaffles(data.raffles || []);
    } catch (err) {
      notifyError(err.message || 'Erro ao carregar sorteios.');
    } finally {
      setLoading(false);
    }
  }, [notifyError]);

  useEffect(() => {
    loadRaffles();
  }, [loadRaffles]);

  const handleOpenCreate = () => {
    setEditingId(null);
    setForm(INITIAL_FORM);
    setOpenModal(true);
  };

  const handleOpenEdit = (rf) => {
    setEditingId(rf.id);
    setForm({
      title: rf.title || '',
      description: rf.description || '',
      cover_image_url: rf.cover_image_url || '',
      ticket_price: String(rf.ticket_price ?? 1),
      range_mode: rf.range_mode || 'fixed',
      range_start: String(rf.range_start ?? 1),
      range_end: rf.range_end != null ? String(rf.range_end) : '100',
      status: rf.status || 'active',
      media: parseRaffleMedia(rf),
    });
    setOpenModal(true);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    const price = parseFloat(String(form.ticket_price).replace(',', '.'));
    if (!form.title.trim()) {
      notifyError('Informe o título do sorteio.');
      return;
    }
    if (Number.isNaN(price) || price <= 0) {
      notifyError('Informe um preço de cota maior que zero.');
      return;
    }

    const firstImage = (form.media || []).find((m) => m.type === 'image')?.url || '';
    const coverUrl = form.cover_image_url.trim() || firstImage;

    const payload = {
      title: form.title.trim(),
      description: form.description.trim(),
      cover_image_url: coverUrl,
      ticket_price: price,
      range_mode: form.range_mode,
      range_start: parseInt(form.range_start || '1', 10),
      range_end: form.range_mode === 'fixed' ? parseInt(form.range_end || '100', 10) : null,
      status: form.status,
      metadata_json: JSON.stringify({ media: form.media || [] }),
    };

    setSaving(true);
    try {
      if (editingId) {
        await updateAdminRaffle(editingId, payload);
        notifySuccess('Sorteio atualizado com sucesso!');
      } else {
        await createAdminRaffle(payload);
        notifySuccess('Novo sorteio criado com sucesso!');
      }
      setOpenModal(false);
      await loadRaffles();
    } catch (err) {
      notifyError(err.message || 'Erro ao salvar sorteio.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <AdminLayout
      title="Gestão de Sorteios"
      subtitle="Crie novos sorteios (faixa fixa ou ilimitada), anexe imagens/vídeos do prêmio e acesse a operação de vendas físicas e apuração."
      action={
        <Button
          variant="contained"
          startIcon={<AddIcon />}
          onClick={handleOpenCreate}
          sx={{ borderRadius: 2, px: 3 }}
        >
          Novo Sorteio
        </Button>
      }
    >
      {loading ? (
        <Box display="flex" justifyContent="center" py={8}>
          <CircularProgress />
        </Box>
      ) : (
        <Box
          sx={{
            display: 'grid',
            gridTemplateColumns: { xs: '1fr', md: 'repeat(2, 1fr)' },
            gap: 2.5,
            width: '100%',
          }}
        >
          {raffles.map((rf) => (
            <Paper
              key={rf.id}
              variant="outlined"
              sx={{
                p: 3,
                borderRadius: 2,
                height: '100%',
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'space-between',
                gap: 2,
                minWidth: 0,
              }}
            >
              <Box>
                <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap mb={1.5}>
                  <StatusBadge status={rf.status} />
                  <Chip
                    size="small"
                    variant="outlined"
                    label={rf.range_mode === 'unlimited' ? 'Faixa Ilimitada' : `Faixa ${rf.range_start}–${rf.range_end}`}
                  />
                  <Chip
                    size="small"
                    color="secondary"
                    label={`R$ ${Number(rf.ticket_price || 1).toFixed(2).replace('.', ',')}`}
                    sx={{ fontWeight: 700 }}
                  />
                </Stack>

                <Typography variant="h6" fontWeight={700} gutterBottom>
                  {rf.title}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  {rf.description || 'Sem descrição.'}
                </Typography>
                {rf.winner_number != null && (
                  <Typography variant="body2" color="primary.main" fontWeight={700} sx={{ mt: 1.5 }}>
                    Vencedor apurado: Número #{rf.winner_number}
                  </Typography>
                )}
              </Box>

              <Stack direction="row" spacing={1} justifyContent="flex-end" flexWrap="wrap" useFlexGap>
                <Button
                  size="small"
                  variant="outlined"
                  color="error"
                  startIcon={<DeleteOutlineIcon fontSize="small" />}
                  onClick={() => setDeleteTarget(rf)}
                  sx={{ borderRadius: 2 }}
                >
                  Apagar
                </Button>
                <Button
                  size="small"
                  variant="outlined"
                  startIcon={<EditOutlinedIcon fontSize="small" />}
                  onClick={() => handleOpenEdit(rf)}
                  sx={{ borderRadius: 2 }}
                >
                  Editar
                </Button>
                <Button
                  size="small"
                  variant="contained"
                  component={RouterLink}
                  to={`/admin/sorteios/${rf.id}`}
                  startIcon={<SettingsOutlinedIcon fontSize="small" />}
                  sx={{ borderRadius: 2 }}
                >
                  Gerenciar / Venda Física
                </Button>
              </Stack>
            </Paper>
          ))}
        </Box>
      )}

      <Dialog open={openModal} onClose={() => !saving && setOpenModal(false)} maxWidth="sm" fullWidth>
        <Box component="form" onSubmit={handleSubmit}>
          <DialogTitle sx={{ fontWeight: 700 }}>
            {editingId ? 'Editar Sorteio' : 'Novo Sorteio'}
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2.25} sx={{ mt: 1, width: '100%' }}>
              <TextField
                label="Título do sorteio"
                required
                fullWidth
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
              />
              <TextField
                label="Descrição"
                multiline
                minRows={2}
                fullWidth
                value={form.description}
                onChange={(e) => setForm({ ...form, description: e.target.value })}
              />

              <MediaUploadField
                label="Imagens e Vídeos do Prêmio (arquivo ou Ctrl+V)"
                value={form.media}
                onChange={(nextMedia) => setForm({ ...form, media: nextMedia })}
              />

              <TextField
                label="URL da imagem de capa externa (opcional)"
                fullWidth
                value={form.cover_image_url}
                onChange={(e) => setForm({ ...form, cover_image_url: e.target.value })}
              />

              <Box
                sx={{
                  display: 'grid',
                  gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr' },
                  gap: 2,
                  width: '100%',
                }}
              >
                <TextField
                  label="Preço da cota (R$)"
                  required
                  fullWidth
                  value={form.ticket_price}
                  onChange={(e) => setForm({ ...form, ticket_price: e.target.value })}
                />
                <TextField
                  select
                  label="Status"
                  fullWidth
                  value={form.status}
                  onChange={(e) => setForm({ ...form, status: e.target.value })}
                >
                  <MenuItem value="draft">Rascunho (oculto)</MenuItem>
                  <MenuItem value="active">Ativo</MenuItem>
                  <MenuItem value="closed">Encerrado</MenuItem>
                </TextField>
              </Box>

              <TextField
                select
                label="Modalidade de numeração"
                fullWidth
                disabled={Boolean(editingId)}
                value={form.range_mode}
                onChange={(e) => setForm({ ...form, range_mode: e.target.value })}
              >
                <MenuItem value="fixed">Faixa Fixa (escolha manual na grade)</MenuItem>
                <MenuItem value="unlimited">Faixa Ilimitada (alocação automática por quantidade)</MenuItem>
              </TextField>

              {form.range_mode === 'fixed' && (
                <Box
                  sx={{
                    display: 'grid',
                    gridTemplateColumns: '1fr 1fr',
                    gap: 2,
                    width: '100%',
                  }}
                >
                  <TextField
                    label="Número inicial"
                    type="number"
                    fullWidth
                    value={form.range_start}
                    onChange={(e) => setForm({ ...form, range_start: e.target.value })}
                  />
                  <TextField
                    label="Número final"
                    type="number"
                    fullWidth
                    value={form.range_end}
                    onChange={(e) => setForm({ ...form, range_end: e.target.value })}
                  />
                </Box>
              )}
            </Stack>
          </DialogContent>
          <DialogActions sx={{ p: 2.5 }}>
            <Button onClick={() => setOpenModal(false)} disabled={saving}>
              Cancelar
            </Button>
            <Button type="submit" variant="contained" disabled={saving} sx={{ borderRadius: 2, px: 3 }}>
              {saving ? 'Salvando...' : editingId ? 'Salvar Alterações' : 'Criar Sorteio'}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      <DeleteRaffleDialog
        open={Boolean(deleteTarget)}
        raffle={deleteTarget}
        deleting={deleting}
        onClose={() => setDeleteTarget(null)}
        onConfirm={handleConfirmDelete}
      />
    </AdminLayout>
  );
}
