'use client';

import React from 'react';

/**
 * BettaGate "Paper & Ink" primitives.
 * Internal reference: ../../DESIGN-SYSTEM.md
 *
 * Design rules enforced here:
 * - Flat surfaces, hairline borders, 6px radii. No shadows, no gradients.
 * - One accent (ink-blue) only for interactive affordances.
 * - Status color is functional, never decorative.
 * - Tabular numerals on all metrics.
 */

type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info';

const toneFg: Record<Tone, string> = {
  neutral: 'var(--foreground)',
  success: 'var(--success)',
  warning: 'var(--warning)',
  danger: 'var(--danger)',
  info: 'var(--accent)',
};

// ─── Panel: the single container primitive ───────────────────
interface PanelProps {
  title?: React.ReactNode;
  subtitle?: React.ReactNode;
  actions?: React.ReactNode;
  bodyClassName?: string;
  bodyStyle?: React.CSSProperties;
  className?: string;
  style?: React.CSSProperties;
  children: React.ReactNode;
}

export function Panel({ title, subtitle, actions, bodyClassName = '', bodyStyle, className = '', style, children }: PanelProps) {
  const hasHeader = title || subtitle || actions;
  return (
    <section className={`panel ${className}`} style={style}>
      {hasHeader && (
        <header
          className="flex items-start justify-between gap-3 px-5 py-3.5 border-b border-[var(--border)]"
        >
          <div className="min-w-0">
            {title && (
              <h2 className="text-[0.92rem] font-semibold leading-tight" style={{ fontFamily: 'var(--font-display)', color: 'var(--foreground)' }}>
                {title}
              </h2>
            )}
            {subtitle && (
              <p className="text-[0.78rem] mt-0.5" style={{ color: 'var(--muted-foreground)' }}>
                {subtitle}
              </p>
            )}
          </div>
          {actions && <div className="flex items-center gap-2 flex-shrink-0">{actions}</div>}
        </header>
      )}
      <div className={bodyClassName} style={{ padding: '1rem 1.25rem', ...bodyStyle }}>
        {children}
      </div>
    </section>
  );
}

// ─── Metric: label + value + unit + footnote ──────────────────
interface MetricProps {
  label: string;
  value: React.ReactNode;
  unit?: string;
  footnote?: React.ReactNode;
  tone?: Tone;
}

export function Metric({ label, value, unit, footnote, tone = 'neutral' }: MetricProps) {
  return (
    <div className="flex flex-col">
      <span className="eyebrow">{label}</span>
      <div className="flex items-baseline gap-1 mt-1">
        <span
          className="metric"
          style={{ color: tone === 'neutral' ? 'var(--foreground)' : toneFg[tone] }}
        >
          {value}
        </span>
        {unit && (
          <span className="text-[0.8rem]" style={{ color: 'var(--muted-foreground)' }}>
            {unit}
          </span>
        )}
      </div>
      {footnote && (
        <span className="text-[0.72rem] mt-1" style={{ color: 'var(--muted-foreground)' }}>
          {footnote}
        </span>
      )}
    </div>
  );
}

// ─── StatusPill: functional status badge ──────────────────────
interface StatusPillProps {
  tone?: Tone;
  dot?: boolean;
  children: React.ReactNode;
}

export function StatusPill({ tone = 'neutral', dot = false, children }: StatusPillProps) {
  const bgMap: Record<Tone, string> = {
    neutral: 'var(--muted)',
    success: 'var(--success-surface)',
    warning: 'var(--warning-surface)',
    danger: 'var(--danger-surface)',
    info: 'var(--info-surface)',
  };
  const borderMap: Record<Tone, string> = {
    neutral: 'var(--border)',
    success: 'oklch(0.475 0.104 155 / 0.25)',
    warning: 'oklch(0.53 0.115 70 / 0.25)',
    danger: 'oklch(0.505 0.166 25 / 0.25)',
    info: 'oklch(0.47 0.115 255 / 0.25)',
  };
  return (
    <span
      className="badge"
      style={{
        background: bgMap[tone],
        color: tone === 'neutral' ? 'var(--muted-foreground)' : toneFg[tone],
        borderColor: borderMap[tone],
      }}
    >
      {dot && (
        <span
          style={{
            width: 6, height: 6, borderRadius: '50%',
            background: tone === 'neutral' ? 'var(--muted-foreground)' : toneFg[tone],
          }}
        />
      )}
      {children}
    </span>
  );
}

// ─── Mono: inline monospace value ────────────────────────────
interface MonoProps {
  children: React.ReactNode;
  className?: string;
}

export function Mono({ children, className = '' }: MonoProps) {
  return <code className={`mono-value ${className}`} style={{ color: 'var(--foreground)' }}>{children}</code>;
}

export type { Tone };
