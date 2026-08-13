import React from 'react';

interface CardProps {
  children: React.ReactNode;
  className?: string;
  style?: React.CSSProperties;
}

export function Card({ children, className = '', style = {} }: CardProps) {
  return (
    <div className={`panel ${className}`} style={{ padding: '1.25rem', ...style }}>
      {children}
    </div>
  );
}
