const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

async function request(path, options = {}) {
  const res = await fetch(`${API_BASE_URL}${path}`, options);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Erro na requisição (${res.status})`);
  }
  return data;
}

export function getLandingBlocks() {
  return request('/api/landing');
}

export function getRaffles() {
  return request('/api/raffles');
}

export function getRaffleById(id) {
  return request(`/api/raffles/${encodeURIComponent(id)}`);
}

export function getNumbers() {
  return request('/api/numbers');
}

export function createPixPayment({ number, email, whatsapp }) {
  return request('/api/payments/pix', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ number, email, whatsapp }),
  });
}

export function getPaymentStatus(paymentId) {
  return request(`/api/payments/${encodeURIComponent(paymentId)}`);
}
