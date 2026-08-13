import React from 'react';

interface MonoProps {
  children: React.ReactNode;
  className?: string;
  style?: React.CSSProperties;
}

export function Mono({ children, className = '', style = {} }: MonoProps) {
  return (
    <code className={`mono-value ${className}`} style={{ background: 'var(--surface-sunken)', padding: '0.1rem 0.35rem', borderRadius: 'var(--radius-sm)', border: '1px solid var(--border)', ...style }}>
      {children}
    </code>
  );
}
