'use client';

import React from 'react';
import { Panel } from './primitives';

/**
 * BettaGate "Paper & Ink" composite patterns.
 * Internal reference: ../../DESIGN-SYSTEM.md
 */

// ─── DataTable: declarative dense table ──────────────────────
export interface Column<T> {
  key: string;
  header: React.ReactNode;
  align?: 'left' | 'right' | 'center';
  mono?: boolean;
  width?: string | number;
  render?: (row: T, index: number) => React.ReactNode;
}

interface DataTableProps<T> {
  columns: Column<T>[];
  data: T[];
  rowKey: (row: T, index: number) => string;
  emptyText?: string;
  onRowClick?: (row: T) => void;
}

export function DataTable<T>({ columns, data, rowKey, emptyText = 'No data', onRowClick }: DataTableProps<T>) {
  const alignStyle = (a?: string): React.CSSProperties => ({
    textAlign: a === 'right' ? 'right' : a === 'center' ? 'center' : 'left',
  });

  if (data.length === 0) {
    return <EmptyState>{emptyText}</EmptyState>;
  }

  return (
    <div className="overflow-x-auto">
      <table className="data-table" style={{ width: '100%' }}>
        <thead>
          <tr>
            {columns.map(col => (
              <th key={col.key} style={{ ...alignStyle(col.align), width: col.width }}>
                {col.header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {data.map((row, i) => (
            <tr
              key={rowKey(row, i)}
              onClick={onRowClick ? () => onRowClick(row) : undefined}
              style={{ cursor: onRowClick ? 'pointer' : 'default' }}
            >
              {columns.map(col => {
                const content = col.render ? col.render(row, i) : (row as Record<string, React.ReactNode>)[col.key];
                return (
                  <td
                    key={col.key}
                    style={{
                      ...alignStyle(col.align),
                      ...(col.mono ? { fontFamily: 'var(--font-mono)', fontSize: '0.78rem' } : {}),
                    }}
                  >
                    {content}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

// ─── Toolbar: filter row under a panel header ────────────────
interface ToolbarProps {
  filters?: React.ReactNode;
  actions?: React.ReactNode;
}

export function Toolbar({ filters, actions }: ToolbarProps) {
  return (
    <div className="flex items-center justify-between gap-3 px-5 py-2.5 border-b border-[var(--border)] flex-wrap">
      <div className="flex items-center gap-2 flex-wrap">{filters}</div>
      <div className="flex items-center gap-2 flex-wrap">{actions}</div>
    </div>
  );
}

// ─── FieldRow: key/value detail row ──────────────────────────
interface FieldRowProps {
  label: React.ReactNode;
  hint?: React.ReactNode;
  value: React.ReactNode;
  mono?: boolean;
}

export function FieldRow({ label, hint, value, mono = false }: FieldRowProps) {
  return (
    <div className="row-divide flex items-start justify-between gap-4 py-2">
      <div className="min-w-0">
        <div className="eyebrow">{label}</div>
        {hint && <div className="text-[0.72rem] mt-0.5" style={{ color: 'var(--muted-foreground)' }}>{hint}</div>}
      </div>
      <div
        className="text-[0.82rem] text-right"
        style={{ ...(mono ? { fontFamily: 'var(--font-mono)', fontSize: '0.78rem' } : {}), color: 'var(--foreground)' }}
      >
        {value}
      </div>
    </div>
  );
}

// ─── EmptyState: one reason + one action, no illustration ────
interface EmptyStateProps {
  children: React.ReactNode;
  action?: React.ReactNode;
}

export function EmptyState({ children, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center gap-2 py-8 text-center">
      <p className="text-[0.82rem]" style={{ color: 'var(--muted-foreground)' }}>{children}</p>
      {action}
    </div>
  );
}

// ─── CodeBlock: read-only code / request example ────────────
interface CodeBlockProps {
  label?: React.ReactNode;
  children: string;
  className?: string;
}

export function CodeBlock({ label, children, className = '' }: CodeBlockProps) {
  return (
    <div className={`well ${className}`}>
      {label && (
        <div className="eyebrow px-3 pt-2.5" style={{ color: 'var(--muted-foreground)' }}>{label}</div>
      )}
      <pre
        className="px-3 py-2.5 overflow-x-auto text-[0.78rem] leading-relaxed"
        style={{ fontFamily: 'var(--font-mono)', color: 'var(--foreground)', margin: 0 }}
      >
        {children}
      </pre>
    </div>
  );
}

// ─── Note: inline advisory, non-neutral tone only when it changes action ──
interface NoteProps {
  tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info';
  children: React.ReactNode;
}

export function Note({ tone = 'neutral', children }: NoteProps) {
  const toneColor = {
    neutral: 'var(--muted-foreground)',
    success: 'var(--success)',
    warning: 'var(--warning)',
    danger: 'var(--danger)',
    info: 'var(--accent)',
  }[tone];
  const toneSurface = {
    neutral: 'transparent',
    success: 'var(--success-surface)',
    warning: 'var(--warning-surface)',
    danger: 'var(--danger-surface)',
    info: 'var(--info-surface)',
  }[tone];
  return (
    <div
      className="flex items-start gap-2 px-3 py-2 rounded-[var(--radius-md)] text-[0.78rem]"
      style={{
        background: toneSurface,
        color: tone === 'neutral' ? 'var(--muted-foreground)' : toneColor,
        borderLeft: tone === 'neutral' ? undefined : `2px solid ${toneColor}`,
      }}
    >
      {children}
    </div>
  );
}

// Re-export Panel for the "one page one PageHeader, panels flat" pattern.
export { Panel };
