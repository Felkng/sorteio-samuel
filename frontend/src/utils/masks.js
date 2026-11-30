export function onlyDigits(value = '') {
  return String(value).replace(/\D/g, '');
}

/**
 * Formata CPF com até 11 dígitos: 000.000.000-00
 */
export function formatCPF(value = '') {
  const digits = onlyDigits(value).slice(0, 11);
  if (digits.length <= 3) return digits;
  if (digits.length <= 6) return `${digits.slice(0, 3)}.${digits.slice(3)}`;
  if (digits.length <= 9) return `${digits.slice(0, 3)}.${digits.slice(3, 6)}.${digits.slice(6)}`;
  return `${digits.slice(0, 3)}.${digits.slice(3, 6)}.${digits.slice(6, 9)}-${digits.slice(9)}`;
}

/**
 * Formata WhatsApp com DDD entre parênteses e até 9 dígitos:
 * - 11 dígitos: (00) 90000-0000
 * - 10 dígitos: (00) 0000-0000
 */
export function formatWhatsApp(value = '') {
  const digits = onlyDigits(value).slice(0, 11);
  if (digits.length === 0) return '';
  if (digits.length <= 2) return `(${digits}`;
  const ddd = digits.slice(0, 2);
  const num = digits.slice(2);
  if (num.length <= 4) return `(${ddd}) ${num}`;
  if (num.length <= 8) return `(${ddd}) ${num.slice(0, 4)}-${num.slice(4)}`;
  return `(${ddd}) ${num.slice(0, 5)}-${num.slice(5)}`;
}

/**
 * Detecta se o identificador de login aparenta ser CPF (apenas dígitos e pontuação de CPF).
 */
export function isCPFInput(value = '') {
  const trimmed = String(value).trim();
  if (!trimmed) return false;
  return /^[0-9.\-\s]+$/.test(trimmed);
}

/**
 * Máscara inteligente para o campo "E-mail ou CPF" do login:
 * aplica máscara de CPF enquanto o usuário digita apenas números/pontuação de CPF;
 * ao digitar letras ou '@', preserva como e-mail livre.
 */
export function formatLoginIdentifier(value = '') {
  if (!value) return '';
  if (isCPFInput(value)) {
    return formatCPF(value);
  }
  return value.replace(/\s/g, '');
}

export function isValidEmail(value = '') {
  const trimmed = String(value).trim();
  if (!trimmed.includes('@')) return false;
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmed);
}

export function isCompleteCPF(value = '') {
  return onlyDigits(value).length === 11;
}

export function isValidWhatsApp(value = '') {
  const len = onlyDigits(value).length;
  return len === 10 || len === 11;
}
