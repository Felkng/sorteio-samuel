import React from 'react';
import {
  Box,
  Button,
  Chip,
  Divider,
  Paper,
  Stack,
  Typography,
} from '@mui/material';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import PrintOutlinedIcon from '@mui/icons-material/PrintOutlined';
import VerifiedOutlinedIcon from '@mui/icons-material/VerifiedOutlined';
import { QRCodeSVG } from 'qrcode.react';
import { useNotification } from '../../contexts/NotificationContext';
import { formatCPF, formatWhatsApp } from '../../utils/masks';
import { copyTextToClipboard } from '../../utils/clipboard';

function formatIssuedAt(value) {
  if (!value) return '—';
  try {
    return new Date(value).toLocaleString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch {
    return String(value);
  }
}

export default function ReceiptCard({ receipt, compact = false }) {
  const { notifySuccess, notifyError } = useNotification();

  if (!receipt) return null;

  const handleCopyHash = async () => {
    const ok = await copyTextToClipboard(receipt.auth_hash);
    if (ok) {
      notifySuccess('Código de autenticidade copiado!');
    } else {
      notifyError('Não foi possível copiar o código.');
    }
  };

  return (
    <Paper
      variant="outlined"
      sx={{
        p: compact ? 2.5 : 3,
        borderRadius: 3,
        borderColor: 'divider',
        bgcolor: 'background.paper',
      }}
    >
      <Stack spacing={2}>
        <Stack direction="row" justifyContent="space-between" alignItems="center" flexWrap="wrap" gap={1}>
          <Stack direction="row" spacing={1} alignItems="center">
            <VerifiedOutlinedIcon color="primary" fontSize="small" />
            <Typography variant="subtitle1" fontWeight={700}>
              Comprovante Oficial
            </Typography>
          </Stack>
          <Chip
            label={`Número #${receipt.number}`}
            color="primary"
            size="small"
            sx={{ fontWeight: 700 }}
          />
        </Stack>

        <Divider />

        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          spacing={2.5}
          alignItems={{ xs: 'center', sm: 'flex-start' }}
        >
          {/* Fundo sempre branco no QR Code para leitura confiável pela câmera mesmo no modo escuro */}
          <Box
            sx={{
              p: 1.5,
              borderRadius: 2,
              bgcolor: '#FFFFFF',
              border: '1px solid',
              borderColor: 'divider',
              display: 'inline-flex',
              flexShrink: 0,
            }}
          >
            <QRCodeSVG
              value={receipt.auth_hash}
              size={compact ? 116 : 140}
              level="M"
              includeMargin={false}
            />
          </Box>

          <Stack spacing={1} sx={{ flexGrow: 1, width: '100%', minWidth: 0 }}>
            {receipt.raffle_title && (
              <Box>
                <Typography variant="caption" color="text.secondary" display="block">
                  Sorteio
                </Typography>
                <Typography variant="body2" fontWeight={600}>
                  {receipt.raffle_title}
                </Typography>
              </Box>
            )}

            {receipt.buyer_name && (
              <Box>
                <Typography variant="caption" color="text.secondary" display="block">
                  Participante
                </Typography>
                <Typography variant="body2" fontWeight={500}>
                  {receipt.buyer_name}
                  {receipt.buyer_cpf ? ` · CPF ${formatCPF(receipt.buyer_cpf)}` : ''}
                </Typography>
                {receipt.buyer_whatsapp && (
                  <Typography variant="caption" color="text.secondary">
                    WhatsApp: {formatWhatsApp(receipt.buyer_whatsapp)}
                  </Typography>
                )}
              </Box>
            )}

            <Box>
              <Typography variant="caption" color="text.secondary" display="block">
                Emitido em
              </Typography>
              <Typography variant="body2">{formatIssuedAt(receipt.issued_at)}</Typography>
            </Box>

            <Box>
              <Typography variant="caption" color="text.secondary" display="block">
                Código de Autenticidade
              </Typography>
              <Typography
                variant="caption"
                component="code"
                sx={{
                  display: 'block',
                  p: 1,
                  mt: 0.5,
                  borderRadius: 1.5,
                  bgcolor: 'action.hover',
                  wordBreak: 'break-all',
                  fontFamily: 'monospace',
                  fontSize: '0.72rem',
                }}
              >
                {receipt.auth_hash}
              </Typography>
            </Box>
          </Stack>
        </Stack>

        <Stack direction="row" spacing={1} justifyContent="flex-end" flexWrap="wrap">
          <Button
            size="small"
            variant="outlined"
            startIcon={<ContentCopyIcon fontSize="small" />}
            onClick={handleCopyHash}
          >
            Copiar Código
          </Button>
          {!compact && (
            <Button
              size="small"
              variant="text"
              color="inherit"
              startIcon={<PrintOutlinedIcon fontSize="small" />}
              onClick={() => window.print()}
            >
              Imprimir
            </Button>
          )}
        </Stack>
      </Stack>
    </Paper>
  );
}
