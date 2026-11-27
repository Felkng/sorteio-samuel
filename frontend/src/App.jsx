import React from 'react';
import { Navigate, Route, Routes } from 'react-router-dom';
import PublicLayout from './components/layout/PublicLayout';
import LandingPage from './pages/public/LandingPage';
import RafflesListPage from './pages/public/RafflesListPage';
import RaffleDetailPage from './pages/public/RaffleDetailPage';

export default function App() {
  return (
    <PublicLayout>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/sorteios" element={<RafflesListPage />} />
        <Route path="/sorteios/:id" element={<RaffleDetailPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </PublicLayout>
  );
}
