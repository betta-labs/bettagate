import React from 'react';

interface MetricProps {
  label: string;
  value: React.ReactNode;
  unit?: string;
  footnote?: string;
}

export function Metric({ label, value, unit, footnote }: MetricProps) {
  return (
    <div>
      <div className="eyebrow">{label}</div>
      <div className="metric" style={{ marginTop: '0.25rem', color: 'var(--foreground)' }}>
        {value}
        {unit && <span style={{ fontSize: '0.85rem', fontWeight: 500, color: 'var(--muted-foreground)', marginLeft: '0.25rem' }}>{unit}</span>}
      </div>
      {footnote && <div style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)', marginTop: '0.2rem' }}>{footnote}</div>}
    </div>
  );
}
