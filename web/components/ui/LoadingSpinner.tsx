import React from 'react';
import { Loader2 } from 'lucide-react';

export function LoadingSpinner({ label = 'Loading...' }: { label?: string }) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', padding: '4rem 1.5rem', color: 'var(--muted-foreground)' }}>
      <Loader2 style={{ width: '28px', height: '28px', animation: 'spin 1s linear infinite', color: 'var(--muted-foreground)', marginBottom: '0.75rem' }} />
      <span style={{ fontSize: '0.85rem' }}>{label}</span>
    </div>
  );
}
