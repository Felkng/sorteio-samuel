import { createTheme } from '@mui/material/styles';

export const BRAND_COLORS = {
  primary: '#75B880',
  secondary: '#FFD6D6',
  warning: '#E6DE06',
  danger: '#F71400',
  info: '#878CCF',
};

const HEADING_FONT = '"Plus Jakarta Sans", "Inter", -apple-system, BlinkMacSystemFont, sans-serif';
const BODY_FONT = '"Inter", -apple-system, BlinkMacSystemFont, "Roboto", sans-serif';

export function createAppTheme(mode = 'light') {
  const isDark = mode === 'dark';

  return createTheme({
    palette: {
      mode,
      primary: {
        main: BRAND_COLORS.primary,
        dark: '#579662',
        light: '#98cea1',
        contrastText: '#ffffff',
      },
      secondary: {
        main: BRAND_COLORS.secondary,
        contrastText: '#4a1f1f',
      },
      warning: {
        main: BRAND_COLORS.warning,
        contrastText: '#1f2937',
      },
      error: {
        main: BRAND_COLORS.danger,
        contrastText: '#ffffff',
      },
      info: {
        main: BRAND_COLORS.info,
        contrastText: '#ffffff',
      },
      text: isDark
        ? { primary: '#f3f4f6', secondary: '#9ca3af' }
        : { primary: '#111827', secondary: '#4b5563' },
      divider: isDark ? 'rgba(255, 255, 255, 0.09)' : 'rgba(17, 24, 39, 0.08)',
      background: isDark
        ? { default: '#0b0f0d', paper: '#131a16' }
        : { default: '#ffffff', paper: '#ffffff' },
    },
    typography: {
      fontFamily: BODY_FONT,
      h1: { fontFamily: HEADING_FONT, fontWeight: 800, letterSpacing: '-0.03em' },
      h2: { fontFamily: HEADING_FONT, fontWeight: 800, letterSpacing: '-0.025em' },
      h3: { fontFamily: HEADING_FONT, fontWeight: 700, letterSpacing: '-0.025em' },
      h4: { fontFamily: HEADING_FONT, fontWeight: 700, letterSpacing: '-0.02em' },
      h5: { fontFamily: HEADING_FONT, fontWeight: 700, letterSpacing: '-0.015em' },
      h6: { fontFamily: HEADING_FONT, fontWeight: 600, letterSpacing: '-0.01em' },
      body1: { lineHeight: 1.75 },
    },
    shape: {
      borderRadius: 4,
    },
    components: {
      MuiButton: {
        styleOverrides: {
          root: {
            borderRadius: 8,
            textTransform: 'none',
            fontWeight: 600,
            boxShadow: 'none',
            '&:hover': {
              boxShadow: 'none',
            },
          },
        },
      },
      MuiCard: {
        styleOverrides: {
          root: {
            borderRadius: 8,
            backgroundImage: 'none',
          },
        },
      },
      MuiPaper: {
        styleOverrides: {
          root: {
            backgroundImage: 'none',
          },
        },
      },
      MuiDialog: {
        styleOverrides: {
          paper: {
            borderRadius: 10,
          },
        },
      },
      MuiOutlinedInput: {
        styleOverrides: {
          root: {
            borderRadius: 8,
          },
        },
      },
      MuiChip: {
        styleOverrides: {
          root: {
            borderRadius: 6,
          },
        },
      },
    },
  });
}

const theme = createAppTheme('light');
export default theme;
