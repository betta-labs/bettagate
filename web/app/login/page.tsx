'use client';

import React, { useEffect, useState } from 'react';
import { ShieldCheck, Github, Globe, Lock, ArrowRight } from 'lucide-react';
import { api } from '../../lib/api';
import { useI18n } from '../../lib/i18n';

export default function LoginPage() {
  const { t } = useI18n();
  const [providers, setProviders] = useState<Array<{ id: string; name: string }>>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api
      .getSSOProviders()
      .then((res) => setProviders(res))
      .catch(() => setProviders([]))
      .finally(() => setLoading(false));
  }, []);

  const handleLogin = (providerID: string) => {
    const apiBase = process.env.NEXT_PUBLIC_ADMIN_API || '/api/v1';
    window.location.href = `${apiBase}/auth/login/${providerID}`;
  };

  return (
    <div
      style={{
        minHeight: '100vh',
        backgroundColor: 'var(--background)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '2rem',
      }}
    >
      <div
        className="panel"
        style={{
          width: '420px',
          padding: '2.25rem 2rem',
          boxShadow: '0 1px 2px 0 oklch(0.15 0.01 60 / 0.06)',
        }}
      >
        {/* Header Logo */}
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', marginBottom: '1.75rem', textAlign: 'center' }}>
          <div
            style={{
              width: '48px',
              height: '48px',
              borderRadius: 'var(--radius)',
              background: 'var(--primary)',
              color: 'var(--primary-foreground)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              marginBottom: '1rem',
            }}
          >
            <ShieldCheck style={{ width: '26px', height: '26px' }} />
          </div>
          <h1
            style={{
              fontSize: '1.4rem',
              fontWeight: 700,
              fontFamily: 'var(--font-display)',
              letterSpacing: '-0.02em',
              color: 'var(--foreground)',
            }}
          >
            {t('login.console')}
          </h1>
          <p style={{ fontSize: '0.84rem', color: 'var(--muted-foreground)', marginTop: '0.35rem', lineHeight: 1.4 }}>
            {t('login.subtitle')}
          </p>
        </div>

        {/* SSO Action Buttons */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.85rem', marginBottom: '1.75rem' }}>
          {loading ? (
            <p style={{ textAlign: 'center', color: 'var(--muted-foreground)', fontSize: '0.85rem' }}>{t('login.loading')}</p>
          ) : (
            <>
              {providers.some((p) => p.id === 'github') && (
                <button
                  onClick={() => handleLogin('github')}
                  className="btn btn-secondary"
                  style={{ width: '100%', padding: '0.7rem', justifyContent: 'center' }}
                >
                  <Github style={{ width: '17px', height: '17px' }} />
                  {t('login.github')}
                </button>
              )}

              {providers.some((p) => p.id === 'google') && (
                <button
                  onClick={() => handleLogin('google')}
                  className="btn btn-secondary"
                  style={{ width: '100%', padding: '0.7rem', justifyContent: 'center' }}
                >
                  <Globe style={{ width: '17px', height: '17px' }} />
                  {t('login.google')}
                </button>
              )}

              {/* Dev / Quick SSO Direct Entry */}
              <button
                onClick={() => handleLogin('mock')}
                className="btn btn-primary"
                style={{ width: '100%', padding: '0.7rem', justifyContent: 'center' }}
              >
                <Lock style={{ width: '17px', height: '17px' }} />
                {t('login.mock')}
                <ArrowRight style={{ width: '15px', height: '15px' }} />
              </button>
            </>
          )}
        </div>

        <div style={{ textAlign: 'center', borderTop: '1px solid var(--border)', paddingTop: '1.1rem', fontSize: '0.74rem', color: 'var(--muted-foreground)' }}>
          <span>{t('login.protected')}</span>
        </div>
      </div>
    </div>
  );
}
