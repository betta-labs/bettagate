import React from 'react';

/**
 * Card — now a thin alias over the Paper & Ink "panel" primitive.
 * Kept for backwards compatibility with existing pages; new pages should
 * prefer components/gateway/Panel directly.
 */
interface CardProps {
  children: React.ReactNode;
  className?: string;
  style?: React.CSSProperties;
}

export function Card({ children, className = '', style = {} }: CardProps) {
  return (
    <div
      className={`panel ${className}`}
      style={{ padding: '1.25rem', ...style }}
    >
      {children}
    </div>
  );
}
