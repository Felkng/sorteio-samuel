import React, { useEffect, useState } from 'react';
import {
  AppBar,
  Box,
  Button,
  Container,
  Divider,
  Drawer,
  IconButton,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Stack,
  Toolbar,
  Tooltip,
  Typography,
} from '@mui/material';
import ArrowForwardIcon from '@mui/icons-material/ArrowForward';
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined';
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined';
import PersonOutlineIcon from '@mui/icons-material/PersonOutline';
import AdminPanelSettingsOutlinedIcon from '@mui/icons-material/AdminPanelSettingsOutlined';
import MenuIcon from '@mui/icons-material/Menu';
import CloseIcon from '@mui/icons-material/Close';
import AutoStoriesOutlinedIcon from '@mui/icons-material/AutoStoriesOutlined';
import ConfirmationNumberOutlinedIcon from '@mui/icons-material/ConfirmationNumberOutlined';
import LoginIcon from '@mui/icons-material/Login';
import LogoutIcon from '@mui/icons-material/Logout';
import { Link as RouterLink, useLocation } from 'react-router-dom';
import { useThemeMode } from '../../contexts/ThemeModeContext';
import { useAuth } from '../../contexts/AuthContext';

export default function PublicLayout({ children }) {
  const location = useLocation();
  const { mode, toggleColorMode } = useThemeMode();
  const { user, isAuthenticated, logout } = useAuth();
  const [scrolled, setScrolled] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 16);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  useEffect(() => {
    setMobileMenuOpen(false);
  }, [location.pathname]);

  const isHome = location.pathname === '/';
  const isDark = mode === 'dark';
  const firstName = user?.name ? user.name.split(' ')[0] : 'Perfil';

  return (
    <Box
      sx={{
        display: 'flex',
        flexDirection: 'column',
        minHeight: '100vh',
        bgcolor: 'background.default',
        overflowX: 'hidden',
        width: '100%',
      }}
    >
      <AppBar
        position="sticky"
        elevation={0}
        sx={{
          backgroundColor: scrolled
            ? isDark
              ? 'rgba(11, 15, 13, 0.82)'
              : 'rgba(255, 255, 255, 0.82)'
            : 'transparent',
          backdropFilter: scrolled ? 'blur(12px)' : 'none',
          borderBottom: '1px solid',
          borderColor: scrolled ? 'divider' : 'transparent',
          color: 'text.primary',
          transition: 'background-color 0.25s ease, border-color 0.25s ease, backdrop-filter 0.25s ease',
        }}
      >
        <Container maxWidth="lg">
          <Toolbar disableGutters sx={{ justifyContent: 'space-between', minHeight: 68 }}>
            <Stack
              component={RouterLink}
              to="/"
              direction="row"
              alignItems="center"
              spacing={1.25}
              sx={{ textDecoration: 'none', color: 'text.primary', flexShrink: 0 }}
            >
              <Box
                sx={{
                  width: 10,
                  height: 10,
                  borderRadius: '50%',
                  bgcolor: 'primary.main',
                }}
              />
              <Typography variant="h6" fontWeight={700} letterSpacing="-0.02em">
                Samuel
              </Typography>
            </Stack>

            {/* Lado direito: links desktop + toggle tema único + CTA/menu mobile */}
            <Stack direction="row" alignItems="center" spacing={{ xs: 1, md: 1.25 }}>
              <Stack
                direction="row"
                alignItems="center"
                spacing={1.25}
                sx={{ display: { xs: 'none', md: 'flex' } }}
              >
                <Button
                  component={RouterLink}
                  to="/"
                  color="inherit"
                  sx={{
                    color: isHome ? 'text.primary' : 'text.secondary',
                    fontWeight: isHome ? 600 : 500,
                    px: 1.25,
                    '&:hover': {
                      backgroundColor: 'action.hover',
                      color: 'text.primary',
                    },
                  }}
                >
                  História
                </Button>

                {isAuthenticated && user?.role === 'admin' && (
                  <Button
                    component={RouterLink}
                    to="/admin"
                    color="inherit"
                    startIcon={<AdminPanelSettingsOutlinedIcon fontSize="small" />}
                    sx={{
                      color: location.pathname.startsWith('/admin') ? 'primary.main' : 'text.secondary',
                      fontWeight: location.pathname.startsWith('/admin') ? 600 : 500,
                      px: 1.25,
                      '&:hover': { backgroundColor: 'action.hover', color: 'text.primary' },
                    }}
                  >
                    Admin
                  </Button>
                )}

                {isAuthenticated ? (
                  <Button
                    component={RouterLink}
                    to="/perfil"
                    color="inherit"
                    startIcon={<PersonOutlineIcon fontSize="small" />}
                    sx={{
                      color: location.pathname === '/perfil' ? 'text.primary' : 'text.secondary',
                      fontWeight: 500,
                      px: 1.25,
                      '&:hover': { backgroundColor: 'action.hover', color: 'text.primary' },
                    }}
                  >
                    {firstName}
                  </Button>
                ) : (
                  <Button
                    component={RouterLink}
                    to="/login"
                    color="inherit"
                    sx={{
                      color: location.pathname === '/login' ? 'text.primary' : 'text.secondary',
                      fontWeight: 500,
                      px: 1.25,
                      '&:hover': { backgroundColor: 'action.hover', color: 'text.primary' },
                    }}
                  >
                    Entrar
                  </Button>
                )}
              </Stack>

              <Tooltip title={isDark ? 'Mudar para modo claro' : 'Mudar para modo escuro'}>
                <IconButton
                  onClick={toggleColorMode}
                  aria-label="Alternar modo escuro"
                  size="small"
                  sx={{
                    color: 'text.secondary',
                    border: '1px solid',
                    borderColor: 'divider',
                    borderRadius: 2,
                    '&:hover': { color: 'text.primary', bgcolor: 'action.hover' },
                  }}
                >
                  {isDark ? <LightModeOutlinedIcon fontSize="small" /> : <DarkModeOutlinedIcon fontSize="small" />}
                </IconButton>
              </Tooltip>

              <Button
                component={RouterLink}
                to="/sorteios"
                variant="contained"
                color="primary"
                endIcon={<ArrowForwardIcon sx={{ fontSize: 16 }} />}
                sx={{
                  display: { xs: 'none', md: 'inline-flex' },
                  borderRadius: 2,
                  px: 2.25,
                  py: 0.85,
                  fontSize: '0.9rem',
                  transition: 'transform 0.2s ease, background-color 0.2s ease',
                  '&:hover': {
                    bgcolor: 'primary.dark',
                    transform: 'translateY(-1px)',
                  },
                }}
              >
                Sorteios
              </Button>

              <IconButton
                onClick={() => setMobileMenuOpen(true)}
                aria-label="Abrir menu de navegação"
                size="small"
                sx={{
                  display: { xs: 'inline-flex', md: 'none' },
                  color: 'text.primary',
                  border: '1px solid',
                  borderColor: 'divider',
                  borderRadius: 2,
                }}
              >
                <MenuIcon fontSize="small" />
              </IconButton>
            </Stack>
          </Toolbar>
        </Container>
      </AppBar>

      {/* Drawer Lateral Mobile */}
      <Drawer
        anchor="right"
        open={mobileMenuOpen}
        onClose={() => setMobileMenuOpen(false)}
        PaperProps={{
          sx: {
            width: 280,
            maxWidth: '85vw',
            borderRadius: 0,
            bgcolor: 'background.default',
          },
        }}
      >
        <Box sx={{ p: 2, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Typography variant="subtitle1" fontWeight={700}>
            Menu
          </Typography>
          <IconButton onClick={() => setMobileMenuOpen(false)} aria-label="Fechar menu" size="small">
            <CloseIcon fontSize="small" />
          </IconButton>
        </Box>
        <Divider />

        <List sx={{ px: 1, py: 1.5 }}>
          <ListItemButton component={RouterLink} to="/" selected={isHome} sx={{ borderRadius: 2 }}>
            <ListItemIcon sx={{ minWidth: 36 }}>
              <AutoStoriesOutlinedIcon fontSize="small" />
            </ListItemIcon>
            <ListItemText primary="História" />
          </ListItemButton>

          <ListItemButton
            component={RouterLink}
            to="/sorteios"
            selected={location.pathname.startsWith('/sorteios')}
            sx={{ borderRadius: 2 }}
          >
            <ListItemIcon sx={{ minWidth: 36 }}>
              <ConfirmationNumberOutlinedIcon fontSize="small" />
            </ListItemIcon>
            <ListItemText primary="Sorteios" />
          </ListItemButton>

          {isAuthenticated && user?.role === 'admin' && (
            <ListItemButton
              component={RouterLink}
              to="/admin"
              selected={location.pathname.startsWith('/admin')}
              sx={{ borderRadius: 2 }}
            >
              <ListItemIcon sx={{ minWidth: 36 }}>
                <AdminPanelSettingsOutlinedIcon fontSize="small" />
              </ListItemIcon>
              <ListItemText primary="Painel Admin" />
            </ListItemButton>
          )}

          {isAuthenticated ? (
            <>
              <ListItemButton
                component={RouterLink}
                to="/perfil"
                selected={location.pathname === '/perfil'}
                sx={{ borderRadius: 2 }}
              >
                <ListItemIcon sx={{ minWidth: 36 }}>
                  <PersonOutlineIcon fontSize="small" />
                </ListItemIcon>
                <ListItemText primary={`Meu Perfil (${firstName})`} />
              </ListItemButton>

              <Divider sx={{ my: 1.5 }} />

              <ListItemButton
                onClick={() => {
                  setMobileMenuOpen(false);
                  logout();
                }}
                sx={{ borderRadius: 2, color: 'error.main' }}
              >
                <ListItemIcon sx={{ minWidth: 36, color: 'error.main' }}>
                  <LogoutIcon fontSize="small" />
                </ListItemIcon>
                <ListItemText primary="Sair" />
              </ListItemButton>
            </>
          ) : (
            <ListItemButton
              component={RouterLink}
              to="/login"
              selected={location.pathname === '/login'}
              sx={{ borderRadius: 2 }}
            >
              <ListItemIcon sx={{ minWidth: 36 }}>
                <LoginIcon fontSize="small" />
              </ListItemIcon>
              <ListItemText primary="Entrar" />
            </ListItemButton>
          )}
        </List>
      </Drawer>

      <Box component="main" sx={{ flexGrow: 1, pb: 10, width: '100%' }}>
        {children}
      </Box>
    </Box>
  );
}
