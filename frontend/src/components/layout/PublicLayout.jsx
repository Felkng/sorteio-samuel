import React, { useEffect, useState } from 'react';
import {
  AppBar,
  Box,
  Button,
  Container,
  IconButton,
  Stack,
  Toolbar,
  Tooltip,
  Typography,
} from '@mui/material';
import ArrowForwardIcon from '@mui/icons-material/ArrowForward';
import DarkModeOutlinedIcon from '@mui/icons-material/DarkModeOutlined';
import LightModeOutlinedIcon from '@mui/icons-material/LightModeOutlined';
import { Link as RouterLink, useLocation } from 'react-router-dom';
import { useThemeMode } from '../../contexts/ThemeModeContext';

export default function PublicLayout({ children }) {
  const location = useLocation();
  const { mode, toggleColorMode } = useThemeMode();
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 16);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  const isHome = location.pathname === '/';
  const isDark = mode === 'dark';

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', minHeight: '100vh', bgcolor: 'background.default' }}>
      <AppBar
        position="sticky"
        elevation={0}
        sx={{
          backgroundColor: scrolled
            ? isDark
              ? 'rgba(11, 15, 13, 0.78)'
              : 'rgba(255, 255, 255, 0.78)'
            : 'transparent',
          backdropFilter: scrolled ? 'blur(12px)' : 'none',
          borderBottom: '1px solid',
          borderColor: scrolled ? 'divider' : 'transparent',
          color: 'text.primary',
          transition: 'background-color 0.25s ease, border-color 0.25s ease, backdrop-filter 0.25s ease',
        }}
      >
        <Container maxWidth="lg">
          <Toolbar disableGutters sx={{ justifyContent: 'space-between', minHeight: 72 }}>
            <Stack
              component={RouterLink}
              to="/"
              direction="row"
              alignItems="center"
              spacing={1.25}
              sx={{ textDecoration: 'none', color: 'text.primary' }}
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

            <Stack direction="row" alignItems="center" spacing={{ xs: 1, sm: 1.5 }}>
              <Button
                component={RouterLink}
                to="/"
                color="inherit"
                sx={{
                  color: isHome ? 'text.primary' : 'text.secondary',
                  fontWeight: isHome ? 600 : 500,
                  px: 1.5,
                  '&:hover': {
                    backgroundColor: 'action.hover',
                    color: 'text.primary',
                  },
                }}
              >
                História
              </Button>

              <Tooltip title={isDark ? 'Mudar para modo claro' : 'Mudar para modo escuro'}>
                <IconButton
                  onClick={toggleColorMode}
                  aria-label="Alternar modo escuro"
                  size="small"
                  sx={{
                    color: 'text.secondary',
                    border: '1px solid',
                    borderColor: 'divider',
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
                  borderRadius: 9999,
                  px: 2.5,
                  py: 0.9,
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
            </Stack>
          </Toolbar>
        </Container>
      </AppBar>

      <Box component="main" sx={{ flexGrow: 1, pb: 10 }}>
        {children}
      </Box>
    </Box>
  );
}
