import React from 'react';
import {
  AppBar,
  Box,
  Button,
  Container,
  Stack,
  Toolbar,
  Typography,
} from '@mui/material';
import FavoriteIcon from '@mui/icons-material/Favorite';
import ConfirmationNumberIcon from '@mui/icons-material/ConfirmationNumber';
import { Link as RouterLink, useLocation } from 'react-router-dom';

export default function PublicLayout({ children }) {
  const location = useLocation();

  return (
    <Box sx={{ display: 'flex', flexDirection: 'column', minHeight: '100vh', bgcolor: 'background.default' }}>
      <AppBar position="sticky" elevation={0} color="primary">
        <Container maxWidth="lg">
          <Toolbar disableGutters sx={{ justifyContent: 'space-between', gap: 2 }}>
            <Stack
              component={RouterLink}
              to="/"
              direction="row"
              alignItems="center"
              spacing={1}
              sx={{ textDecoration: 'none', color: 'primary.contrastText' }}
            >
              <FavoriteIcon />
              <Typography variant="h6" fontWeight={700}>
                Sorteio Samuel
              </Typography>
            </Stack>

            <Stack direction="row" spacing={1}>
              <Button
                component={RouterLink}
                to="/"
                color="inherit"
                variant={location.pathname === '/' ? 'outlined' : 'text'}
                sx={{
                  borderColor: 'rgba(255,255,255,0.7)',
                }}
              >
                História
              </Button>
              <Button
                component={RouterLink}
                to="/sorteios"
                variant="contained"
                color="secondary"
                startIcon={<ConfirmationNumberIcon />}
                sx={{ boxShadow: 'none' }}
              >
                Sorteios
              </Button>
            </Stack>
          </Toolbar>
        </Container>
      </AppBar>

      <Box component="main" sx={{ flexGrow: 1, pb: 8 }}>
        {children}
      </Box>

      <Box
        component="footer"
        sx={{
          py: 3,
          px: 2,
          mt: 'auto',
          bgcolor: 'secondary.main',
          color: 'secondary.contrastText',
          textAlign: 'center',
        }}
      >
        <Container maxWidth="lg">
          <Typography variant="body2" fontWeight={500}>
            Plataforma Solidária Sorteio Samuel — Transparência e carinho em cada cota.
          </Typography>
        </Container>
      </Box>
    </Box>
  );
}
