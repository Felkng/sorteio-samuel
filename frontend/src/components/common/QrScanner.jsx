import React, { useEffect, useId, useRef, useState } from 'react';
import { Alert, Box, CircularProgress, Stack, Typography } from '@mui/material';
import { Html5Qrcode } from 'html5-qrcode';

export default function QrScanner({ active, onScan, onError }) {
  const rawId = useId();
  const elementId = `qr-reader-${rawId.replace(/[^a-zA-Z0-9_-]/g, '')}`;
  const scannerRef = useRef(null);
  const lastScanRef = useRef('');
  const [starting, setStarting] = useState(false);
  const [cameraError, setCameraError] = useState('');

  useEffect(() => {
    if (!active) {
      return undefined;
    }

    let cancelled = false;
    const html5QrCode = new Html5Qrcode(elementId);
    scannerRef.current = html5QrCode;
    lastScanRef.current = '';
    setCameraError('');
    setStarting(true);

    html5QrCode
      .start(
        { facingMode: 'environment' },
        { fps: 10, qrbox: { width: 240, height: 240 } },
        (decodedText) => {
          const clean = String(decodedText || '').trim();
          if (!clean || clean === lastScanRef.current) return;
          lastScanRef.current = clean;
          onScan?.(clean);
        },
        () => {
          // Ignora frames sem QR Code
        }
      )
      .then(() => {
        if (!cancelled) setStarting(false);
      })
      .catch((err) => {
        if (cancelled) return;
        setStarting(false);
        const message =
          'Não foi possível acessar a câmera. Verifique as permissões do navegador ou valide digitando o código de verificação manualmente.';
        setCameraError(message);
        onError?.(err?.message || message);
      });

    return () => {
      cancelled = true;
      const instance = scannerRef.current;
      scannerRef.current = null;
      if (instance) {
        Promise.resolve()
          .then(() => (instance.isScanning ? instance.stop() : null))
          .then(() => instance.clear())
          .catch(() => {});
      }
    };
  }, [active, elementId, onScan, onError]);

  if (!active) return null;

  return (
    <Box
      sx={{
        p: 2,
        borderRadius: 3,
        border: '1px solid',
        borderColor: 'divider',
        bgcolor: 'background.paper',
      }}
    >
      {starting && (
        <Stack direction="row" spacing={1.5} alignItems="center" justifyContent="center" sx={{ py: 3 }}>
          <CircularProgress size={20} />
          <Typography variant="body2" color="text.secondary">
            Solicitando acesso à câmera...
          </Typography>
        </Stack>
      )}
      {cameraError && (
        <Alert severity="warning" sx={{ mb: 1.5 }}>
          {cameraError}
        </Alert>
      )}
      <Box
        id={elementId}
        sx={{
          width: '100%',
          maxWidth: 420,
          mx: 'auto',
          overflow: 'hidden',
          borderRadius: 2,
          '& video': {
            borderRadius: 2,
            width: '100% !important',
          },
        }}
      />
    </Box>
  );
}
