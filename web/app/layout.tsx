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
  Sparkles,
  User as UserIcon,
  ClipboardCheck,
  Menu,
  X,
} from 'lucide-react';
import { api, getActiveOrgID, Organization, setActiveOrgID, User as UserType } from '../lib/api';
import { I18nProvider, LanguageSwitcher, useI18n } from '../lib/i18n';
import { ToastProvider } from '../components/ui/Toast';

// ─── Navigation Definition ────────────────────────────────────
const navSections = [
  {
    titleKey: 'nav.section.workspace',
    items: [
      { nameKey: 'nav.overview',      href: '/',             icon: LayoutDashboard },
      { nameKey: 'nav.playground',    href: '/playground',   icon: Sparkles },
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
      { nameKey: 'nav.prompts',      href: '/prompts',     icon: FileText },
      { nameKey: 'nav.usage',       href: '/usage',       icon: BarChart3 },
      { nameKey: 'nav.audit',       href: '/audit',       icon: ClipboardCheck },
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
  const [orgs, setOrgs] = useState<Organization[]>([]);
  const [selectedOrgId, setSelectedOrgId] = useState<string>('');
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [healthy, setHealthy] = useState<boolean | null>(null);

  useEffect(() => {
    setSelectedOrgId(getActiveOrgID());
    api.getMe().then(u => {
      setCurrentUser(u);
      api.getOrganizations().then(list => {
        setOrgs(list);
        if (list.length > 0 && !list.some(o => o.id === getActiveOrgID())) {
          setActiveOrgID(list[0].id);
          setSelectedOrgId(list[0].id);
        }
      }).catch(() => setOrgs([]));
    }).catch(() => setCurrentUser(null));
  }, []);

  const handleOrgChange = (orgId: string) => {
    setActiveOrgID(orgId);
    setSelectedOrgId(orgId);
    window.location.reload();
  };

  // Close sidebar on route change (mobile)
  useEffect(() => {
    setSidebarOpen(false);
  }, [pathname]);

  // Poll the admin-plane health endpoint through the Next.js rewrite.
  useEffect(() => {
    let cancelled = false;
    const check = async () => {
      try {
        const res = await fetch('/healthz', { credentials: 'include' });
        if (!cancelled) setHealthy(res.ok);
      } catch {
        if (!cancelled) setHealthy(false);
      }
    };
    check();
    const timer = setInterval(check, 15000);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, []);

  const handleLogout = async () => {
    try { await api.logout(); } catch { /* noop */ }
    window.location.href = '/login';
  };

	  const isActive = (href: string) =>
	    href === '/' ? pathname === '/' : pathname.startsWith(href);
	
	  const isItemVisible = (href: string) => {
	    if (!currentUser) return false;
	    const role = currentUser.global_role;
	    if (role === 'admin') return true;
	    
	    // System section is admin only
	    if (href === '/organizations') return false;
	    
	    if (role === 'team_leader') {
	      // Team leaders see everything except system
	      return true;
	    }
	    
	    if (role === 'member' || role === 'user') {
	      // Members see overview, playground, models, api keys, prompts, usage
	      const allowed = ['/', '/playground', '/models', '/api-keys', '/prompts', '/usage'];
	      return allowed.includes(href);
	    }
	    
	    if (role === 'viewer') {
	      const allowed = ['/', '/playground', '/models', '/usage'];
	      return allowed.includes(href);
	    }
	    
	    return false;
	  };
	
	  const SidebarContent = () => (
	    <>
	      {/* Logo — ink mark on paper, no gradient */}
      <div className="flex items-center gap-2.5 px-1 pb-4 mb-1 border-b border-[var(--sidebar-border)]">
        <div
          className="flex items-center justify-center flex-shrink-0"
          style={{
            width: 30, height: 30,
            borderRadius: 'var(--radius-md)',
            background: 'var(--primary)',
            color: 'var(--primary-foreground)',
          }}
        >
          <ShieldCheck style={{ width: 17, height: 17 }} strokeWidth={2.25} />
        </div>
        <div className="min-w-0 flex-1">
          <h1 className="text-[0.95rem] font-bold tracking-tight leading-none" style={{ fontFamily: 'var(--font-display)', color: 'var(--sidebar-foreground)' }}>
            BettaGate
          </h1>
          <p className="text-[0.64rem] mt-0.5" style={{ color: 'var(--muted-foreground)' }}>
            Enterprise AI Gateway
          </p>
        </div>
        {/* Close button — mobile only */}
        <button
          onClick={() => setSidebarOpen(false)}
          className="hamburger-btn lg:!hidden"
          style={{ padding: '0.25rem' }}
          aria-label="Close navigation"
        >
          <X style={{ width: 15, height: 15 }} />
        </button>
      </div>

      {/* Organization Context Selector */}
      {orgs.length > 0 && (
        <div className="px-1 pb-3 mb-2 border-b border-[var(--sidebar-border)]">
          <p className="eyebrow px-1 pb-1">{t('layout.organization')}</p>
          <select
            className="form-select"
            value={selectedOrgId}
            onChange={(e) => handleOrgChange(e.target.value)}
            style={{ fontSize: '0.78rem', padding: '0.35rem 0.5rem' }}
          >
            {orgs.map((o) => (
              <option key={o.id} value={o.id}>
                {o.name}
              </option>
            ))}
          </select>
        </div>
      )}

      {/* Nav Menu */}
      <nav className="flex-1 overflow-y-auto flex flex-col gap-4 pt-1">
        {navSections.map(sec => (
          <div key={sec.titleKey}>
            <p className="eyebrow px-2 pb-1.5">{t(sec.titleKey)}</p>
	            <div className="flex flex-col gap-0.5">
	              {sec.items.filter(item => isItemVisible(item.href)).map(item => {
	                const Icon = item.icon;
	                const active = isActive(item.href);
	                return (
	                  <Link
	                    key={item.href}
	                    href={item.href}
	                    className={`nav-link${active ? ' active' : ''}`}
	                  >
	                    <Icon style={{ width: 15, height: 15, flexShrink: 0 }} strokeWidth={2} />
	                    {t(item.nameKey)}
	                  </Link>
	                );
	              })}
	            </div>
          </div>
        ))}
      </nav>

      {/* User Profile + Status */}
      <div className="mt-auto pt-3 border-t border-[var(--sidebar-border)] flex flex-col gap-2">
        {currentUser ? (
          <div className="flex items-center justify-between px-2 py-1.5 rounded-[var(--radius-md)]" style={{ background: 'var(--sidebar-accent)' }}>
            <div className="flex items-center gap-2 min-w-0">
              <div className="flex items-center justify-center flex-shrink-0" style={{ width: 26, height: 26, borderRadius: 'var(--radius-sm)', background: 'var(--card)', border: '1px solid var(--border)' }}>
                <UserIcon style={{ width: 12, height: 12, color: 'var(--accent)' }} />
              </div>
              <div className="min-w-0">
                <p className="font-semibold text-[0.78rem] truncate" style={{ color: 'var(--sidebar-accent-foreground)' }}>
                  {currentUser.name || currentUser.email}
                </p>
                <span className="eyebrow" style={{ fontSize: '0.58rem', color: 'var(--success)' }}>
                  {currentUser.role}
                </span>
              </div>
            </div>
            <button onClick={handleLogout} title="Logout" className="btn btn-ghost" style={{ padding: '0.25rem' }}>
              <LogOut style={{ width: 14, height: 14, color: 'var(--danger)' }} />
            </button>
          </div>
        ) : (
          <Link href="/login" className="btn btn-secondary" style={{ fontSize: '0.78rem', justifyContent: 'center' }}>
            {t('login.sso')}
          </Link>
        )}

        {/* Gateway status — flat, hairline */}
        <div className="flex items-center justify-between px-2 py-1.5 rounded-[var(--radius-md)] border border-[var(--border)]" style={{ background: 'var(--sidebar-accent)' }}>
          <div className="flex items-center gap-1.5 text-[0.72rem]" style={{ color: 'var(--muted-foreground)' }}>
            <span style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: healthy === false ? 'var(--danger)' : healthy === true ? 'var(--success)' : 'var(--muted-foreground)', flexShrink: 0 }} />
            {healthy === false ? t('layout.gatewayUnreachable') : t('layout.gatewayHealthy')}
          </div>
          <div className="flex items-center gap-2">
            <LanguageSwitcher />
            <a href="/healthz" target="_blank" rel="noreferrer" style={{ color: 'var(--muted-foreground)', display: 'flex' }}>
              <ExternalLink style={{ width: 12, height: 12 }} />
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
                <Menu style={{ width: 18, height: 18 }} />
              </button>
              <div className="mobile-logo">
                <div className="flex items-center justify-center" style={{ width: 24, height: 24, borderRadius: 'var(--radius-sm)', background: 'var(--primary)', color: 'var(--primary-foreground)' }}>
                  <ShieldCheck style={{ width: 14, height: 14 }} strokeWidth={2.25} />
                </div>
                BettaGate
              </div>
              <div style={{ width: 30 }} />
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
