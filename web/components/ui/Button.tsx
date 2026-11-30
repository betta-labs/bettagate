import React from 'react';
import { Loader2 } from 'lucide-react';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
  loading?: boolean;
  icon?: React.ReactNode;
}

export function Button({ variant = 'primary', loading = false, icon, children, className = '', disabled, style, ...props }: ButtonProps) {
  const variantClassMap = {
    primary: 'btn-primary',
    secondary: 'btn-secondary',
    danger: 'btn-danger',
    ghost: 'btn-ghost',
  };

  return (
    <button
      className={`btn ${variantClassMap[variant]} ${className}`}
      disabled={disabled || loading}
      style={{ display: 'inline-flex', alignItems: 'center', justifyContent: 'center', gap: '0.45rem', opacity: disabled || loading ? 0.65 : 1, cursor: disabled || loading ? 'not-allowed' : 'pointer', ...style }}
      {...props}
    >
      {loading ? <Loader2 style={{ width: '15px', height: '15px', animation: 'spin 1s linear infinite' }} /> : icon}
      <span>{children}</span>
    </button>
  );
}
