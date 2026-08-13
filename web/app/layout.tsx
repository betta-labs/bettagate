'use client';

import './globals.css';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import React, { useEffect, useState } from 'react';
import {
  LayoutDashboard,
  Building2,
  LayoutGrid,
  Server,
  KeyRound,
  GitFork,
  Boxes,
  BarChart3,
  ShieldCheck,
  ShieldAlert,
  Bell,
  Wallet,
  FileText,
  FolderKanban,
  ExternalLink,
  LogOut,
  User,
  Menu,
  X,
} from 'lucide-react';
import { api, User as UserType } from '../lib/api';
import { I18nProvider, LanguageSwitcher, useI18n } from '../lib/i18n';
import { ToastProvider } from '../components/ui/Toast';

// ─── Navigation Definition ────────────────────────────────────
const navSections = [
  {
    titleKey: 'nav.section.workspace',
    items: [
      { nameKey: 'nav.overview',      href: '/',             icon: LayoutDashboard },
      { nameKey: 'nav.applications',  href: '/applications', icon: LayoutGrid },
      { nameKey: 'nav.projects',      href: '/projects',     icon: FolderKanban },
    ],
  },
  {
    titleKey: 'nav.section.resources',
    items: [
      { nameKey: 'nav.providers', href: '/providers', icon: Server },
      { nameKey: 'nav.models',    href: '/models',    icon: Boxes },
      { nameKey: 'nav.routing',   href: '/routing',   icon: GitFork },
    ],
  },
  {
    titleKey: 'nav.section.governance',
    items: [
      { nameKey: 'nav.apiKeys',     href: '/api-keys',    icon: KeyRound },
      { nameKey: 'nav.budgets',     href: '/budgets',     icon: Wallet },
      { nameKey: 'nav.guardrails',  href: '/guardrails',  icon: ShieldAlert },
      { nameKey: 'nav.webhooks',    href: '/webhooks',    icon: Bell },
      { nameKey: 'nav.prompts',     href: '/prompts',     icon: FileText },
      { nameKey: 'nav.usage',       href: '/usage',       icon: BarChart3 },
    ],
  },
  {
    titleKey: 'nav.section.system',
    items: [
      { nameKey: 'nav.organizations', href: '/organizations', icon: Building2 },
    ],
  },
];

// ─── Shell ────────────────────────────────────────────────────
function Shell({ children }: { children: React.ReactNode }) {
  const { t } = useI18n();
  const pathname = usePathname();
  const [currentUser, setCurrentUser] = useState<UserType | null>(null);
  const [sidebarOpen, setSidebarOpen] = useState(false);

  useEffect(() => {
    api.getMe().then(u => setCurrentUser(u)).catch(() => setCurrentUser(null));
  }, []);

  // Close sidebar on route change (mobile)
  useEffect(() => {
    setSidebarOpen(false);
  }, [pathname]);

  const handleLogout = async () => {
    try { await api.logout(); } catch { /* noop */ }
    window.location.href = '/login';
  };

  const isActive = (href: string) =>
    href === '/' ? pathname === '/' : pathname.startsWith(href);

  const SidebarContent = () => (
    <>
      {/* Logo: Paper & Ink style */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.65rem', padding: '0 0.25rem 1rem 0.25rem', borderBottom: '1px solid var(--border)', marginBottom: '0.25rem' }}>
        <div style={{
          width: '32px', height: '32px', borderRadius: 'var(--radius)', flexShrink: 0,
          background: 'var(--primary)', color: 'var(--primary-foreground)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
        }}>
          <ShieldCheck style={{ width: '18px', height: '18px' }} />
        </div>
        <div>
          <h1 style={{ fontSize: '0.98rem', fontWeight: 700, fontFamily: 'var(--font-display)', letterSpacing: '-0.02em', color: 'var(--foreground)', lineHeight: 1 }}>
            BettaGate
          </h1>
          <p style={{ fontSize: '0.65rem', color: 'var(--muted-foreground)', marginTop: '2px', fontFamily: 'var(--font-mono)' }}>
            Enterprise AI Gateway
          </p>
        </div>
        {/* Close button — mobile only */}
        <button
          onClick={() => setSidebarOpen(false)}
          className="hamburger-btn"
          style={{ marginLeft: 'auto', display: 'none' }}
          id="sidebar-close-btn"
          aria-label="Close navigation"
        >
          <X style={{ width: '15px', height: '15px' }} />
        </button>
      </div>

      {/* Nav Menu */}
      <nav style={{ flex: 1, overflowY: 'auto', display: 'flex', flexDirection: 'column', gap: '0.85rem', paddingTop: '0.5rem' }}>
        {navSections.map(sec => (
          <div key={sec.titleKey}>
            <p className="eyebrow" style={{ padding: '0 0.75rem 0.25rem' }}>
              {t(sec.titleKey)}
            </p>
            <div style={{ display: 'flex', flexDirection: 'column', gap: '0.1rem' }}>
              {sec.items.map(item => {
                const Icon = item.icon;
                const active = isActive(item.href);
                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    className={`nav-link${active ? ' active' : ''}`}
                  >
                    <Icon style={{ width: '14px', height: '14px', flexShrink: 0 }} />
                    {t(item.nameKey)}
                  </Link>
                );
              })}
            </div>
          </div>
        ))}
      </nav>

      {/* User Profile */}
      <div style={{ marginTop: 'auto', paddingTop: '0.75rem', borderTop: '1px solid var(--border)', display: 'flex', flexDirection: 'column', gap: '0.4rem' }}>
        {currentUser ? (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.5rem 0.65rem', borderRadius: 'var(--radius)', background: 'var(--surface-sunken)', border: '1px solid var(--border)' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.45rem', overflow: 'hidden' }}>
              <div style={{ width: '26px', height: '26px', borderRadius: '50%', background: 'var(--info-surface)', border: '1px solid var(--border)', display: 'flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>
                <User style={{ width: '12px', height: '12px', color: 'var(--accent)' }} />
              </div>
              <div style={{ overflow: 'hidden' }}>
                <p style={{ fontWeight: 600, fontSize: '0.78rem', color: 'var(--foreground)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                  {currentUser.name || currentUser.email}
                </p>
                <span style={{ fontSize: '0.62rem', color: 'var(--success)', textTransform: 'uppercase', fontWeight: 700, fontFamily: 'var(--font-mono)' }}>
                  {currentUser.role}
                </span>
              </div>
            </div>
            <button onClick={handleLogout} title="Logout" className="btn btn-ghost" style={{ padding: '0.2rem' }}>
              <LogOut style={{ width: '13px', height: '13px', color: 'var(--danger)' }} />
            </button>
          </div>
        ) : (
          <Link href="/login" className="btn btn-secondary" style={{ fontSize: '0.78rem', justifyContent: 'center' }}>
            {t('login.sso')}
          </Link>
        )}

        {/* Gateway Status */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.4rem 0.65rem', borderRadius: 'var(--radius)', border: '1px solid var(--border)', background: 'var(--surface-sunken)' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', fontSize: '0.72rem', color: 'var(--muted-foreground)', fontFamily: 'var(--font-mono)' }}>
            <span style={{ width: '6px', height: '6px', borderRadius: '50%', backgroundColor: 'var(--success)', flexShrink: 0 }} />
            {t('layout.gatewayHealthy')}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
            <LanguageSwitcher />
            <a href="http://localhost:8081/healthz" target="_blank" rel="noreferrer" style={{ color: 'var(--muted-foreground)', display: 'flex', alignItems: 'center' }}>
              <ExternalLink style={{ width: '12px', height: '12px' }} />
            </a>
          </div>
        </div>
      </div>
    </>
  );

  return (
    <html lang="en">
      <body>
        <div style={{ display: 'flex', minHeight: '100vh' }}>
          {/* Mobile backdrop */}
          {sidebarOpen && (
            <div
              className="sidebar-backdrop"
              onClick={() => setSidebarOpen(false)}
              aria-hidden="true"
            />
          )}

          {/* Sidebar */}
          <aside className={`sidebar${sidebarOpen ? ' sidebar-open' : ''}`} aria-label="Navigation">
            <SidebarContent />
          </aside>

          {/* Main wrapper */}
          <div className="main-wrapper">
            {/* Mobile top header */}
            <header className="mobile-header" role="banner">
              <button
                onClick={() => setSidebarOpen(true)}
                className="hamburger-btn"
                aria-label="Open navigation"
                aria-expanded={sidebarOpen}
              >
                <Menu style={{ width: '17px', height: '17px' }} />
              </button>
              <div className="mobile-logo">
                <div style={{ width: '24px', height: '24px', borderRadius: 'var(--radius)', background: 'var(--primary)', color: 'var(--primary-foreground)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                  <ShieldCheck style={{ width: '14px', height: '14px' }} />
                </div>
                BettaGate
              </div>
              <div style={{ width: '32px' }} />
            </header>

            {/* Page content */}
            <main className="main-content" id="main-content">
              {children}
            </main>
          </div>
        </div>
      </body>
    </html>
  );
}

// ─── Root Layout ──────────────────────────────────────────────
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <I18nProvider>
      <ToastProvider>
        <Shell>{children}</Shell>
      </ToastProvider>
    </I18nProvider>
  );
}
