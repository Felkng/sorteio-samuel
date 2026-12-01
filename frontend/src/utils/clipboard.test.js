import { describe, expect, it, vi } from 'vitest';
import { copyTextToClipboard } from './clipboard';

describe('copyTextToClipboard', () => {
  it('usa navigator.clipboard.writeText quando disponível', async () => {
    const writeText = vi.fn().mockResolvedValueOnce(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    });

    const ok = await copyTextToClipboard('CODIGO123');
    expect(ok).toBe(true);
    expect(writeText).toHaveBeenCalledWith('CODIGO123');
  });

  it('usa fallback via execCommand quando navigator.clipboard não está disponível (HTTP na rede local)', async () => {
    Object.defineProperty(navigator, 'clipboard', {
      value: undefined,
      configurable: true,
    });
    document.execCommand = vi.fn().mockReturnValueOnce(true);

    const ok = await copyTextToClipboard('PIX_FALLBACK_123');
    expect(ok).toBe(true);
    expect(document.execCommand).toHaveBeenCalledWith('copy');
  });
});
