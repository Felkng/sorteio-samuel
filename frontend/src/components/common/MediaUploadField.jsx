import React, { useRef, useState } from 'react';
import {
  Box,
  Button,
  CircularProgress,
  IconButton,
  Paper,
  Stack,
  Typography,
} from '@mui/material';
import CloudUploadOutlinedIcon from '@mui/icons-material/CloudUploadOutlined';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import ContentPasteIcon from '@mui/icons-material/ContentPaste';
import { uploadAdminMedia } from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';

const MAX_BYTES = 15 * 1024 * 1024; // 15 MB

export default function MediaUploadField({ value = [], onChange, label = 'Imagens e Vídeos do Prêmio' }) {
  const inputRef = useRef(null);
  const { notifyError, notifySuccess } = useNotification();
  const [uploading, setUploading] = useState(false);

  const handleFiles = async (fileList) => {
    const files = Array.from(fileList || []).filter(Boolean);
    if (files.length === 0) return;

    setUploading(true);
    const added = [];
    try {
      for (const file of files) {
        if (file.size > MAX_BYTES) {
          notifyError(`"${file.name || 'Arquivo'}" excede o limite de 15 MB.`);
          continue;
        }
        const isImage = file.type.startsWith('image/');
        const isVideo = file.type.startsWith('video/');
        if (!isImage && !isVideo) {
          notifyError(`"${file.name || 'Arquivo'}" não é uma imagem ou vídeo suportado.`);
          continue;
        }
        const uploaded = await uploadAdminMedia(file);
        added.push({ url: uploaded.url, type: uploaded.type });
      }
      if (added.length > 0) {
        onChange?.([...value, ...added]);
        notifySuccess(
          added.length === 1 ? 'Arquivo enviado com sucesso!' : `${added.length} arquivos enviados com sucesso!`
        );
      }
    } catch (err) {
      notifyError(err.message || 'Erro ao enviar arquivo.');
    } finally {
      setUploading(false);
      if (inputRef.current) inputRef.current.value = '';
    }
  };

  const handlePaste = (e) => {
    const items = e.clipboardData?.items;
    if (!items) return;
    const files = [];
    for (let i = 0; i < items.length; i += 1) {
      const item = items[i];
      if (item.kind === 'file') {
        const f = item.getAsFile();
        if (f) files.push(f);
      }
    }
    if (files.length > 0) {
      e.preventDefault();
      handleFiles(files);
    }
  };

  const handleDrop = (e) => {
    e.preventDefault();
    if (e.dataTransfer?.files?.length) {
      handleFiles(e.dataTransfer.files);
    }
  };

  const handleRemove = (index) => {
    onChange?.(value.filter((_, i) => i !== index));
  };

  return (
    <Box sx={{ width: '100%' }}>
      <Typography variant="subtitle2" fontWeight={600} gutterBottom>
        {label}
      </Typography>

      <Paper
        variant="outlined"
        tabIndex={0}
        onPaste={handlePaste}
        onDragOver={(e) => e.preventDefault()}
        onDrop={handleDrop}
        sx={{
          p: 2.5,
          borderRadius: 2,
          borderStyle: 'dashed',
          borderColor: 'divider',
          textAlign: 'center',
          cursor: 'pointer',
          transition: 'border-color 0.2s ease, background-color 0.2s ease',
          '&:hover, &:focus': {
            borderColor: 'primary.main',
            bgcolor: 'action.hover',
            outline: 'none',
          },
        }}
      >
        <input
          ref={inputRef}
          type="file"
          accept="image/*,video/*"
          multiple
          hidden
          data-testid="media-file-input"
          onChange={(e) => handleFiles(e.target.files)}
        />

        <Stack spacing={1.25} alignItems="center">
          {uploading ? (
            <CircularProgress size={26} />
          ) : (
            <CloudUploadOutlinedIcon color="primary" sx={{ fontSize: 32 }} />
          )}
          <Typography variant="body2" fontWeight={600}>
            {uploading ? 'Enviando arquivo...' : 'Clique para enviar ou arraste imagens/vídeos aqui'}
          </Typography>
          <Stack direction="row" spacing={0.75} alignItems="center" justifyContent="center" flexWrap="wrap">
            <ContentPasteIcon sx={{ fontSize: 15, color: 'text.secondary' }} />
            <Typography variant="caption" color="text.secondary">
              Você também pode clicar nesta área e pressionar <strong>Ctrl+V</strong> para colar uma imagem copiada (máx. 15 MB).
            </Typography>
          </Stack>
          <Button
            size="small"
            variant="outlined"
            disabled={uploading}
            onClick={() => inputRef.current?.click()}
            sx={{ mt: 0.5 }}
          >
            Selecionar do Computador
          </Button>
        </Stack>
      </Paper>

      {value.length > 0 && (
        <Box
          sx={{
            display: 'grid',
            gridTemplateColumns: { xs: 'repeat(2, 1fr)', sm: 'repeat(3, 1fr)' },
            gap: 1.5,
            mt: 2,
          }}
        >
          {value.map((item, idx) => (
            <Paper
              key={`${item.url}-${idx}`}
              variant="outlined"
              sx={{
                position: 'relative',
                borderRadius: 2,
                overflow: 'hidden',
                aspectRatio: '16 / 10',
                bgcolor: 'action.hover',
              }}
            >
              {item.type === 'video' ? (
                <Box
                  component="video"
                  src={item.url}
                  controls
                  sx={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                />
              ) : (
                <Box
                  component="img"
                  src={item.url}
                  alt={`Mídia ${idx + 1}`}
                  sx={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                />
              )}
              <IconButton
                size="small"
                aria-label={`Remover mídia ${idx + 1}`}
                onClick={() => handleRemove(idx)}
                sx={{
                  position: 'absolute',
                  top: 6,
                  right: 6,
                  bgcolor: 'rgba(0,0,0,0.65)',
                  color: '#fff',
                  '&:hover': { bgcolor: 'error.main' },
                }}
              >
                <DeleteOutlineIcon fontSize="small" />
              </IconButton>
            </Paper>
          ))}
        </Box>
      )}
    </Box>
  );
}
