import React from 'react';

interface BadgeProps {
  variant?: 'active' | 'disabled' | 'warning' | 'error' | 'neutral';
  children: React.ReactNode;
  style?: React.CSSProperties;
}

export function Badge({ variant = 'neutral', children, style }: BadgeProps) {
  const classNameMap = {
    active: 'badge-active',
    disabled: 'badge-disabled',
    warning: 'badge-warning',
    error: 'badge-error',
    neutral: 'badge-neutral',
  };
  return (
    <span className={`badge ${classNameMap[variant] || ''}`} style={style}>
      {children}
    </span>
  );
}
