import React from 'react';
import { Navigate, Route, Routes } from 'react-router-dom';
import PublicLayout from './components/layout/PublicLayout';
import LandingPage from './pages/public/LandingPage';
import RafflesListPage from './pages/public/RafflesListPage';
import RaffleDetailPage from './pages/public/RaffleDetailPage';
import LoginPage from './pages/auth/LoginPage';
import RegisterPage from './pages/auth/RegisterPage';
import ProfilePage from './pages/user/ProfilePage';
import AdminDashboardPage from './pages/admin/AdminDashboardPage';
import AdminRafflesPage from './pages/admin/AdminRafflesPage';
import AdminRaffleManagePage from './pages/admin/AdminRaffleManagePage';
import AdminUsersPage from './pages/admin/AdminUsersPage';
import AdminLandingPage from './pages/admin/AdminLandingPage';
import AdminWhatsAppPage from './pages/admin/AdminWhatsAppPage';
import AdminReceiptValidatorPage from './pages/admin/AdminReceiptValidatorPage';

export default function App() {
  return (
    <PublicLayout>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/sorteios" element={<RafflesListPage />} />
        <Route path="/sorteios/:id" element={<RaffleDetailPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/cadastro" element={<RegisterPage />} />
        <Route path="/perfil" element={<ProfilePage />} />
        <Route path="/admin" element={<AdminDashboardPage />} />
        <Route path="/admin/sorteios" element={<AdminRafflesPage />} />
        <Route path="/admin/sorteios/:id" element={<AdminRaffleManagePage />} />
        <Route path="/admin/usuarios" element={<AdminUsersPage />} />
        <Route path="/admin/landing" element={<AdminLandingPage />} />
        <Route path="/admin/whatsapp" element={<AdminWhatsAppPage />} />
        <Route path="/admin/validar" element={<AdminReceiptValidatorPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </PublicLayout>
  );
}
