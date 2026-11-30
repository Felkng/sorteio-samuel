import React, { useState } from 'react';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Link,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import { Link as RouterLink, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import PasswordField from '../../components/common/PasswordField';
import {
  formatLoginIdentifier,
  isCompleteCPF,
  isCPFInput,
  isValidEmail,
} from '../../utils/masks';

export default function LoginPage() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const fromPath = location.state?.from || '/sorteios';
  const infoNotice = location.state?.notice || '';

  const [identifier, setIdentifier] = useState('');
  const [identifierError, setIdentifierError] = useState('');
  const [password, setPassword] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const handleIdentifierChange = (e) => {
    const formatted = formatLoginIdentifier(e.target.value);
    setIdentifier(formatted);
    if (identifierError) setIdentifierError('');
  };

  const validateIdentifier = (val) => {
    const trimmed = val.trim();
    if (!trimmed) return 'Informe seu e-mail ou CPF.';
    if (isCPFInput(trimmed)) {
      if (!isCompleteCPF(trimmed)) return 'Informe os 11 dígitos do CPF.';
      return '';
    }
    if (!trimmed.includes('@') || !isValidEmail(trimmed)) {
      return 'Informe um e-mail válido contendo @ (ex: seu@email.com).';
    }
    return '';
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    const idErr = validateIdentifier(identifier);
    if (idErr) {
      setIdentifierError(idErr);
      return;
    }

    setSubmitting(true);
    try {
      await login({ identifier: identifier.trim(), password });
      navigate(fromPath, { replace: true });
    } catch (err) {
      setError(err.message || 'Falha ao entrar. Verifique seus dados.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Container maxWidth="xs" sx={{ mt: { xs: 5, md: 8 } }}>
      <Paper elevation={0} sx={{ p: 4, borderRadius: 4, border: '1px solid', borderColor: 'divider' }}>
        <Typography variant="h4" component="h1" gutterBottom>
          Entrar
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
          Acesse com seu <strong>E-mail ou CPF</strong> e senha para participar dos sorteios e acessar seus comprovantes.
        </Typography>

        {infoNotice && (
          <Alert severity="info" sx={{ mb: 2.5 }}>
            {infoNotice}
          </Alert>
        )}

        {error && (
          <Alert severity="error" sx={{ mb: 2.5 }}>
            {error}
          </Alert>
        )}

        <Box component="form" onSubmit={handleSubmit} noValidate>
          <Stack spacing={2.5}>
            <TextField
              label="E-mail ou CPF"
              required
              fullWidth
              value={identifier}
              onChange={handleIdentifierChange}
              onBlur={() => identifier && setIdentifierError(validateIdentifier(identifier))}
              error={Boolean(identifierError)}
              helperText={identifierError}
              placeholder="seu@email.com ou 000.000.000-00"
              autoComplete="username"
            />
            <PasswordField
              label="Senha"
              required
              fullWidth
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
            />
            <Button
              type="submit"
              variant="contained"
              color="primary"
              size="large"
              disabled={submitting}
              sx={{ borderRadius: 9999, py: 1.3 }}
            >
              {submitting ? <CircularProgress size={22} color="inherit" /> : 'Entrar'}
            </Button>
          </Stack>
        </Box>

        <Typography variant="body2" color="text.secondary" sx={{ mt: 3, textAlign: 'center' }}>
          Ainda não tem conta?{' '}
          <Link
            component={RouterLink}
            to="/cadastro"
            state={{ from: fromPath }}
            fontWeight={600}
            underline="hover"
            color="primary.dark"
          >
            Criar conta
          </Link>
        </Typography>
      </Paper>
    </Container>
  );
}
