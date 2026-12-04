export const BRASILIA_TIMEZONE = 'America/Sao_Paulo';

/**
 * Converte valores de data/hora vindos da API (RFC3339/ISO ou formato SQLite sem sufixo de fuso)
 * para um objeto Date em UTC antes de formatar no Horário de Brasília (UTC-3).
 */
export function parseUTCDate(value) {
  if (!value) return null;
  if (value instanceof Date) {
    return Number.isNaN(value.getTime()) ? null : value;
  }

  let normalized = String(value).trim();
  if (!normalized) return null;

  // SQLite pode retornar "YYYY-MM-DD HH:MM:SS" sem sufixo de timezone (sempre UTC no banco)
  if (/^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(:\d{2}(\.\d+)?)?$/.test(normalized)) {
    normalized = `${normalized.replace(' ', 'T')}Z`;
  }

  const parsed = new Date(normalized);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
}

/**
 * Formata data e hora sempre no Horário de Brasília (UTC-3), ex: "04/12/2026, 16:30".
 */
export function formatBrasiliaDateTime(value, fallback = '—') {
  const date = parseUTCDate(value);
  if (!date) return fallback;
  try {
    return date.toLocaleString('pt-BR', {
      timeZone: BRASILIA_TIMEZONE,
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch {
    return String(value);
  }
}

/**
 * Formata apenas a data (curta) sempre no Horário de Brasília (UTC-3), ex: "04 de dez. de 2026".
 */
export function formatBrasiliaDate(value, fallback = '') {
  const date = parseUTCDate(value);
  if (!date) return fallback;
  try {
    return date.toLocaleDateString('pt-BR', {
      timeZone: BRASILIA_TIMEZONE,
      day: '2-digit',
      month: 'short',
      year: 'numeric',
    });
  } catch {
    return fallback;
  }
}
