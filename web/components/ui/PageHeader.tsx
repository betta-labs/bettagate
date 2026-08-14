import React from 'react';

interface PageHeaderProps {
  title: React.ReactNode;
  subtitle?: React.ReactNode;
  badge?: string;
  meta?: string; // breadcrumb-style micro-label
  action?: React.ReactNode;
}

/**
 * PageHeader — Paper & Ink spec: meta eyebrow + title + one-line description
 * + right-aligned actions. Content area is max-w-6xl, px-6.
 */
export function PageHeader({ title, subtitle, badge, meta, action }: PageHeaderProps) {
  return (
    <div className="flex items-start justify-between gap-4 mb-5">
      <div className="min-w-0">
        {meta && <div className="eyebrow mb-1.5">{meta}</div>}
        <div className="flex items-center gap-2.5">
          <h1
            className="text-[1.5rem] font-bold leading-tight tracking-tight"
            style={{ fontFamily: 'var(--font-display)', color: 'var(--foreground)' }}
          >
            {title}
          </h1>
          {badge && <span className="badge badge-active">{badge}</span>}
        </div>
        {subtitle && (
          <p className="text-[0.85rem] mt-1.5 leading-snug" style={{ color: 'var(--muted-foreground)' }}>
            {subtitle}
          </p>
        )}
      </div>
      {action && <div className="flex items-center gap-2 flex-shrink-0">{action}</div>}
    </div>
  );
}
