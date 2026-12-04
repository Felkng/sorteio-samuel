import React from 'react';
import { Box, Stack, SvgIcon, Typography } from '@mui/material';
import { Link as RouterLink } from 'react-router-dom';

export function DoveIcon(props) {
  return (
    <SvgIcon viewBox="0 0 24 24" {...props}>
      <path d="M21.8 8.7c-.6-.2-1.3-.3-1.9-.2-.5-1.2-1.7-2-3.1-2-1.3 0-2.4.7-3 1.8-.9-1.7-2.6-3.1-4.8-3.8-.5-.2-1 .3-.8.8.7 2.2 1.8 4.1 3.3 5.5-2.3-.3-4.6-1.1-6.7-2.4-.5-.3-1.1.2-.8.7 1.3 2.5 3.4 4.5 6 5.6-1.8.8-3.8 1.2-5.9 1.2-.6 0-.8.8-.3 1.1 2.2 1.3 4.8 1.9 7.5 1.8 4.9-.2 8.9-3.9 9.5-8.7.4-.2.8-.5 1.1-.9.2-.3.1-.7-.1-.5z" />
    </SvgIcon>
  );
}

export default function BrandLogo() {
  return (
    <Stack
      component={RouterLink}
      to="/"
      direction="row"
      alignItems="center"
      spacing={1.1}
      aria-label="Ajude Samuel"
      sx={{
        textDecoration: 'none',
        color: 'text.primary',
        flexShrink: 0,
        transition: 'opacity 0.2s ease',
        '&:hover': {
          opacity: 0.88,
        },
      }}
    >
      <DoveIcon
        data-testid="brand-dove-icon"
        sx={{
          fontSize: 28,
          color: 'primary.main',
          flexShrink: 0,
        }}
      />
      <Box sx={{ display: 'flex', flexDirection: 'column', justifyContent: 'center' }}>
        <Typography
          component="span"
          sx={{
            fontSize: '0.62rem',
            fontWeight: 700,
            letterSpacing: '0.16em',
            textTransform: 'uppercase',
            color: 'primary.main',
            lineHeight: 1,
            mb: '1px',
          }}
        >
          Ajude
        </Typography>
        <Typography
          variant="h6"
          component="span"
          fontWeight={700}
          letterSpacing="-0.02em"
          sx={{ lineHeight: 1.05 }}
        >
          Samuel
        </Typography>
      </Box>
    </Stack>
  );
}
