'use client';

import React, { createContext, useContext, useState, useCallback } from 'react';
import { CheckCircle, XCircle, AlertTriangle, Info, X } from 'lucide-react';

// ─── Types ───────────────────────────────────────────────────
type ToastType = 'success' | 'error' | 'warning' | 'info';

interface ToastItem {
  id: string;
  type: ToastType;
  title: string;
  message?: string;
}

interface ToastAPI {
  success: (title: string, message?: string) => void;
  error: (title: string, message?: string) => void;
  warning: (title: string, message?: string) => void;
  info: (title: string, message?: string) => void;
}

interface ToastContextValue {
  toast: ToastAPI;
}

// ─── Context ─────────────────────────────────────────────────
const ToastContext = createContext<ToastContextValue | null>(null);

// ─── Config ──────────────────────────────────────────────────
const CONFIG: Record<ToastType, { bg: string; border: string; text: string; iconColor: string; Icon: React.ElementType }> = {
  success: {
    bg: 'var(--success-surface)',
    border: 'var(--success)',
    text: 'var(--foreground)',
    iconColor: 'var(--success)',
    Icon: CheckCircle,
  },
  error: {
    bg: 'var(--danger-surface)',
    border: 'var(--danger)',
    text: 'var(--foreground)',
    iconColor: 'var(--danger)',
    Icon: XCircle,
  },
  warning: {
    bg: 'var(--warning-surface)',
    border: 'var(--warning)',
    text: 'var(--foreground)',
    iconColor: 'var(--warning)',
    Icon: AlertTriangle,
  },
  info: {
    bg: 'var(--info-surface)',
    border: 'var(--accent)',
    text: 'var(--foreground)',
    iconColor: 'var(--accent)',
    Icon: Info,
  },
};

// ─── Single Toast Item ────────────────────────────────────────
function Toast({ item, onDismiss }: { item: ToastItem; onDismiss: (id: string) => void }) {
  const { bg, border, text, iconColor, Icon } = CONFIG[item.type];

  return (
    <div
      role="alert"
      style={{
        display: 'flex',
        alignItems: 'flex-start',
        gap: '0.65rem',
        padding: '0.875rem 1rem',
        borderRadius: 'var(--radius-lg)',
        backgroundColor: bg,
        border: `1px solid ${border}`,
        boxShadow: '0 8px 24px -8px oklch(0.15 0.01 60 / 0.18)',
        animation: 'slideInRight 0.22s cubic-bezier(0.22, 1, 0.36, 1)',
        pointerEvents: 'all',
      }}
    >
      <Icon style={{ width: '17px', height: '17px', color: iconColor, flexShrink: 0, marginTop: '1px' }} />
      <div style={{ flex: 1, minWidth: 0 }}>
        <p style={{ fontWeight: 600, fontSize: '0.875rem', color: text, lineHeight: 1.4 }}>
          {item.title}
        </p>
        {item.message && (
          <p style={{ fontSize: '0.8rem', color: 'var(--muted-foreground)', marginTop: '0.2rem', lineHeight: 1.45 }}>
            {item.message}
          </p>
        )}
      </div>
      <button
        onClick={() => onDismiss(item.id)}
        aria-label="Dismiss"
        style={{
          background: 'none',
          border: 'none',
          color: 'var(--muted-foreground)',
          cursor: 'pointer',
          padding: '0.1rem',
          flexShrink: 0,
          borderRadius: 'var(--radius-sm)',
          display: 'flex',
          alignItems: 'center',
          transition: 'color 0.12s ease',
        }}
        onMouseEnter={e => ((e.currentTarget as HTMLButtonElement).style.color = 'var(--foreground)')}
        onMouseLeave={e => ((e.currentTarget as HTMLButtonElement).style.color = 'var(--muted-foreground)')}
      >
        <X style={{ width: '14px', height: '14px' }} />
      </button>
    </div>
  );
}

// ─── Provider ─────────────────────────────────────────────────
export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([]);

  const dismiss = useCallback((id: string) => {
    setToasts(prev => prev.filter(t => t.id !== id));
  }, []);

  const show = useCallback(
    (type: ToastType, title: string, message?: string) => {
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
      setToasts(prev => [...prev.slice(-4), { id, type, title, message }]);
      setTimeout(() => dismiss(id), 4500);
    },
    [dismiss]
  );

  const toast: ToastAPI = {
    success: (title, message) => show('success', title, message),
    error:   (title, message) => show('error',   title, message),
    warning: (title, message) => show('warning', title, message),
    info:    (title, message) => show('info',    title, message),
  };

  return (
    <ToastContext.Provider value={{ toast }}>
      {children}
      {/* Portal-style fixed container */}
      <div
        aria-live="polite"
        aria-atomic="false"
        style={{
          position: 'fixed',
          bottom: '1.5rem',
          right: '1.5rem',
          zIndex: 9999,
          display: 'flex',
          flexDirection: 'column',
          gap: '0.5rem',
          width: '360px',
          maxWidth: 'calc(100vw - 2rem)',
          pointerEvents: 'none',
        }}
      >
        {toasts.map(item => (
          <Toast key={item.id} item={item} onDismiss={dismiss} />
        ))}
      </div>
    </ToastContext.Provider>
  );
}

// ─── Hook ─────────────────────────────────────────────────────
export function useToast(): ToastAPI {
  const ctx = useContext(ToastContext);
  if (!ctx) throw new Error('useToast must be used within <ToastProvider>');
  return ctx.toast;
}
