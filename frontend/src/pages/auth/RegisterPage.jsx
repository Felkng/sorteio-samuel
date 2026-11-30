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
  formatCPF,
  formatWhatsApp,
  isCompleteCPF,
  isValidEmail,
  isValidWhatsApp,
} from '../../utils/masks';

export default function RegisterPage() {
  const { register } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const fromPath = location.state?.from || '/sorteios';

  const [name, setName] = useState('');
  const [cpf, setCpf] = useState('');
  const [whatsapp, setWhatsapp] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [fieldErrors, setFieldErrors] = useState({});
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const clearFieldError = (field) => {
    if (fieldErrors[field]) {
      setFieldErrors((prev) => ({ ...prev, [field]: '' }));
    }
  };

  const validateForm = () => {
    const errs = {};
    if (name.trim().length < 2) errs.name = 'Informe seu nome completo.';
    if (!isCompleteCPF(cpf)) errs.cpf = 'Informe um CPF completo com 11 dígitos.';
    if (!isValidWhatsApp(whatsapp)) errs.whatsapp = 'Informe o WhatsApp com DDD e 8 ou 9 dígitos.';
    if (!email.includes('@') || !isValidEmail(email)) {
      errs.email = 'Informe um e-mail válido contendo @ (ex: seu@email.com).';
    }
    if (password.length < 6) errs.password = 'A senha deve ter no mínimo 6 caracteres.';
    if (confirmPassword !== password) {
      errs.confirmPassword = 'As senhas não conferem.';
    }
    return errs;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    const errs = validateForm();
    if (Object.keys(errs).length > 0) {
      setFieldErrors(errs);
      return;
    }

    setSubmitting(true);
    try {
      await register({
        name: name.trim(),
        cpf: cpf.trim(),
        whatsapp: whatsapp.trim(),
        email: email.trim(),
        password,
      });
      navigate(fromPath, { replace: true });
    } catch (err) {
      setError(err.message || 'Não foi possível concluir o cadastro.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Container maxWidth="xs" sx={{ mt: { xs: 4, md: 7 } }}>
      <Paper elevation={0} sx={{ p: 4, borderRadius: 4, border: '1px solid', borderColor: 'divider' }}>
        <Typography variant="h4" component="h1" gutterBottom>
          Criar Conta
        </Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 3 }}>
          Cadastre-se uma única vez para reservar números rapidamente e guardar seus comprovantes.
        </Typography>

        {error && (
          <Alert severity="error" sx={{ mb: 2.5 }}>
            {error}
          </Alert>
        )}

        <Box component="form" onSubmit={handleSubmit} noValidate>
          <Stack spacing={2}>
            <TextField
              label="Nome completo"
              required
              fullWidth
              value={name}
              onChange={(e) => {
                setName(e.target.value);
                clearFieldError('name');
              }}
              error={Boolean(fieldErrors.name)}
              helperText={fieldErrors.name}
            />
            <TextField
              label="CPF"
              required
              fullWidth
              value={cpf}
              onChange={(e) => {
                setCpf(formatCPF(e.target.value));
                clearFieldError('cpf');
              }}
              placeholder="000.000.000-00"
              inputProps={{ maxLength: 14, inputMode: 'numeric' }}
              error={Boolean(fieldErrors.cpf)}
              helperText={fieldErrors.cpf}
            />
            <TextField
              label="WhatsApp com DDD"
              type="tel"
              required
              fullWidth
              value={whatsapp}
              onChange={(e) => {
                setWhatsapp(formatWhatsApp(e.target.value));
                clearFieldError('whatsapp');
              }}
              placeholder="(11) 99999-8888"
              inputProps={{ maxLength: 15, inputMode: 'numeric' }}
              error={Boolean(fieldErrors.whatsapp)}
              helperText={fieldErrors.whatsapp}
            />
            <TextField
              label="E-mail"
              type="email"
              required
              fullWidth
              value={email}
              onChange={(e) => {
                setEmail(e.target.value);
                clearFieldError('email');
              }}
              onBlur={() => {
                if (email && (!email.includes('@') || !isValidEmail(email))) {
                  setFieldErrors((prev) => ({
                    ...prev,
                    email: 'Informe um e-mail válido contendo @ (ex: seu@email.com).',
                  }));
                }
              }}
              placeholder="seu@email.com"
              error={Boolean(fieldErrors.email)}
              helperText={fieldErrors.email}
            />
            <PasswordField
              label="Senha"
              required
              fullWidth
              value={password}
              onChange={(e) => {
                setPassword(e.target.value);
                clearFieldError('password');
                clearFieldError('confirmPassword');
              }}
              error={Boolean(fieldErrors.password)}
              helperText={fieldErrors.password || 'Mínimo de 6 caracteres'}
              autoComplete="new-password"
            />
            <PasswordField
              label="Confirmar senha"
              required
              fullWidth
              value={confirmPassword}
              onChange={(e) => {
                setConfirmPassword(e.target.value);
                clearFieldError('confirmPassword');
              }}
              error={Boolean(fieldErrors.confirmPassword)}
              helperText={fieldErrors.confirmPassword}
              autoComplete="new-password"
            />
            <Button
              type="submit"
              variant="contained"
              color="primary"
              size="large"
              disabled={submitting}
              sx={{ borderRadius: 9999, py: 1.3, mt: 1 }}
            >
              {submitting ? <CircularProgress size={22} color="inherit" /> : 'Cadastrar e Entrar'}
            </Button>
          </Stack>
        </Box>

        <Typography variant="body2" color="text.secondary" sx={{ mt: 3, textAlign: 'center' }}>
          Já possui conta?{' '}
          <Link
            component={RouterLink}
            to="/login"
            state={{ from: fromPath }}
            fontWeight={600}
            underline="hover"
            color="primary.dark"
          >
            Fazer login
          </Link>
        </Typography>
      </Paper>
    </Container>
  );
}
