'use client';

import './globals.css';
import Link from 'next/link';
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
} from 'lucide-react';
import { api, User as UserType } from '../lib/api';
import { I18nProvider, LanguageSwitcher, useI18n } from '../lib/i18n';

const navSections = [
  {
    titleKey: 'nav.section.workspace',
    items: [
      { nameKey: 'nav.overview', href: '/', icon: LayoutDashboard },
      { nameKey: 'nav.applications', href: '/applications', icon: LayoutGrid },
      { nameKey: 'nav.projects', href: '/projects', icon: FolderKanban },
    ],
  },
  {
    titleKey: 'nav.section.resources',
    items: [
      { nameKey: 'nav.providers', href: '/providers', icon: Server },
      { nameKey: 'nav.models', href: '/models', icon: Boxes },
      { nameKey: 'nav.routing', href: '/routing', icon: GitFork },
    ],
  },
  {
    titleKey: 'nav.section.governance',
    items: [
      { nameKey: 'nav.apiKeys', href: '/api-keys', icon: KeyRound },
      { nameKey: 'nav.budgets', href: '/budgets', icon: Wallet },
      { nameKey: 'nav.guardrails', href: '/guardrails', icon: ShieldAlert },
      { nameKey: 'nav.webhooks', href: '/webhooks', icon: Bell },
      { nameKey: 'nav.prompts', href: '/prompts', icon: FileText },
      { nameKey: 'nav.usage', href: '/usage', icon: BarChart3 },
    ],
  },
  {
    titleKey: 'nav.section.system',
    items: [
      { nameKey: 'nav.organizations', href: '/organizations', icon: Building2 },
    ],
  },
];

function Shell({ children }: { children: React.ReactNode }) {
  const { t } = useI18n();
  const [currentUser, setCurrentUser] = useState<UserType | null>(null);

  useEffect(() => {
    api
      .getMe()
      .then((u) => setCurrentUser(u))
      .catch(() => setCurrentUser(null));
  }, []);

  const handleLogout = async () => {
    try {
      await api.logout();
    } catch {}
    window.location.href = '/login';
  };

  return (
    <html lang="en">
      <body>
        <div style={{ display: 'flex', minHeight: '100vh' }}>
          {/* Sidebar */}
          <aside
            style={{
              width: '260px',
              backgroundColor: 'var(--bg-sidebar)',
              borderRight: '1px solid var(--border)',
              display: 'flex',
              flexDirection: 'column',
              padding: '1.5rem 1rem',
              position: 'fixed',
              top: 0,
              bottom: 0,
              left: 0,
              zIndex: 50,
            }}
          >
            {/* Logo */}
            <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', padding: '0 0.5rem 1.5rem 0.5rem', borderBottom: '1px solid var(--border)' }}>
              <div
                style={{
                  width: '36px',
                  height: '36px',
                  borderRadius: '10px',
                  background: 'linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%)',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  boxShadow: '0 4px 12px rgba(59, 130, 246, 0.4)',
                }}
              >
                <ShieldCheck style={{ width: '22px', height: '22px', color: '#fff' }} />
              </div>
              <div>
                <h1 style={{ fontSize: '1.1rem', fontWeight: 700, letterSpacing: '-0.02em', background: 'linear-gradient(135deg, #ffffff 0%, #9ca3af 100%)', WebkitBackgroundClip: 'text', WebkitTextFillColor: 'transparent' }}>
                  BettaGate
                </h1>
                <p style={{ fontSize: '0.7rem', color: 'var(--text-dim)', marginTop: '-2px' }}>v0.1 Enterprise AI Core</p>
              </div>
            </div>

            {/* Nav Menu Grouped */}
            <nav style={{ display: 'flex', flexDirection: 'column', gap: '1.15rem', marginTop: '1.25rem', flex: 1, overflowY: 'auto' }}>
              {navSections.map((sec) => (
                <div key={sec.titleKey}>
                  <p style={{ fontSize: '0.65rem', fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.06em', color: 'var(--text-dim)', padding: '0 0.85rem 0.35rem 0.85rem' }}>
                    {t(sec.titleKey)}
                  </p>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: '0.2rem' }}>
                    {sec.items.map((item) => {
                      const Icon = item.icon;
                      return (
                        <Link
                          key={item.href}
                          href={item.href}
                          style={{
                            display: 'flex',
                            alignItems: 'center',
                            gap: '0.75rem',
                            padding: '0.55rem 0.85rem',
                            borderRadius: '8px',
                            color: 'var(--text-muted)',
                            textDecoration: 'none',
                            fontSize: '0.85rem',
                            fontWeight: 500,
                            transition: 'all 0.15s ease',
                          }}
                          className="nav-link"
                        >
                          <Icon style={{ width: '16px', height: '16px' }} />
                          {t(item.nameKey)}
                        </Link>
                      );
                    })}
                  </div>
                </div>
              ))}
            </nav>

            {/* SSO User Profile Card */}
            {currentUser ? (
              <div
                className="glass"
                style={{
                  padding: '0.75rem',
                  borderRadius: '8px',
                  fontSize: '0.75rem',
                  color: 'var(--text-muted)',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  marginBottom: '0.75rem',
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', overflow: 'hidden' }}>
                  <div style={{ padding: '0.35rem', borderRadius: '50%', background: 'rgba(59, 130, 246, 0.2)', color: '#60a5fa' }}>
                    <User style={{ width: '14px', height: '14px' }} />
                  </div>
                  <div style={{ overflow: 'hidden' }}>
                    <p style={{ fontWeight: 600, color: 'var(--text-main)', whiteSpace: 'nowrap', textOverflow: 'ellipsis', overflow: 'hidden' }}>{currentUser.name || currentUser.email}</p>
                    <span style={{ fontSize: '0.65rem', color: '#34d399', textTransform: 'uppercase' }}>{currentUser.role}</span>
                  </div>
                </div>
                <button
                  onClick={handleLogout}
                  style={{ background: 'none', border: 'none', color: '#fb7185', cursor: 'pointer', padding: '0.2rem' }}
                  title="Logout Session"
                >
                  <LogOut style={{ width: '15px', height: '15px' }} />
                </button>
              </div>
            ) : (
              <div style={{ marginBottom: '0.75rem' }}>
                <Link
                  href="/login"
                  className="btn btn-secondary"
                  style={{ width: '100%', padding: '0.45rem', fontSize: '0.75rem', justifyContent: 'center' }}
                >
                  {t('login.sso')}
                </Link>
              </div>
            )}

            {/* Footer status */}
            <div
              className="glass"
              style={{
                padding: '0.85rem',
                borderRadius: '8px',
                fontSize: '0.75rem',
                color: 'var(--text-muted)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                <span style={{ width: '8px', height: '8px', borderRadius: '50%', backgroundColor: '#10b981', boxShadow: '0 0 8px #10b981' }} />
                <span>{t('layout.gatewayHealthy')}</span>
              </div>
              <LanguageSwitcher />
              <a
                href="http://localhost:8081/healthz"
                target="_blank"
                rel="noreferrer"
                style={{ color: 'var(--text-dim)', display: 'flex', alignItems: 'center' }}
              >
                <ExternalLink style={{ width: '14px', height: '14px' }} />
              </a>
            </div>
          </aside>

          {/* Main Content Area */}
          <main style={{ marginLeft: '260px', flex: 1, padding: '2rem 2.5rem' }}>
            {children}
          </main>
        </div>
      </body>
    </html>
  );
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <I18nProvider>
      <Shell>{children}</Shell>
    </I18nProvider>
  );
}
