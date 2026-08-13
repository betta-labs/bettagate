import React from 'react';

interface PanelProps {
  title?: React.ReactNode;
  subtitle?: React.ReactNode;
  actions?: React.ReactNode;
  children: React.ReactNode;
  className?: string;
  bodyClassName?: string;
  style?: React.CSSProperties;
}

export function Panel({ title, subtitle, actions, children, className = '', bodyClassName = '', style = {} }: PanelProps) {
  return (
    <div className={`panel ${className}`} style={{ padding: '1rem 1.25rem', ...style }}>
      {(title || subtitle || actions) && (
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.85rem', borderBottom: title && children ? '1px solid var(--border)' : 'none', paddingBottom: title && children ? '0.65rem' : '0' }}>
          <div>
            {title && <h3 style={{ fontSize: '0.95rem', fontWeight: 600, fontFamily: 'var(--font-display)', color: 'var(--foreground)' }}>{title}</h3>}
            {subtitle && <p style={{ fontSize: '0.78rem', color: 'var(--muted-foreground)', marginTop: '0.15rem' }}>{subtitle}</p>}
          </div>
          {actions && <div>{actions}</div>}
        </div>
      )}
      <div className={bodyClassName}>{children}</div>
    </div>
  );
}
