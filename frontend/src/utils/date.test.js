import { describe, expect, it } from 'vitest';
import { formatBrasiliaDate, formatBrasiliaDateTime } from './date';

describe('date utils (Horário de Brasília / UTC-3)', () => {
  it('converte timestamp ISO UTC para Horário de Brasília (UTC-3)', () => {
    const formatted = formatBrasiliaDateTime('2026-12-04T19:30:00Z');
    expect(formatted).toContain('04/12/2026');
    expect(formatted).toContain('16:30');
  });

  it('converte timestamp SQLite sem sufixo de fuso tratando-o como UTC', () => {
    const formatted = formatBrasiliaDateTime('2026-12-04 19:30:00');
    expect(formatted).toContain('04/12/2026');
    expect(formatted).toContain('16:30');
  });

  it('respeita a virada de dia entre UTC e UTC-3 na data e hora', () => {
    const dt = formatBrasiliaDateTime('2026-12-05T01:15:00Z');
    expect(dt).toContain('04/12/2026');
    expect(dt).toContain('22:15');

    const dateOnly = formatBrasiliaDate('2026-12-05T01:15:00Z');
    expect(dateOnly).toContain('04');
    expect(dateOnly).toContain('2026');
  });

  it('retorna fallback quando valor está vazio ou inválido', () => {
    expect(formatBrasiliaDateTime('')).toBe('—');
    expect(formatBrasiliaDateTime(null)).toBe('—');
    expect(formatBrasiliaDate('')).toBe('');
  });
});
