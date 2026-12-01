/**
 * Copia texto para a área de transferência funcionando em HTTPS/localhost
 * (Clipboard API) e em HTTP na rede local, inclusive dentro de modais (MUI Dialog FocusTrap).
 */
export async function copyTextToClipboard(text) {
  const value = String(text ?? '');
  if (!value) return false;

  if (
    typeof navigator !== 'undefined' &&
    navigator.clipboard &&
    typeof navigator.clipboard.writeText === 'function'
  ) {
    try {
      await navigator.clipboard.writeText(value);
      return true;
    } catch {
      // Continua para o fallback
    }
  }

  if (typeof document === 'undefined') return false;

  try {
    // Anexa dentro do Dialog ativo (se houver) para não ser bloqueado pelo FocusTrap do MUI
    const activeEl = document.activeElement;
    const container =
      (activeEl && typeof activeEl.closest === 'function' && activeEl.closest('[role="dialog"]')) ||
      document.body;

    const textarea = document.createElement('textarea');
    textarea.value = value;
    textarea.setAttribute('aria-hidden', 'true');
    textarea.style.position = 'fixed';
    textarea.style.top = '0';
    textarea.style.left = '0';
    textarea.style.width = '2em';
    textarea.style.height = '2em';
    textarea.style.padding = '0';
    textarea.style.border = 'none';
    textarea.style.outline = 'none';
    textarea.style.boxShadow = 'none';
    textarea.style.background = 'transparent';
    textarea.style.opacity = '0.01';
    textarea.style.fontSize = '16px'; // Evita zoom automático no iOS Safari

    container.appendChild(textarea);

    textarea.focus({ preventScroll: true });
    textarea.select();
    textarea.setSelectionRange(0, value.length);

    const ok = document.execCommand('copy');
    container.removeChild(textarea);
    return Boolean(ok);
  } catch {
    return false;
  }
}
