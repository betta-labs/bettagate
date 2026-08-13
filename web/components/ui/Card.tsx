import React from 'react';

interface CardProps {
  children: React.ReactNode;
  className?: string;
  style?: React.CSSProperties;
}

export function Card({ children, className = '', style = {} }: CardProps) {
  return (
    <div className={`card glass ${className}`} style={{ padding: '1.25rem', borderRadius: '12px', border: '1px solid var(--border)', ...style }}>
      {children}
    </div>
  );
}
