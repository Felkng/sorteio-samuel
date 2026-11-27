import { describe, expect, it } from 'vitest';
import theme, { BRAND_COLORS, createAppTheme } from './theme';

describe('Design System MUI — Paleta de Cores Oficial e Modo Escuro', () => {
  it('deve configurar exatamente as cores oficiais da marca', () => {
    expect(BRAND_COLORS.primary).toBe('#75B880');
    expect(BRAND_COLORS.secondary).toBe('#FFD6D6');
    expect(BRAND_COLORS.warning).toBe('#E6DE06');
    expect(BRAND_COLORS.danger).toBe('#F71400');
    expect(BRAND_COLORS.info).toBe('#878CCF');

    expect(theme.palette.primary.main).toBe('#75B880');
    expect(theme.palette.secondary.main).toBe('#FFD6D6');
    expect(theme.palette.warning.main).toBe('#E6DE06');
    expect(theme.palette.error.main).toBe('#F71400');
    expect(theme.palette.info.main).toBe('#878CCF');
  });

  it('deve suportar criação de tema escuro mantendo a paleta oficial', () => {
    const darkTheme = createAppTheme('dark');
    expect(darkTheme.palette.mode).toBe('dark');
    expect(darkTheme.palette.primary.main).toBe('#75B880');
    expect(darkTheme.palette.background.default).toBe('#0b0f0d');
  });
});
