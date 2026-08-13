'use client';

import React, { useEffect, useState } from 'react';
import { Building2, Plus, Trash2 } from 'lucide-react';
import { api, Organization } from '../../lib/api';
import { useToast } from '../../components/ui';

export default function OrganizationsPage() {
  const [orgs, setOrgs] = useState<Organization[]>([]);
  const [name, setName] = useState('');
  const [slug, setSlug] = useState('');
  const [loading, setLoading] = useState(true);
  const toast = useToast();

  const load = async () => {
    setLoading(true);
    try {
      setOrgs(await api.getOrganizations());
    } catch (err: any) {
      toast.error(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name || !slug) return;
    try {
      await api.createOrganization({ name, slug });
      toast.success('Organization created successfully');
      setName('');
      setSlug('');
      load();
    } catch (err: any) {
      toast.error(err.message);
    }
  };

  const handleDelete = async (id: string, orgName: string) => {
    try {
      await api.deleteOrganization(id);
      toast.success('Deleted successfully');
      load();
    } catch (err: any) {
      toast.error(err.message || 'Delete failed');
    }
  };

  return (
    <div>
      <header style={{ marginBottom: '2rem' }}>
        <h1 style={{ fontSize: '1.75rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
          <Building2 style={{ width: '24px', height: '24px', color: 'var(--accent)' }} />
          Organizations
        </h1>
        <p style={{ color: 'var(--muted-foreground)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
          Tenant boundaries for keys, providers, routing and usage attribution.
        </p>
      </header>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: '1.5rem' }}>
        <div className="panel">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Create Organization</p>
          <form onSubmit={handleCreate} style={{ display: 'flex', flexDirection: 'column', gap: '0.9rem' }}>
            <input className="form-input" placeholder="Name (e.g. Acme Corp)" value={name} onChange={(e) => setName(e.target.value)} required />
            <input className="form-input" placeholder="Slug (e.g. acme)" value={slug} onChange={(e) => setSlug(e.target.value)} required />
            <button type="submit" className="btn btn-primary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', justifyContent: 'center' }}>
              <Plus style={{ width: '14px', height: '14px' }} /> Create
            </button>
          </form>
        </div>

        <div className="panel">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Organizations ({orgs.length})</p>
          {loading ? (
            <p style={{ color: 'var(--muted-foreground)' }}>Loading…</p>
          ) : orgs.length === 0 ? (
            <p style={{ color: 'var(--muted-foreground)' }}>No organizations yet.</p>
          ) : (
            orgs.map((o) => (
              <div key={o.id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.7rem 0', borderBottom: '1px solid var(--border)' }}>
                <div>
                  <p style={{ fontWeight: 600 }}>{o.name}</p>
                  <p style={{ fontSize: '0.75rem', color: 'var(--muted-foreground)' }}>{o.slug} · {o.status}</p>
                </div>
                <button onClick={() => handleDelete(o.id, o.name)} style={{ background: 'none', border: 'none', color: 'var(--danger)', cursor: 'pointer' }}>
                  <Trash2 style={{ width: '16px', height: '16px' }} />
                </button>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
