import React, { useEffect, useState } from 'react';
import {
  Box,
  Button,
  CircularProgress,
  Grid,
  Paper,
  Stack,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Typography,
} from '@mui/material';
import AttachMoneyIcon from '@mui/icons-material/AttachMoney';
import QrCode2Icon from '@mui/icons-material/QrCode2';
import StorefrontOutlinedIcon from '@mui/icons-material/StorefrontOutlined';
import PeopleOutlineIcon from '@mui/icons-material/PeopleOutline';
import ArrowForwardIcon from '@mui/icons-material/ArrowForward';
import { Link as RouterLink } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import StatusBadge from '../../components/common/StatusBadge';
import { getAdminDashboard } from '../../services/api';
import { useNotification } from '../../contexts/NotificationContext';

function formatBRL(value) {
  return `R$ ${Number(value || 0).toFixed(2).replace('.', ',')}`;
}

function StatCard({ label, value, helper, icon, accent = 'primary.main' }) {
  return (
    <Paper
      variant="outlined"
      sx={{
        p: 2.5,
        borderRadius: 3.5,
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
      }}
    >
      <Stack direction="row" justifyContent="space-between" alignItems="center" mb={1.5}>
        <Typography variant="caption" color="text.secondary" fontWeight={600}>
          {label}
        </Typography>
        <Box sx={{ color: accent, display: 'inline-flex' }}>{icon}</Box>
      </Stack>
      <Typography variant="h5" fontWeight={700}>
        {value}
      </Typography>
      {helper && (
        <Typography variant="caption" color="text.secondary" sx={{ mt: 0.75 }}>
          {helper}
        </Typography>
      )}
    </Paper>
  );
}

export default function AdminDashboardPage() {
  const { notifyError } = useNotification();
  const [dashboard, setDashboard] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    getAdminDashboard()
      .then((data) => {
        if (active) setDashboard(data);
      })
      .catch((err) => {
        if (active) notifyError(err.message || 'Erro ao carregar dashboard.');
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [notifyError]);

  return (
    <AdminLayout
      title="Dashboard Financeiro"
      subtitle="Acompanhe em tempo real a arrecadação online e física, cotas vendidas e desempenho de cada sorteio."
      action={
        <Button
          component={RouterLink}
          to="/admin/sorteios"
          variant="outlined"
          endIcon={<ArrowForwardIcon />}
          sx={{ borderRadius: 9999 }}
        >
          Gerenciar Sorteios
        </Button>
      }
    >
      {loading ? (
        <Box display="flex" justifyContent="center" py={8}>
          <CircularProgress />
        </Box>
      ) : dashboard ? (
        <Stack spacing={4}>
          <Grid container spacing={2.5}>
            <Grid item xs={12} sm={6} md={3}>
              <StatCard
                label="TOTAL ARRECADADO"
                value={formatBRL(dashboard.total_revenue)}
                helper={`${dashboard.total_tickets_paid} cotas pagas · ${dashboard.total_tickets_pending} pendentes`}
                icon={<AttachMoneyIcon />}
                accent="primary.main"
              />
            </Grid>
            <Grid item xs={12} sm={6} md={3}>
              <StatCard
                label="VENDAS PIX ONLINE"
                value={formatBRL(dashboard.online_revenue)}
                helper="Confirmadas via checkout automático"
                icon={<QrCode2Icon />}
                accent="info.main"
              />
            </Grid>
            <Grid item xs={12} sm={6} md={3}>
              <StatCard
                label="VENDAS FÍSICAS"
                value={formatBRL(dashboard.physical_revenue)}
                helper="Baixa manual pelo administrador"
                icon={<StorefrontOutlinedIcon />}
                accent="warning.main"
              />
            </Grid>
            <Grid item xs={12} sm={6} md={3}>
              <StatCard
                label="PARTICIPANTES"
                value={String(dashboard.total_users || 0)}
                helper={`${dashboard.active_raffles} ativos · ${dashboard.finished_raffles} encerrados`}
                icon={<PeopleOutlineIcon />}
                accent="primary.main"
              />
            </Grid>
          </Grid>

          <Paper variant="outlined" sx={{ borderRadius: 3.5, overflow: 'hidden' }}>
            <Box sx={{ p: 2.5, borderBottom: '1px solid', borderColor: 'divider' }}>
              <Typography variant="subtitle1" fontWeight={700}>
                Desempenho por Sorteio
              </Typography>
            </Box>
            <TableContainer>
              <Table size="small">
                <TableHead>
                  <TableRow>
                    <TableCell>Sorteio</TableCell>
                    <TableCell>Status</TableCell>
                    <TableCell align="right">Pagas</TableCell>
                    <TableCell align="right">PIX Online</TableCell>
                    <TableCell align="right">Venda Física</TableCell>
                    <TableCell align="right">Total</TableCell>
                    <TableCell align="right">Ação</TableCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {(dashboard.raffles || []).map((item) => (
                    <TableRow key={item.raffle.id} hover>
                      <TableCell>
                        <Typography variant="body2" fontWeight={600}>
                          {item.raffle.title}
                        </Typography>
                        <Typography variant="caption" color="text.secondary">
                          {item.raffle.range_mode === 'unlimited' ? 'Ilimitado' : `Faixa ${item.raffle.range_start}–${item.raffle.range_end}`}
                        </Typography>
                      </TableCell>
                      <TableCell>
                        <StatusBadge status={item.raffle.status} />
                      </TableCell>
                      <TableCell align="right">{item.paid_count}</TableCell>
                      <TableCell align="right">{formatBRL(item.online_revenue)}</TableCell>
                      <TableCell align="right">{formatBRL(item.physical_revenue)}</TableCell>
                      <TableCell align="right">
                        <Typography variant="body2" fontWeight={700} color="primary.main">
                          {formatBRL(item.total_revenue)}
                        </Typography>
                      </TableCell>
                      <TableCell align="right">
                        <Button
                          component={RouterLink}
                          to={`/admin/sorteios/${item.raffle.id}`}
                          size="small"
                          sx={{ borderRadius: 9999 }}
                        >
                          Gerenciar
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))}
                  {(!dashboard.raffles || dashboard.raffles.length === 0) && (
                    <TableRow>
                      <TableCell colSpan={7} align="center" sx={{ py: 4 }}>
                        <Typography variant="body2" color="text.secondary">
                          Nenhum sorteio cadastrado ainda.
                        </Typography>
                      </TableCell>
                    </TableRow>
                  )}
                </TableBody>
              </Table>
            </TableContainer>
          </Paper>
        </Stack>
      ) : null}
    </AdminLayout>
  );
}
