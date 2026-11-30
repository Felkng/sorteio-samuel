import { describe, expect, it } from 'vitest';
import {
  formatCPF,
  formatLoginIdentifier,
  formatWhatsApp,
  isCompleteCPF,
  isValidEmail,
  isValidWhatsApp,
} from './masks';

describe('Utilitários de Máscara e Validação (CPF, WhatsApp, E-mail)', () => {
  it('formata CPF corretamente em trincas e limita a 11 dígitos', () => {
    expect(formatCPF('529')).toBe('529');
    expect(formatCPF('529982')).toBe('529.982');
    expect(formatCPF('529982247')).toBe('529.982.247');
    expect(formatCPF('52998224725')).toBe('529.982.247-25');
    expect(formatCPF('529982247259999')).toBe('529.982.247-25');
    expect(isCompleteCPF('529.982.247-25')).toBe(true);
    expect(isCompleteCPF('529.982.247-2')).toBe(false);
  });

  it('formata WhatsApp com DDD entre parênteses e até 9 dígitos', () => {
    expect(formatWhatsApp('11')).toBe('(11');
    expect(formatWhatsApp('119999')).toBe('(11) 9999');
    expect(formatWhatsApp('1133334444')).toBe('(11) 3333-4444');
    expect(formatWhatsApp('11999998888')).toBe('(11) 99999-8888');
    expect(formatWhatsApp('11999998888999')).toBe('(11) 99999-8888');
    expect(isValidWhatsApp('(11) 99999-8888')).toBe(true);
    expect(isValidWhatsApp('(11) 3333-4444')).toBe(true);
    expect(isValidWhatsApp('(11) 9999')).toBe(false);
  });

  it('aplica máscara de CPF no login para dígitos e preserva texto para e-mail', () => {
    expect(formatLoginIdentifier('52998224725')).toBe('529.982.247-25');
    expect(formatLoginIdentifier('usuario@exemplo.com')).toBe('usuario@exemplo.com');
  });

  it('valida presença de @ e formato básico de e-mail', () => {
    expect(isValidEmail('samuel@exemplo.com')).toBe(true);
    expect(isValidEmail('samuelexemplo.com')).toBe(false);
    expect(isValidEmail('samuel@')).toBe(false);
    expect(isValidEmail('@exemplo.com')).toBe(false);
  });
});
