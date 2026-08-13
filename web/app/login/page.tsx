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
        backgroundColor: 'var(--bg-main)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '2rem',
      }}
    >
      <div
        className="glass-card"
        style={{
          width: '420px',
          padding: '2.5rem',
          boxShadow: '0 25px 50px -12px rgba(0, 0, 0, 0.7)',
        }}
      >
        {/* Header Logo */}
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', marginBottom: '2rem', textAlign: 'center' }}>
          <div
            style={{
              width: '54px',
              height: '54px',
              borderRadius: '16px',
              background: 'linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              boxShadow: '0 8px 24px rgba(59, 130, 246, 0.5)',
              marginBottom: '1rem',
            }}
          >
            <ShieldCheck style={{ width: '32px', height: '32px', color: '#fff' }} />
          </div>
          <h1
            style={{
              fontSize: '1.6rem',
              fontWeight: 700,
              letterSpacing: '-0.02em',
              background: 'linear-gradient(135deg, #ffffff 0%, #9ca3af 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
            }}
          >
            {t('login.console')}
          </h1>
          <p style={{ fontSize: '0.85rem', color: 'var(--text-muted)', marginTop: '0.35rem' }}>
            {t('login.subtitle')}
          </p>
        </div>

        {/* SSO Action Buttons */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.85rem', marginBottom: '1.75rem' }}>
          {loading ? (
            <p style={{ textAlign: 'center', color: 'var(--text-dim)', fontSize: '0.85rem' }}>{t('login.loading')}</p>
          ) : (
            <>
              {providers.some((p) => p.id === 'github') && (
                <button
                  onClick={() => handleLogin('github')}
                  className="btn btn-secondary"
                  style={{ width: '100%', padding: '0.75rem', justifyContent: 'center', fontSize: '0.9rem' }}
                >
                  <Github style={{ width: '18px', height: '18px' }} />
                  {t('login.github')}
                </button>
              )}

              {providers.some((p) => p.id === 'google') && (
                <button
                  onClick={() => handleLogin('google')}
                  className="btn btn-secondary"
                  style={{ width: '100%', padding: '0.75rem', justifyContent: 'center', fontSize: '0.9rem' }}
                >
                  <Globe style={{ width: '18px', height: '18px' }} />
                  {t('login.google')}
                </button>
              )}

              {/* Dev / Quick SSO Direct Entry */}
              <button
                onClick={() => handleLogin('mock')}
                className="btn btn-primary"
                style={{ width: '100%', padding: '0.75rem', justifyContent: 'center', fontSize: '0.9rem' }}
              >
                <Lock style={{ width: '18px', height: '18px' }} />
                {t('login.mock')}
                <ArrowRight style={{ width: '16px', height: '16px' }} />
              </button>
            </>
          )}
        </div>

        <div style={{ textAlign: 'center', borderTop: '1px solid var(--border)', paddingTop: '1.25rem', fontSize: '0.75rem', color: 'var(--text-dim)' }}>
          <span>{t('login.protected')}</span>
        </div>
      </div>
    </div>
  );
}
