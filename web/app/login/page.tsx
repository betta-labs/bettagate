'use client';

import React, { useEffect, useState } from 'react';
import { ShieldCheck, Github, Globe, Lock, ArrowRight, KeyRound } from 'lucide-react';
import { api } from '../../lib/api';
import { useI18n } from '../../lib/i18n';

export default function LoginPage() {
  const { t } = useI18n();
  const [providers, setProviders] = useState<Array<{ id: string; name: string }>>([]);
  const [mockEnabled, setMockEnabled] = useState(false);
  const [tokenLoginEnabled, setTokenLoginEnabled] = useState(false);
  const [token, setToken] = useState('');
  const [submittingToken, setSubmittingToken] = useState(false);
  const [errorMsg, setErrorMsg] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api
      .getAuthConfig()
      .then((res) => {
        setProviders(res.data || []);
        setMockEnabled(Boolean(res.mock_enabled));
        setTokenLoginEnabled(Boolean(res.token_login_enabled));
      })
      .catch(() => {
        setProviders([]);
        setMockEnabled(false);
        setTokenLoginEnabled(false);
      })
      .finally(() => setLoading(false));
  }, []);

  const handleLogin = (providerID: string) => {
    const apiBase = process.env.NEXT_PUBLIC_ADMIN_API || '/api/v1';
    window.location.href = `${apiBase}/auth/login/${providerID}`;
  };

  const handleTokenLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token.trim()) {
      setErrorMsg(t('login.tokenError'));
      return;
    }
    setSubmittingToken(true);
    setErrorMsg('');
    try {
      await api.tokenLogin(token.trim());
      window.location.href = '/';
    } catch {
      setErrorMsg(t('login.tokenError'));
    } finally {
      setSubmittingToken(false);
    }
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

              {providers.some((p) => p.id === 'oidc') && (
                <button
                  onClick={() => handleLogin('oidc')}
                  className="btn btn-secondary"
                  style={{ width: '100%', padding: '0.7rem', justifyContent: 'center' }}
                >
                  <KeyRound style={{ width: '17px', height: '17px' }} />
                  {t('login.oidc')}
                </button>
              )}

              {tokenLoginEnabled && (
                <form
                  onSubmit={handleTokenLogin}
                  style={{
                    display: 'flex',
                    flexDirection: 'column',
                    gap: '0.6rem',
                    paddingTop: providers.length > 0 ? '0.6rem' : 0,
                    borderTop: providers.length > 0 ? '1px solid var(--border)' : 'none',
                  }}
                >
                  <label style={{ fontSize: '0.78rem', fontWeight: 500, color: 'var(--foreground)' }}>
                    {t('login.tokenLabel')}
                  </label>
                  <input
                    type="password"
                    className="input"
                    value={token}
                    onChange={(e) => setToken(e.target.value)}
                    placeholder={t('login.tokenPlaceholder')}
                    autoComplete="current-password"
                  />
                  {errorMsg && (
                    <p style={{ fontSize: '0.78rem', color: 'var(--destructive)', margin: 0 }}>{errorMsg}</p>
                  )}
                  <button
                    type="submit"
                    disabled={submittingToken}
                    className="btn btn-primary"
                    style={{ width: '100%', padding: '0.7rem', justifyContent: 'center' }}
                  >
                    <KeyRound style={{ width: '16px', height: '16px' }} />
                    {t('login.tokenSubmit')}
                  </button>
                </form>
              )}

              {/* Dev / Quick SSO Direct Entry */}
              {mockEnabled && (
                <button
                  onClick={() => handleLogin('mock')}
                  className={tokenLoginEnabled ? 'btn btn-secondary' : 'btn btn-primary'}
                  style={{ width: '100%', padding: '0.7rem', justifyContent: 'center' }}
                >
                  <Lock style={{ width: '17px', height: '17px' }} />
                  {t('login.mock')}
                  <ArrowRight style={{ width: '15px', height: '15px' }} />
                </button>
              )}

              {providers.length === 0 && !mockEnabled && !tokenLoginEnabled && (
                <p style={{ textAlign: 'center', fontSize: '0.82rem', color: 'var(--muted-foreground)' }}>
                  {t('login.noMethod')}
                </p>
              )}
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
