import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import {
  Box,
  IconButton,
  Paper,
  Stack,
  Typography,
} from '@mui/material';
import { keyframes } from '@mui/system';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined';
import WarningAmberOutlinedIcon from '@mui/icons-material/WarningAmberOutlined';
import CloseIcon from '@mui/icons-material/Close';
import { BRAND_COLORS } from '../theme/theme';

const slideInRight = keyframes`
  from {
    opacity: 0;
    transform: translateX(36px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
`;

const shrinkTimer = keyframes`
  from {
    transform: scaleX(1);
  }
  to {
    transform: scaleX(0);
  }
`;

const SEVERITY_MAP = {
  success: { color: BRAND_COLORS.primary, Icon: CheckCircleOutlineIcon },
  error: { color: BRAND_COLORS.danger, Icon: ErrorOutlineIcon },
  warning: { color: BRAND_COLORS.warning, Icon: WarningAmberOutlinedIcon },
  info: { color: BRAND_COLORS.info, Icon: InfoOutlinedIcon },
};

const NotificationContext = createContext({
  notify: () => {},
  notifySuccess: () => {},
  notifyError: () => {},
  notifyWarning: () => {},
  notifyInfo: () => {},
  dismiss: () => {},
});

function ToastItem({ toast, onDismiss }) {
  const { color, Icon } = SEVERITY_MAP[toast.severity] || SEVERITY_MAP.info;

  return (
    <Paper
      role="alert"
      elevation={6}
      sx={(t) => ({
        position: 'relative',
        overflow: 'hidden',
        minWidth: { xs: 280, sm: 320 },
        maxWidth: 400,
        borderRadius: 2.5,
        border: '1px solid',
        borderColor: t.palette.mode === 'dark' ? 'rgba(255,255,255,0.12)' : 'rgba(17,24,39,0.08)',
        bgcolor: t.palette.mode === 'dark' ? '#131a16' : '#ffffff',
        color: 'text.primary',
        boxShadow: t.palette.mode === 'dark'
          ? '0 14px 36px rgba(0, 0, 0, 0.55)'
          : '0 14px 36px rgba(17, 24, 39, 0.14)',
        animation: `${slideInRight} 0.28s cubic-bezier(0.22, 1, 0.36, 1) both`,
      })}
    >
      <Stack direction="row" alignItems="center" spacing={1.5} sx={{ px: 2, py: 1.5, pr: 1.25 }}>
        <Icon sx={{ color, fontSize: 22, flexShrink: 0 }} />
        <Typography variant="body2" fontWeight={500} sx={{ flexGrow: 1, lineHeight: 1.4 }}>
          {toast.message}
        </Typography>
        <IconButton
          size="small"
          aria-label="Fechar notificação"
          onClick={() => onDismiss(toast.id)}
          sx={{ color: 'text.secondary', '&:hover': { color: 'text.primary' } }}
        >
          <CloseIcon fontSize="small" />
        </IconButton>
      </Stack>

      {/* Barra de temporizador em slide na parte inferior */}
      <Box
        sx={{
          height: 3,
          width: '100%',
          bgcolor: 'action.hover',
        }}
      >
        <Box
          sx={{
            height: '100%',
            width: '100%',
            bgcolor: color,
            transformOrigin: 'left center',
            animation: `${shrinkTimer} ${toast.duration}ms linear forwards`,
          }}
        />
      </Box>
    </Paper>
  );
}

export function NotificationProvider({ children }) {
  const [toasts, setToasts] = useState([]);
  const timersRef = useRef({});
  const nextIdRef = useRef(1);

  const dismiss = useCallback((id) => {
    if (timersRef.current[id]) {
      clearTimeout(timersRef.current[id]);
      delete timersRef.current[id];
    }
    setToasts((prev) => prev.filter((item) => item.id !== id));
  }, []);

  const notify = useCallback(
    (message, { severity = 'info', duration = 4500 } = {}) => {
      if (!message) return null;
      const id = nextIdRef.current++;
      setToasts((prev) => [...prev.slice(-3), { id, message, severity, duration }]);
      timersRef.current[id] = setTimeout(() => {
        dismiss(id);
      }, duration);
      return id;
    },
    [dismiss]
  );

  useEffect(() => {
    const timers = timersRef.current;
    return () => {
      Object.values(timers).forEach(clearTimeout);
    };
  }, []);

  const value = useMemo(
    () => ({
      notify,
      notifySuccess: (msg, opts) => notify(msg, { ...opts, severity: 'success' }),
      notifyError: (msg, opts) => notify(msg, { ...opts, severity: 'error' }),
      notifyWarning: (msg, opts) => notify(msg, { ...opts, severity: 'warning' }),
      notifyInfo: (msg, opts) => notify(msg, { ...opts, severity: 'info' }),
      dismiss,
    }),
    [notify, dismiss]
  );

  return (
    <NotificationContext.Provider value={value}>
      {children}
      <Box
        aria-live="polite"
        sx={{
          position: 'fixed',
          bottom: { xs: 16, sm: 24 },
          right: { xs: 16, sm: 24 },
          zIndex: 1500,
          display: 'flex',
          flexDirection: 'column',
          gap: 1.25,
          pointerEvents: 'none',
          '& > *': {
            pointerEvents: 'auto',
          },
        }}
      >
        {toasts.map((toast) => (
          <ToastItem key={toast.id} toast={toast} onDismiss={dismiss} />
        ))}
      </Box>
    </NotificationContext.Provider>
  );
}

export function useNotification() {
  return useContext(NotificationContext);
}
