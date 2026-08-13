'use client';

import React, { useEffect, useState } from 'react';
import { FolderKanban, Plus, Trash2 } from 'lucide-react';
import { api, Project } from '../../lib/api';

export default function ProjectsPage() {
  const [projects, setProjects] = useState<Project[]>([]);
  const [name, setName] = useState('');
  const [type, setType] = useState('');
  const [description, setDescription] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = async () => {
    setLoading(true);
    try {
      setProjects(await api.getProjects());
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    if (!name) return;
    try {
      await api.createProject({ name, ...(type ? { type } : {}), ...(description ? { description } : {}) });
      setName('');
      setType('');
      setDescription('');
      load();
    } catch (err: any) {
      setError(err.message);
    }
  };

  return (
    <div>
      <header style={{ marginBottom: '2rem' }}>
        <h1 style={{ fontSize: '1.75rem', fontWeight: 700, display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
          <FolderKanban style={{ width: '24px', height: '24px', color: '#38bdf8' }} />
          Projects
        </h1>
        <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
          Team-level grouping of API keys for per-project cost attribution. Bind keys via <code>project_id</code> on the API Keys page.
        </p>
      </header>

      {error && (
        <div style={{ backgroundColor: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)', padding: '1rem', borderRadius: '8px', color: '#fca5a5', marginBottom: '1.5rem' }}>{error}</div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 2fr', gap: '1.5rem', alignItems: 'start' }}>
        <div className="glass-card">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Create Project</p>
          <form onSubmit={handleCreate} style={{ display: 'flex', flexDirection: 'column', gap: '0.9rem' }}>
            <input className="form-input" placeholder="Name (e.g. search-team)" value={name} onChange={(e) => setName(e.target.value)} required />
            <input className="form-input" placeholder="Type (optional)" value={type} onChange={(e) => setType(e.target.value)} />
            <input className="form-input" placeholder="Description" value={description} onChange={(e) => setDescription(e.target.value)} />
            <button type="submit" className="btn btn-primary" style={{ display: 'flex', alignItems: 'center', gap: '0.4rem', justifyContent: 'center' }}>
              <Plus style={{ width: '14px', height: '14px' }} /> Create
            </button>
          </form>
        </div>

        <div className="glass-card">
          <p style={{ fontSize: '0.85rem', fontWeight: 600, marginBottom: '1rem' }}>Projects ({projects.length})</p>
          {loading ? (
            <p style={{ color: 'var(--text-dim)' }}>Loading…</p>
          ) : projects.length === 0 ? (
            <p style={{ color: 'var(--text-dim)' }}>No projects yet.</p>
          ) : (
            projects.map((p) => (
              <div key={p.id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0.7rem 0', borderBottom: '1px solid var(--border)' }}>
                <div>
                  <p style={{ fontWeight: 600 }}>{p.name}</p>
                  <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)' }}>{p.type || 'project'} · {p.status}</p>
                </div>
                <button onClick={() => { if (confirm(`Delete project "${p.name}"? Keys become unassigned.`)) { api.deleteProject(p.id).then(load).catch((err: any) => setError(err.message)); } }} style={{ background: 'none', border: 'none', color: '#fb7185', cursor: 'pointer' }}>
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
