import React, { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Box,
  Button,
  Chip,
  CircularProgress,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  TextField,
  Typography,
} from '@mui/material';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import LinkOffIcon from '@mui/icons-material/LinkOff';
import RefreshIcon from '@mui/icons-material/Refresh';
import SendOutlinedIcon from '@mui/icons-material/SendOutlined';
import CheckCircleOutlineIcon from '@mui/icons-material/CheckCircleOutline';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import HourglassEmptyIcon from '@mui/icons-material/HourglassEmpty';
import AdminLayout from '../../components/layout/AdminLayout';
import {
  connectAdminWhatsApp,
  disconnectAdminWhatsApp,
  getAdminWhatsAppStatus,
  resendAdminReceiptWhatsApp,
  sendAdminWhatsAppTest,
} from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';
import { formatWhatsApp, isValidWhatsApp } from '../../utils/masks';

function ReceiptWhatsAppBadge({ status }) {
  if (status === 'sent') {
    return <Chip size="small" color="primary" icon={<CheckCircleOutlineIcon />} label="Enviado" />;
  }
  if (status === 'failed') {
    return <Chip size="small" color="error" icon={<ErrorOutlineIcon />} label="Falhou" />;
  }
  return <Chip size="small" variant="outlined" icon={<HourglassEmptyIcon />} label="Não enviado" />;
}

export default function AdminWhatsAppPage() {
  const { notifySuccess, notifyError } = useNotification();
  const [waState, setWaState] = useState(null);
  const [receipts, setReceipts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [connecting, setConnecting] = useState(false);
  const [disconnecting, setDisconnecting] = useState(false);
  const [resendingId, setResendingId] = useState('');

  // Form de teste rápido
  const [testPhone, setTestPhone] = useState('');
  const [testMessage, setTestMessage] = useState('Olá! Mensagem de teste do Sorteio Solidário do Samuel.');
  const [sendingTest, setSendingTest] = useState(false);

  const loadStatus = useCallback(async () => {
    try {
      const data = await getAdminWhatsAppStatus();
      setWaState(data.whatsapp || null);
      setReceipts(data.receipts || []);
    } catch (err) {
      notifyError(err.message || 'Erro ao consultar status do WhatsApp.');
    } finally {
      setLoading(false);
    }
  }, [notifyError]);

  useEffect(() => {
    loadStatus();
  }, [loadStatus]);

  // Polling automático enquanto aguarda leitura do QR Code ou conexão
  useEffect(() => {
    if (!waState || (waState.status !== 'qr_pending' && waState.status !== 'connecting')) {
      return undefined;
    }
    const timer = setInterval(loadStatus, 2500);
    return () => clearInterval(timer);
  }, [waState, loadStatus]);

  const handleConnect = async () => {
    setConnecting(true);
    try {
      const data = await connectAdminWhatsApp();
      setWaState(data.whatsapp);
      notifySuccess('Conexão iniciada! Escaneie o QR Code com o WhatsApp do seu celular.');
      setTimeout(loadStatus, 1000);
    } catch (err) {
      notifyError(err.message || 'Erro ao iniciar conexão do WhatsApp.');
    } finally {
      setConnecting(false);
    }
  };

  const handleDisconnect = async () => {
    setDisconnecting(true);
    try {
      const data = await disconnectAdminWhatsApp();
      setWaState(data.whatsapp);
      notifySuccess('WhatsApp desconectado.');
    } catch (err) {
      notifyError(err.message || 'Erro ao desconectar WhatsApp.');
    } finally {
      setDisconnecting(false);
    }
  };

  const handleResend = async (receiptId) => {
    setResendingId(receiptId);
    try {
      await resendAdminReceiptWhatsApp(receiptId);
      notifySuccess('Comprovante reenviado via WhatsApp!');
      await loadStatus();
    } catch (err) {
      notifyError(err.message || 'Falha ao reenviar comprovante.');
      await loadStatus();
    } finally {
      setResendingId('');
    }
  };

  const handleSendTest = async (e) => {
    e.preventDefault();
    if (!isValidWhatsApp(testPhone)) {
      notifyError('Informe um número de WhatsApp válido com DDD.');
      return;
    }
    if (!testMessage.trim()) {
      notifyError('Digite uma mensagem para o teste.');
      return;
    }
    setSendingTest(true);
    try {
      await sendAdminWhatsAppTest({ phone: testPhone, message: testMessage.trim() });
      notifySuccess('Mensagem de teste enviada com sucesso!');
    } catch (err) {
      notifyError(err.message || 'Erro ao enviar mensagem de teste.');
    } finally {
      setSendingTest(false);
    }
  };

  const isConnected = Boolean(waState?.connected);
  const isQrPending = waState?.status === 'qr_pending';
  const isConnecting = waState?.status === 'connecting';

  return (
    <AdminLayout
      title="Automação de WhatsApp"
      subtitle="Conecte seu WhatsApp para enviar automaticamente os comprovantes (com QR Code) assim que um pagamento ou venda física for confirmado."
      action={
        <Button variant="outlined" startIcon={<RefreshIcon />} onClick={loadStatus}>
          Atualizar
        </Button>
      }
    >
      {loading ? (
        <Box display="flex" justifyContent="center" py={8}>
          <CircularProgress />
        </Box>
      ) : (
        <Stack spacing={3.5}>
          {/* Card de Status & Pareamento */}
          <Paper variant="outlined" sx={{ p: { xs: 2.5, md: 3.5 }, borderRadius: 2 }}>
            <Stack spacing={3}>
              <Stack
                direction={{ xs: 'column', sm: 'row' }}
                spacing={2}
                justifyContent="space-between"
                alignItems={{ xs: 'flex-start', sm: 'center' }}
              >
                <Box>
                  <Stack direction="row" spacing={1.25} alignItems="center" mb={0.75}>
                    <WhatsAppIcon color={isConnected ? 'primary' : 'action'} />
                    <Typography variant="h6" fontWeight={700}>
                      Conexão do WhatsApp
                    </Typography>
                    <Chip
                      size="small"
                      color={isConnected ? 'primary' : isQrPending ? 'warning' : 'default'}
                      label={
                        isConnected
                          ? 'Conectado'
                          : isQrPending
                          ? 'Aguardando leitura do QR'
                          : isConnecting
                          ? 'Conectando...'
                          : 'Desconectado'
                      }
                      sx={{ fontWeight: 700 }}
                    />
                  </Stack>
                  <Typography variant="body2" color="text.secondary">
                    {isConnected
                      ? `Conectado ao número ${formatWhatsApp(waState?.phone || '') || waState?.phone}. Os comprovantes serão enviados automaticamente.`
                      : 'Quando desconectado, as compras continuam funcionando normalmente e você pode reenviar os comprovantes depois.'}
                  </Typography>
                </Box>

                <Stack direction="row" spacing={1}>
                  {isConnected ? (
                    <Button
                      variant="outlined"
                      color="error"
                      disabled={disconnecting}
                      startIcon={<LinkOffIcon />}
                      onClick={handleDisconnect}
                    >
                      {disconnecting ? 'Desconectando...' : 'Desconectar'}
                    </Button>
                  ) : (
                    <Button
                      variant="contained"
                      color="primary"
                      disabled={connecting || isConnecting}
                      startIcon={connecting || isConnecting ? <CircularProgress size={16} color="inherit" /> : <WhatsAppIcon />}
                      onClick={handleConnect}
                    >
                      {connecting || isConnecting ? 'Gerando QR Code...' : 'Conectar WhatsApp'}
                    </Button>
                  )}
                </Stack>
              </Stack>

              {waState?.last_error && (
                <Alert severity="warning">{waState.last_error}</Alert>
              )}

              {/* QR Code de Pareamento */}
              {isQrPending && waState?.qr_code_base64 && (
                <Box
                  sx={{
                    p: 3,
                    borderRadius: 2,
                    border: '1px solid',
                    borderColor: 'divider',
                    textAlign: 'center',
                  }}
                >
                  <Typography variant="subtitle1" fontWeight={700} gutterBottom>
                    Escaneie o QR Code no seu WhatsApp
                  </Typography>
                  <Typography variant="body2" color="text.secondary" sx={{ mb: 2.5 }}>
                    Abra o WhatsApp no celular → <strong>Aparelhos Conectados</strong> → <strong>Conectar um aparelho</strong>.
                  </Typography>
                  <Box
                    component="img"
                    src={`data:image/png;base64,${waState.qr_code_base64}`}
                    alt="QR Code de pareamento do WhatsApp"
                    sx={{
                      width: 240,
                      height: 240,
                      p: 1.5,
                      bgcolor: '#FFFFFF',
                      borderRadius: 2,
                      border: '1px solid #e2e8f0',
                      display: 'inline-block',
                    }}
                  />
                  <Stack direction="row" spacing={1} justifyContent="center" alignItems="center" sx={{ mt: 2 }}>
                    <CircularProgress size={16} />
                    <Typography variant="caption" color="text.secondary">
                      Aguardando leitura do QR Code...
                    </Typography>
                  </Stack>
                </Box>
              )}

              {/* Teste rápido de envio quando conectado */}
              {isConnected && (
                <Box
                  component="form"
                  onSubmit={handleSendTest}
                  sx={{ pt: 2.5, borderTop: '1px solid', borderColor: 'divider' }}
                >
                  <Typography variant="subtitle2" fontWeight={700} gutterBottom>
                    Enviar mensagem de teste
                  </Typography>
                  <Box
                    sx={{
                      display: 'grid',
                      gridTemplateColumns: { xs: '1fr', sm: '220px 1fr auto' },
                      gap: 1.5,
                      alignItems: 'center',
                      mt: 1,
                    }}
                  >
                    <TextField
                      size="small"
                      label="WhatsApp com DDD"
                      value={testPhone}
                      onChange={(e) => setTestPhone(formatWhatsApp(e.target.value))}
                      inputProps={{ maxLength: 15 }}
                      fullWidth
                    />
                    <TextField
                      size="small"
                      label="Mensagem"
                      value={testMessage}
                      onChange={(e) => setTestMessage(e.target.value)}
                      fullWidth
                    />
                    <Button
                      type="submit"
                      variant="contained"
                      disabled={sendingTest}
                      startIcon={sendingTest ? <CircularProgress size={16} color="inherit" /> : <SendOutlinedIcon />}
                    >
                      Enviar Teste
                    </Button>
                  </Box>
                </Box>
              )}
            </Stack>
          </Paper>

          {/* Histórico de Envios de Comprovantes */}
          <Paper variant="outlined" sx={{ borderRadius: 2, overflow: 'hidden' }}>
            <Box sx={{ p: 2.5, borderBottom: '1px solid', borderColor: 'divider' }}>
              <Typography variant="subtitle1" fontWeight={700}>
                Histórico de Envios de Comprovantes ({receipts.length})
              </Typography>
            </Box>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Bilhete</TableCell>
                    <TableCell>Sorteio</TableCell>
                    <TableCell>Participante</TableCell>
                    <TableCell>Status WhatsApp</TableCell>
                    <TableCell align="right">Ação</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {receipts.map((rc) => (
                    <TableRow key={rc.id} hover>
                      <TableCell>
                        <Typography variant="body2" fontWeight={700}>
                          #{rc.number}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <Typography variant="body2">{rc.raffle_title || rc.raffle_id}</Typography>
                      </TableCell>
                      <TableCell>
                        <Typography variant="body2" fontWeight={600}>
                          {rc.buyer_name || '—'}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {formatWhatsApp(rc.buyer_whatsapp || '')}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <ReceiptWhatsAppBadge status={rc.whatsapp_status} />
                      </TableCell>
                      <TableCell align="right">
                        <Button
                          size="small"
                          variant="outlined"
                          disabled={!isConnected || resendingId === rc.id}
                          startIcon={resendingId === rc.id ? <CircularProgress size={14} /> : <SendOutlinedIcon fontSize="small" />}
                          onClick={() => handleResend(rc.id)}
                        >
                          Reenviar
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                  {receipts.length === 0 && (
                    <TableRow>
                      <TableCell colSpan={5} align="center" sx={{ py: 4 }}>
                        <Typography variant="body2" color="text.secondary">
                          Nenhum comprovante emitido ainda.
                        </Typography>
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </TableContainer>
          </Paper>
        </Stack>
      )}
    </AdminLayout>
  );
}
