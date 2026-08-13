import React from 'react';
import { FolderOpen } from 'lucide-react';
import { Button } from './Button';

interface EmptyStateProps {
  icon?: React.ReactNode;
  title: string;
  description: string;
  actionText?: string;
  onAction?: () => void;
}

export function EmptyState({ icon, title, description, actionText, onAction }: EmptyStateProps) {
  return (
    <div className="panel" style={{ padding: '3.5rem 1.5rem', textAlign: 'center', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', border: '1px dashed var(--border-strong)' }}>
      <div style={{ padding: '1rem', borderRadius: '50%', background: 'var(--surface-sunken)', color: 'var(--muted-foreground)', marginBottom: '1rem' }}>
        {icon || <FolderOpen style={{ width: '32px', height: '32px' }} />}
      </div>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.4rem', color: 'var(--foreground)' }}>{title}</h3>
      <p style={{ fontSize: '0.85rem', color: 'var(--muted-foreground)', maxWidth: '420px', marginBottom: actionText ? '1.5rem' : 0, lineHeight: 1.45 }}>{description}</p>
      {actionText && onAction && (
        <Button variant="primary" onClick={onAction}>
          {actionText}
        </Button>
      )}
    </div>
  );
}
