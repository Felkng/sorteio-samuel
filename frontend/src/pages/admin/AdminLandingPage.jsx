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
  FormControlLabel,
  IconButton,
  MenuItem,
  Paper,
  Stack,
  Switch,
  TextField,
  Tooltip,
  Typography,
} from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import EditOutlinedIcon from '@mui/icons-material/EditOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward';
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward';
import OpenInNewIcon from '@mui/icons-material/OpenInNew';
import ArticleOutlinedIcon from '@mui/icons-material/ArticleOutlined';
import ImageOutlinedIcon from '@mui/icons-material/ImageOutlined';
import OndemandVideoOutlinedIcon from '@mui/icons-material/OndemandVideoOutlined';
import { Link as RouterLink } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import MediaUploadField from '../../components/common/MediaUploadField';
import {
  createAdminLandingBlock,
  deleteAdminLandingBlock,
  getAdminLandingBlocks,
  reorderAdminLandingBlocks,
  updateAdminLandingBlock,
} from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';

const INITIAL_FORM = {
  type: 'text',
  title: '',
  content: '',
  active: true,
};

const TYPE_META = {
  text: { label: 'Texto', icon: <ArticleOutlinedIcon fontSize="small" /> },
  image: { label: 'Imagem', icon: <ImageOutlinedIcon fontSize="small" /> },
  video: { label: 'Vídeo', icon: <OndemandVideoOutlinedIcon fontSize="small" /> },
};

export default function AdminLandingPage() {
  const { notifySuccess, notifyError } = useNotification();
  const [blocks, setBlocks] = useState([]);
  const [loading, setLoading] = useState(true);

  // Modal de criar/editar bloco
  const [openModal, setOpenModal] = useState(false);
  const [editingBlock, setEditingBlock] = useState(null);
  const [form, setForm] = useState(INITIAL_FORM);
  const [saving, setSaving] = useState(false);

  // Modal de confirmação de exclusão
  const [deletingBlock, setDeletingBlock] = useState(null);
  const [deleting, setDeleting] = useState(false);

  const loadBlocks = useCallback(async () => {
    try {
      const data = await getAdminLandingBlocks();
      setBlocks(data.blocks || []);
    } catch (err) {
      notifyError(err.message || 'Erro ao carregar blocos da história.');
    } finally {
      setLoading(false);
    }
  }, [notifyError]);

  useEffect(() => {
    loadBlocks();
  }, [loadBlocks]);

  const handleOpenCreate = () => {
    setEditingBlock(null);
    setForm(INITIAL_FORM);
    setOpenModal(true);
  };

  const handleOpenEdit = (block) => {
    setEditingBlock(block);
    setForm({
      type: block.type || 'text',
      title: block.title || '',
      content: block.content || '',
      active: Boolean(block.active),
    });
    setOpenModal(true);
  };

  const handleSave = async (e) => {
    e.preventDefault();
    if (!form.content.trim()) {
      notifyError('Informe o conteúdo ou envie um arquivo para o bloco.');
      return;
    }

    setSaving(true);
    try {
      const payload = {
        type: form.type,
        title: form.title.trim(),
        content: form.content.trim(),
        active: form.active,
        display_order: editingBlock ? editingBlock.display_order : 0,
      };
      if (editingBlock) {
        await updateAdminLandingBlock(editingBlock.id, payload);
        notifySuccess('Bloco atualizado com sucesso!');
      } else {
        await createAdminLandingBlock(payload);
        notifySuccess('Novo bloco adicionado à página inicial!');
      }
      setOpenModal(false);
      await loadBlocks();
    } catch (err) {
      notifyError(err.message || 'Erro ao salvar bloco.');
    } finally {
      setSaving(false);
    }
  };

  const handleToggleActive = async (block) => {
    try {
      await updateAdminLandingBlock(block.id, {
        type: block.type,
        title: block.title,
        content: block.content,
        display_order: block.display_order,
        active: !block.active,
      });
      notifySuccess(!block.active ? 'Bloco publicado na página inicial.' : 'Bloco ocultado da página inicial.');
      await loadBlocks();
    } catch (err) {
      notifyError(err.message || 'Erro ao alterar visibilidade.');
    }
  };

  const handleMove = async (index, delta) => {
    const target = index + delta;
    if (target < 0 || target >= blocks.length) return;
    const next = [...blocks];
    const [moved] = next.splice(index, 1);
    next.splice(target, 0, moved);
    setBlocks(next);
    try {
      await reorderAdminLandingBlocks(next.map((b) => b.id));
      notifySuccess('Ordem da história atualizada!');
    } catch (err) {
      notifyError(err.message || 'Erro ao reordenar blocos.');
      await loadBlocks();
    }
  };

  const handleConfirmDelete = async () => {
    if (!deletingBlock) return;
    setDeleting(true);
    try {
      await deleteAdminLandingBlock(deletingBlock.id);
      notifySuccess('Bloco removido com sucesso.');
      setDeletingBlock(null);
      await loadBlocks();
    } catch (err) {
      notifyError(err.message || 'Erro ao remover bloco.');
    } finally {
      setDeleting(false);
    }
  };

  const uploadedMediaValue =
    (form.type === 'image' || form.type === 'video') && form.content.trim()
      ? [{ url: form.content.trim(), type: form.type }]
      : [];

  return (
    <AdminLayout
      title="História do Samuel (Página Inicial)"
      subtitle="Adicione, edite, reordene ou oculte blocos de texto, imagens e vídeos exibidos na página inicial."
      action={
        <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
          <Button
            component={RouterLink}
            to="/"
            variant="outlined"
            endIcon={<OpenInNewIcon fontSize="small" />}
            sx={{ borderRadius: 2 }}
          >
            Ver Página Inicial
          </Button>
          <Button
            variant="contained"
            startIcon={<AddIcon />}
            onClick={handleOpenCreate}
            sx={{ borderRadius: 2, px: 2.5 }}
          >
            Novo Bloco
          </Button>
        </Stack>
      }
    >
      {loading ? (
        <Box display="flex" justifyContent="center" py={8}>
          <CircularProgress />
        </Box>
      ) : blocks.length === 0 ? (
        <Paper variant="outlined" sx={{ p: 5, borderRadius: 2, textAlign: 'center' }}>
          <Typography variant="h6" fontWeight={700} gutterBottom>
            Nenhum bloco cadastrado
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
            Crie o primeiro bloco de texto, imagem ou vídeo para montar a página inicial.
          </Typography>
          <Button variant="contained" startIcon={<AddIcon />} onClick={handleOpenCreate}>
            Criar Primeiro Bloco
          </Button>
        </Paper>
      ) : (
        <Stack spacing={2}>
          {blocks.map((block, index) => {
            const meta = TYPE_META[block.type] || TYPE_META.text;
            return (
              <Paper
                key={block.id}
                variant="outlined"
                sx={{
                  p: 2.5,
                  borderRadius: 2,
                  opacity: block.active ? 1 : 0.65,
                }}
              >
                <Stack
                  direction={{ xs: 'column', sm: 'row' }}
                  spacing={2}
                  alignItems={{ xs: 'flex-start', sm: 'center' }}
                  justifyContent="space-between"
                >
                  <Stack direction="row" spacing={2} alignItems="center" sx={{ minWidth: 0, flexGrow: 1 }}>
                    {block.type === 'image' && (
                      <Box
                        component="img"
                        src={block.content}
                        alt={block.title || 'Prévia'}
                        sx={{
                          width: 72,
                          height: 54,
                          objectFit: 'cover',
                          borderRadius: 1.5,
                          border: '1px solid',
                          borderColor: 'divider',
                          flexShrink: 0,
                        }}
                      />
                    )}
                    <Box sx={{ minWidth: 0, flexGrow: 1 }}>
                      <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap" useFlexGap mb={0.5}>
                        <Chip size="small" variant="outlined" icon={meta.icon} label={meta.label} />
                        <Chip
                          size="small"
                          color={block.active ? 'primary' : 'default'}
                          label={block.active ? 'Visível' : 'Oculto'}
                        />
                        <Typography variant="caption" color="text.secondary">
                          Posição #{index + 1}
                        </Typography>
                      </Stack>
                      <Typography variant="subtitle1" fontWeight={700} noWrap>
                        {block.title || '(Sem título)'}
                      </Typography>
                      <Typography
                        variant="body2"
                        color="text.secondary"
                        sx={{
                          display: '-webkit-box',
                          WebkitLineClamp: 2,
                          WebkitBoxOrient: 'vertical',
                          overflow: 'hidden',
                        }}
                      >
                        {block.content}
                      </Typography>
                    </Box>
                  </Stack>

                  <Stack direction="row" spacing={0.5} alignItems="center" flexShrink={0}>
                    <Tooltip title="Mover para cima">
                      <span>
                        <IconButton
                          size="small"
                          disabled={index === 0}
                          onClick={() => handleMove(index, -1)}
                          aria-label={`Mover ${block.title || 'bloco'} para cima`}
                        >
                          <ArrowUpwardIcon fontSize="small" />
                        </IconButton>
                      </span>
                    </Tooltip>
                    <Tooltip title="Mover para baixo">
                      <span>
                        <IconButton
                          size="small"
                          disabled={index === blocks.length - 1}
                          onClick={() => handleMove(index, 1)}
                          aria-label={`Mover ${block.title || 'bloco'} para baixo`}
                        >
                          <ArrowDownwardIcon fontSize="small" />
                        </IconButton>
                      </span>
                    </Tooltip>
                    <Tooltip title={block.active ? 'Ocultar da página inicial' : 'Exibir na página inicial'}>
                      <Switch
                        size="small"
                        checked={Boolean(block.active)}
                        onChange={() => handleToggleActive(block)}
                        inputProps={{ 'aria-label': `Alternar visibilidade de ${block.title || 'bloco'}` }}
                      />
                    </Tooltip>
                    <Button
                      size="small"
                      variant="outlined"
                      startIcon={<EditOutlinedIcon fontSize="small" />}
                      onClick={() => handleOpenEdit(block)}
                    >
                      Editar
                    </Button>
                    <Tooltip title="Excluir bloco">
                      <IconButton
                        size="small"
                        color="error"
                        onClick={() => setDeletingBlock(block)}
                        aria-label={`Excluir ${block.title || 'bloco'}`}
                      >
                        <DeleteOutlineIcon fontSize="small" />
                      </IconButton>
                    </Tooltip>
                  </Stack>
                </Stack>
              </Paper>
            );
          })}
        </Stack>
      )}

      {/* Modal Criar / Editar Bloco */}
      <Dialog open={openModal} onClose={() => !saving && setOpenModal(false)} maxWidth="sm" fullWidth>
        <Box component="form" onSubmit={handleSave}>
          <DialogTitle sx={{ fontWeight: 700 }}>
            {editingBlock ? 'Editar Bloco' : 'Novo Bloco da História'}
          </DialogTitle>
          <DialogContent>
            <Stack spacing={2.25} sx={{ mt: 1, width: '100%' }}>
              <TextField
                select
                label="Tipo de bloco"
                fullWidth
                value={form.type}
                onChange={(e) => setForm({ ...form, type: e.target.value, content: '' })}
              >
                <MenuItem value="text">Texto (Parágrafo / Capítulo)</MenuItem>
                <MenuItem value="image">Imagem (Foto / Galeria)</MenuItem>
                <MenuItem value="video">Vídeo (Upload ou YouTube / Vimeo)</MenuItem>
              </TextField>

              <TextField
                label={form.type === 'text' ? 'Título da seção (opcional)' : 'Legenda / Título (opcional)'}
                fullWidth
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
              />

              {form.type === 'text' ? (
                <TextField
                  label="Texto"
                  required
                  multiline
                  minRows={4}
                  fullWidth
                  value={form.content}
                  onChange={(e) => setForm({ ...form, content: e.target.value })}
                />
              ) : (
                <>
                  <MediaUploadField
                    label={
                      form.type === 'image'
                        ? 'Enviar imagem do computador ou colar com Ctrl+V'
                        : 'Enviar vídeo do computador (máx. 15 MB)'
                    }
                    value={uploadedMediaValue}
                    onChange={(items) => {
                      const latest = items[items.length - 1];
                      setForm({ ...form, content: latest ? latest.url : '' });
                    }}
                  />
                  <TextField
                    label={form.type === 'image' ? 'Ou cole a URL da imagem' : 'Ou cole o link do vídeo (YouTube / Vimeo)'}
                    required
                    fullWidth
                    value={form.content}
                    onChange={(e) => setForm({ ...form, content: e.target.value })}
                  />
                </>
              )}

              <FormControlLabel
                control={
                  <Switch
                    checked={form.active}
                    onChange={(e) => setForm({ ...form, active: e.target.checked })}
                  />
                }
                label="Visível na página inicial"
              />
            </Stack>
          </DialogContent>
          <DialogActions sx={{ p: 2.5 }}>
            <Button onClick={() => setOpenModal(false)} disabled={saving}>
              Cancelar
            </Button>
            <Button type="submit" variant="contained" disabled={saving} sx={{ px: 3 }}>
              {saving ? 'Salvando...' : editingBlock ? 'Salvar Alterações' : 'Adicionar Bloco'}
            </Button>
          </DialogActions>
        </Box>
      </Dialog>

      {/* Modal Confirmar Exclusão */}
      <Dialog open={Boolean(deletingBlock)} onClose={() => !deleting && setDeletingBlock(null)} maxWidth="xs" fullWidth>
        <DialogTitle sx={{ fontWeight: 700 }}>Excluir bloco?</DialogTitle>
        <DialogContent>
          <Typography variant="body2" color="text.secondary">
            Tem certeza que deseja remover o bloco{' '}
            <strong>{deletingBlock?.title || deletingBlock?.type}</strong> da página inicial? Esta ação não pode ser desfeita.
          </Typography>
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setDeletingBlock(null)} disabled={deleting}>
            Cancelar
          </Button>
          <Button color="error" variant="contained" onClick={handleConfirmDelete} disabled={deleting}>
            {deleting ? 'Excluindo...' : 'Excluir'}
          </Button>
        </DialogActions>
      </Dialog>
    </AdminLayout>
  );
}
