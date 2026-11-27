import { createTheme } from '@mui/material/styles';

export const BRAND_COLORS = {
  primary: '#75B880',
  secondary: '#FFD6D6',
  warning: '#E6DE06',
  danger: '#F71400',
  info: '#878CCF',
};

const theme = createTheme({
  palette: {
    primary: {
      main: BRAND_COLORS.primary,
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
    background: {
      default: '#fafbfa',
      paper: '#ffffff',
    },
  },
  typography: {
    fontFamily: 'Roboto, sans-serif',
    h3: { fontWeight: 700 },
    h4: { fontWeight: 700 },
    h5: { fontWeight: 700 },
    h6: { fontWeight: 600 },
  },
  shape: {
    borderRadius: 12,
  },
  components: {
    MuiButton: {
      styleOverrides: {
        root: {
          textTransform: 'none',
          fontWeight: 600,
        },
      },
    },
    MuiCard: {
      styleOverrides: {
        root: {
          borderRadius: 14,
        },
      },
    },
  },
});

export default theme;
