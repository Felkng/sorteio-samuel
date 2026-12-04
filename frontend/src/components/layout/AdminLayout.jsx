import React from 'react';
import {
  Box,
  Button,
  CircularProgress,
  Container,
  Paper,
  Stack,
  Typography,
} from '@mui/material';
import DashboardOutlinedIcon from '@mui/icons-material/DashboardOutlined';
import ConfirmationNumberOutlinedIcon from '@mui/icons-material/ConfirmationNumberOutlined';
import PeopleOutlineIcon from '@mui/icons-material/PeopleOutline';
import AutoStoriesOutlinedIcon from '@mui/icons-material/AutoStoriesOutlined';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import QrCodeScannerIcon from '@mui/icons-material/QrCodeScanner';
import LockOutlinedIcon from '@mui/icons-material/LockOutlined';
import { Link as RouterLink, Navigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';

const ADMIN_NAV = [
  { label: 'Dashboard', to: '/admin', exact: true, icon: <DashboardOutlinedIcon fontSize="small" /> },
  { label: 'Sorteios', to: '/admin/sorteios', exact: false, icon: <ConfirmationNumberOutlinedIcon fontSize="small" /> },
  { label: 'Usuários', to: '/admin/usuarios', exact: false, icon: <PeopleOutlineIcon fontSize="small" /> },
  { label: 'História', to: '/admin/landing', exact: false, icon: <AutoStoriesOutlinedIcon fontSize="small" /> },
  { label: 'WhatsApp', to: '/admin/whatsapp', exact: false, icon: <WhatsAppIcon fontSize="small" /> },
  { label: 'Validar QR', to: '/admin/validar', exact: true, icon: <QrCodeScannerIcon fontSize="small" /> },
];

export default function AdminLayout({ title, subtitle, action, children }) {
  const location = useLocation();
  const { user, isAuthenticated, loading } = useAuth();

  if (loading) {
    return (
      <Container maxWidth="lg" sx={{ py: 10, textAlign: 'center' }}>
        <CircularProgress />
      </Container>
    );
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: location.pathname }} replace />;
  }

  if (user?.role !== 'admin') {
    return (
      <Container maxWidth="sm" sx={{ py: 10 }}>
        <Paper variant="outlined" sx={{ p: 4, borderRadius: 2, textAlign: 'center' }}>
          <LockOutlinedIcon color="error" sx={{ fontSize: 44, mb: 1.5 }} />
          <Typography variant="h5" fontWeight={700} gutterBottom>
            Acesso restrito
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
            Esta área é exclusiva para administradores da plataforma.
          </Typography>
          <Button component={RouterLink} to="/sorteios" variant="contained" sx={{ borderRadius: 2 }}>
            Voltar aos Sorteios
          </Button>
        </Paper>
      </Container>
    );
  }

  return (
    <Container maxWidth="lg" sx={{ py: { xs: 4, md: 5 } }}>
      <Stack spacing={4}>
        {/* Sub-navegação minimalista do Painel Admin */}
        <Stack
          direction={{ xs: 'column', sm: 'row' }}
          spacing={2}
          alignItems={{ xs: 'flex-start', sm: 'center' }}
          justifyContent="space-between"
          sx={{ pb: 2, borderBottom: '1px solid', borderColor: 'divider' }}
        >
          <Stack direction="row" spacing={1} flexWrap="wrap" useFlexGap>
            {ADMIN_NAV.map((item) => {
              const isActive = item.exact
                ? location.pathname === item.to
                : location.pathname.startsWith(item.to);
              return (
                <Button
                  key={item.to}
                  component={RouterLink}
                  to={item.to}
                  variant={isActive ? 'contained' : 'text'}
                  color={isActive ? 'primary' : 'inherit'}
                  startIcon={item.icon}
                  sx={{
                    borderRadius: 2,
                    px: 2.25,
                    color: isActive ? undefined : 'text.secondary',
                    fontWeight: isActive ? 700 : 500,
                  }}
                >
                  {item.label}
                </Button>
              );
            })}
          </Stack>
          {action}
        </Stack>

        {(title || subtitle) && (
          <Box>
            {title && (
              <Typography variant="h4" component="h1" fontWeight={700}>
                {title}
              </Typography>
            )}
            {subtitle && (
              <Typography variant="body1" color="text.secondary" sx={{ mt: 0.5 }}>
                {subtitle}
              </Typography>
            )}
          </Box>
        )}

        {children}
      </Stack>
    </Container>
  );
}
