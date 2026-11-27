import React, { useEffect, useState } from 'react';
import {
  AppBar,
  Box,
  Button,
  Container,
  Stack,
  Toolbar,
  Typography,
} from '@mui/material';
import ArrowForwardIcon from '@mui/icons-material/ArrowForward';
import { Link as RouterLink, useLocation } from 'react-router-dom';

export default function PublicLayout({ children }) {
  const location = useLocation();
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 16);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  const isHome = location.pathname === '/';

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', minHeight: '100vh', bgcolor: 'background.default' }}>
      <AppBar
        position="sticky"
        elevation={0}
        sx={{
          backgroundColor: scrolled ? 'rgba(255, 255, 255, 0.78)' : 'transparent',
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

            <Stack direction="row" alignItems="center" spacing={2}>
              <Button
                component={RouterLink}
                to="/"
                color="inherit"
                sx={{
                  color: isHome ? 'text.primary' : 'text.secondary',
                  fontWeight: isHome ? 600 : 500,
                  px: 1.5,
                  '&:hover': {
                    backgroundColor: 'rgba(17, 24, 39, 0.04)',
                    color: 'text.primary',
                  },
                }}
              >
                História
              </Button>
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

      <Box
        component="footer"
        sx={{
          py: 4,
          px: 2,
          mt: 'auto',
          borderTop: '1px solid',
          borderColor: 'divider',
          bgcolor: 'transparent',
          textAlign: 'center',
        }}
      >
        <Container maxWidth="lg">
          <Typography variant="body2" color="text.secondary">
            Sorteio Samuel — Transparência e carinho em cada cota.
          </Typography>
        </Container>
      </Box>
    </Box>
  );
}
