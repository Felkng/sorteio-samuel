const API_BASE_URL = (import.meta.env.VITE_API_URL || '').replace(/\/$/, '');
const TOKEN_STORAGE_KEY = 'sorteio_samuel_token';

export function getStoredToken() {
  if (typeof window === 'undefined') return '';
  try {
    return window.localStorage.getItem(TOKEN_STORAGE_KEY) || '';
  } catch {
    return '';
  }
}

export function setStoredToken(token) {
  if (typeof window === 'undefined') return;
  try {
    if (token) {
      window.localStorage.setItem(TOKEN_STORAGE_KEY, token);
    } else {
      window.localStorage.removeItem(TOKEN_STORAGE_KEY);
    }
  } catch {
    // ignore storage errors
  }
}

function extractErrorMessage(data, status) {
  if (data && typeof data === 'object') {
    const rawError = typeof data.error === 'string' ? data.error.trim() : '';
    const rawMessage = typeof data.message === 'string' ? data.message.trim() : '';
    const isGenericCode = /^(bad_request|internal_server_error|unauthorized|forbidden|not_found)$/i.test(rawError);

    if (rawError && !isGenericCode) {
      return rawError;
    }

    const causeText = Array.isArray(data.cause)
      ? data.cause
          .map((c) => {
            if (!c || typeof c !== 'object') return '';
            const code = c.code !== undefined && c.code !== null ? `[${c.code}]` : '';
            const desc = c.description ? String(c.description).trim() : '';
            return [code, desc].filter(Boolean).join(' ');
          })
          .filter(Boolean)
          .join('; ')
      : '';

    if (rawMessage && causeText) {
      return `${rawMessage} (${causeText})`;
    }
    if (rawMessage) {
      return rawMessage;
    }
    if (causeText) {
      return causeText;
    }
    if (rawError) {
      return rawError;
    }
  }
  return `Erro na requisição (${status})`;
}

async function request(path, options = {}) {
  const token = getStoredToken();
  const headers = {
    ...(options.headers || {}),
  };
  if (token && !headers.Authorization) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(extractErrorMessage(data, res.status));
  }
  return data;
}

// Fase 1 — Landing & Sorteios
export function getLandingBlocks() {
  return request('/api/landing');
}

export function getRaffles() {
  return request('/api/raffles');
}

export function getRaffleById(id) {
  return request(`/api/raffles/${encodeURIComponent(id)}`);
}

// Fase 2 — Autenticação & Perfil
export function registerUser({ name, cpf, whatsapp, email, password }) {
  return request('/api/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, cpf, whatsapp, email, password }),
  });
}

export function loginUser({ identifier, password }) {
  return request('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ identifier, password }),
  });
}

export function getMe() {
  return request('/api/me');
}

export function updateProfile({ name, email, whatsapp }) {
  return request('/api/me', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, email, whatsapp }),
  });
}

export function updatePassword({ current_password, new_password }) {
  return request('/api/me/password', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ current_password, new_password }),
  });
}

// Números e PIX (autenticado)
export function getNumbers() {
  return request('/api/numbers');
}

export function createPixPayment({ number }) {
  return request('/api/payments/pix', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ number }),
  });
}

export function getPaymentStatus(paymentId) {
  return request(`/api/payments/${encodeURIComponent(paymentId)}`);
}

// Fase 3 — Pedidos Multi-Números, Alocação Ilimitada, Comprovantes e Validação Admin
export function getRaffleTickets(raffleId) {
  return request(`/api/raffles/${encodeURIComponent(raffleId)}/tickets`);
}

export function createRaffleOrder(raffleId, payload) {
  return request(`/api/raffles/${encodeURIComponent(raffleId)}/orders`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function getOrderStatus(orderId) {
  return request(`/api/orders/${encodeURIComponent(orderId)}/status`);
}

export function validateAdminReceipt(hash) {
  return request(`/api/admin/receipts/validate/${encodeURIComponent(hash)}`);
}

// Fase 4 — Painel Admin: Dashboard, Sorteios, Venda Física e Apuração
export function getAdminDashboard() {
  return request('/api/admin/dashboard');
}

export function getAdminRaffles() {
  return request('/api/admin/raffles');
}

export function createAdminRaffle(payload) {
  return request('/api/admin/raffles', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function updateAdminRaffle(id, payload) {
  return request(`/api/admin/raffles/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function getAdminRaffleParticipants(id) {
  return request(`/api/admin/raffles/${encodeURIComponent(id)}/participants`);
}

export function createAdminPhysicalSale(id, payload) {
  return request(`/api/admin/raffles/${encodeURIComponent(id)}/physical-sale`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function closeAdminRaffle(id) {
  return request(`/api/admin/raffles/${encodeURIComponent(id)}/close`, {
    method: 'POST',
  });
}

export function deleteAdminRaffle(id) {
  return request(`/api/admin/raffles/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });
}

export function drawAdminRaffle(id, payload) {
  return request(`/api/admin/raffles/${encodeURIComponent(id)}/draw`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function getAdminUsers(query = '') {
  const qs = query ? `?q=${encodeURIComponent(query)}` : '';
  return request(`/api/admin/users${qs}`);
}

export function updateAdminUser(id, payload) {
  return request(`/api/admin/users/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function uploadAdminMedia(file) {
  const formData = new FormData();
  formData.append('file', file);
  return request('/api/admin/uploads', {
    method: 'POST',
    body: formData,
  });
}

// Fase 5 — CMS da Landing Page (História do Samuel)
export function getAdminLandingBlocks() {
  return request('/api/admin/landing');
}

export function createAdminLandingBlock(payload) {
  return request('/api/admin/landing', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function updateAdminLandingBlock(id, payload) {
  return request(`/api/admin/landing/${encodeURIComponent(id)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
}

export function deleteAdminLandingBlock(id) {
  return request(`/api/admin/landing/${encodeURIComponent(id)}`, {
    method: 'DELETE',
  });
}

export function reorderAdminLandingBlocks(ids) {
  return request('/api/admin/landing/reorder', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ ids }),
  });
}

// Fase 6 — Automação WhatsApp (whatsmeow)
export function getAdminWhatsAppStatus() {
  return request('/api/admin/whatsapp/status');
}

export function connectAdminWhatsApp() {
  return request('/api/admin/whatsapp/connect', {
    method: 'POST',
  });
}

export function disconnectAdminWhatsApp() {
  return request('/api/admin/whatsapp/disconnect', {
    method: 'POST',
  });
}

export function resendAdminReceiptWhatsApp(receiptId) {
  return request(`/api/admin/whatsapp/resend/${encodeURIComponent(receiptId)}`, {
    method: 'POST',
  });
}

export function sendAdminWhatsAppTest({ phone, message }) {
  return request('/api/admin/whatsapp/test', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ phone, message }),
  });
}
