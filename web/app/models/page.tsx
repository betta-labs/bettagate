'use client';

import React, { useEffect, useState } from 'react';
import { api, ModelEntity, Provider, ProviderTemplate } from '../../lib/api';
import { Plus, Boxes, Trash2, X, DollarSign, Cpu } from 'lucide-react';

export default function ModelsPage() {
  const [models, setModels] = useState<ModelEntity[]>([]);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [templates, setTemplates] = useState<ProviderTemplate[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);

  // Form
  const [providerId, setProviderId] = useState('');
  const [providerModelId, setProviderModelId] = useState('deepseek-v4-flash');
  const [displayName, setDisplayName] = useState('DeepSeek V4 Flash');
  const [contextWindow, setContextWindow] = useState<number>(1048576);
  const [inputPrice, setInputPrice] = useState<number>(0.14);
  const [outputPrice, setOutputPrice] = useState<number>(0.28);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  const loadData = async () => {
    setLoading(true);
    try {
      const [mRes, pRes, tmplRes] = await Promise.all([
        api.getModels(),
        api.getProviders(),
        api.getProviderTemplates().catch(() => []),
      ]);
      setModels(mRes);
      setProviders(pRes);
      setTemplates(tmplRes);
      if (pRes.length > 0 && !providerId) {
        setProviderId(pRes[0].id);
        const matchedTmpl = tmplRes.find((t) => t.type === pRes[0].type);
        if (matchedTmpl && matchedTmpl.models && matchedTmpl.models.length > 0) {
          const first = matchedTmpl.models[0];
          setProviderModelId(first.model_id);
          setDisplayName(first.display_name);
          setContextWindow(first.context_window || 128000);
          setInputPrice(first.default_input_price ?? 0);
          setOutputPrice(first.default_output_price ?? 0);
        }
      }
    } catch (err: any) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const handleProviderChange = (pId: string) => {
    setProviderId(pId);
    const p = providers.find((x) => x.id === pId);
    if (!p) return;
    const tmpl = templates.find((t) => t.type === p.type);
    if (tmpl && tmpl.models && tmpl.models.length > 0) {
      const first = tmpl.models[0];
      handleSelectModel(first.model_id);
    }
  };

  const handleSelectModel = (mId: string) => {
    setProviderModelId(mId);
    for (const t of templates) {
      const found = t.models?.find((x) => x.model_id === mId);
      if (found) {
        setDisplayName(found.display_name);
        setContextWindow(found.context_window || 128000);
        setInputPrice(found.default_input_price ?? 0);
        setOutputPrice(found.default_output_price ?? 0);
        return;
      }
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!providerId || !providerModelId || !displayName) {
      setError('Please fill in all required fields');
      return;
    }

    setSubmitting(true);
    try {
      await api.createModel({
        provider_id: providerId,
        provider_model_id: providerModelId,
        display_name: displayName,
        context_window: contextWindow,
        input_price: inputPrice,
        output_price: outputPrice,
      });
      setShowModal(false);
      loadData();
    } catch (err: any) {
      setError(err.message || 'Failed to register model');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: string, name: string) => {
    if (!confirm(`Unregister model "${name}"?`)) return;
    try {
      await api.deleteModel(id);
      loadData();
    } catch (err: any) {
      alert(err.message);
    }
  };

  const getProviderName = (id: string) => {
    const p = providers.find((x) => x.id === id);
    return p ? p.name : id;
  };

  return (
    <div>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem' }}>
        <div>
          <h1 style={{ fontSize: '1.75rem', fontWeight: 700, letterSpacing: '-0.02em' }}>Model Registry & Pricing</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.25rem' }}>
            Upstream model capabilities, context window limits, and token pricing catalog
          </p>
        </div>
        <button onClick={() => setShowModal(true)} className="btn btn-primary">
          <Plus style={{ width: '16px', height: '16px' }} />
          Register Model
        </button>
      </div>

      {loading ? (
        <p style={{ color: 'var(--text-dim)', textAlign: 'center', padding: '3rem 0' }}>Loading models...</p>
      ) : models.length === 0 ? (
        <div className="glass" style={{ padding: '3rem', textAlign: 'center', color: 'var(--text-muted)' }}>
          <Boxes style={{ width: '36px', height: '36px', margin: '0 auto 1rem auto', color: 'var(--text-dim)' }} />
          <p style={{ fontSize: '0.95rem', fontWeight: 500 }}>No models registered in catalog.</p>
          <p style={{ fontSize: '0.8rem', color: 'var(--text-dim)', marginTop: '0.25rem' }}>
            Click "Register Model" above to configure model capabilities & token costs.
          </p>
        </div>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: '1.25rem' }}>
          {models.map((m) => (
            <div key={m.id} className="glass-card" style={{ display: 'flex', flexDirection: 'column', justifyContent: 'space-between' }}>
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: '0.75rem' }}>
                  <span style={{ fontSize: '0.75rem', fontWeight: 600, color: '#60a5fa', background: 'rgba(59, 130, 246, 0.15)', padding: '0.2rem 0.55rem', borderRadius: '9999px' }}>
                    {getProviderName(m.provider_id)}
                  </span>
                  <span className={`badge badge-${m.status}`}>{m.status}</span>
                </div>
                <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '0.25rem' }}>{m.display_name}</h3>
                <p style={{ fontSize: '0.75rem', color: 'var(--text-dim)', fontFamily: 'monospace', marginBottom: '1rem' }}>
                  ID: {m.provider_model_id}
                </p>

                <div style={{ background: 'rgba(0,0,0,0.25)', borderRadius: '8px', padding: '0.75rem', fontSize: '0.8rem', display: 'flex', flexDirection: 'column', gap: '0.35rem', border: '1px solid var(--border)', marginBottom: '1rem' }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                    <span style={{ color: 'var(--text-muted)' }}>Context Window:</span>
                    <span style={{ fontWeight: 600 }}>{m.context_window ? `${(m.context_window / 1000).toFixed(0)}k` : 'N/A'}</span>
                  </div>
                  <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                    <span style={{ color: 'var(--text-muted)' }}>Input Price / 1M:</span>
                    <span style={{ fontWeight: 600, color: '#34d399' }}>${m.input_price || 0}</span>
                  </div>
                  <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                    <span style={{ color: 'var(--text-muted)' }}>Output Price / 1M:</span>
                    <span style={{ fontWeight: 600, color: '#fbbf24' }}>${m.output_price || 0}</span>
                  </div>
                </div>
              </div>

              <div style={{ paddingTop: '0.75rem', borderTop: '1px solid var(--border)', display: 'flex', justifyContent: 'flex-end' }}>
                <button onClick={() => handleDelete(m.id, m.display_name)} className="btn btn-danger" style={{ padding: '0.3rem 0.6rem', fontSize: '0.75rem' }}>
                  <Trash2 style={{ width: '14px', height: '14px' }} />
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Modal */}
      {showModal && (
        <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0, 0, 0, 0.75)', backdropFilter: 'blur(4px)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <div style={{ backgroundColor: 'var(--bg-modal)', border: '1px solid var(--border)', borderRadius: '12px', width: '460px', padding: '1.75rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.25rem' }}>
              <h3 style={{ fontSize: '1.1rem', fontWeight: 600 }}>Register Upstream Model</h3>
              <button onClick={() => setShowModal(false)} style={{ background: 'none', border: 'none', color: 'var(--text-muted)', cursor: 'pointer' }}>
                <X style={{ width: '18px', height: '18px' }} />
              </button>
            </div>

            {error && (
              <div style={{ padding: '0.65rem 0.85rem', background: 'rgba(244, 63, 94, 0.15)', border: '1px solid rgba(244, 63, 94, 0.3)', borderRadius: '6px', color: '#fb7185', fontSize: '0.8rem', marginBottom: '1rem' }}>
                {error}
              </div>
            )}

            <form onSubmit={handleCreate}>
              <div className="form-group">
                <label className="form-label">Provider *</label>
                <select className="form-select" value={providerId} onChange={(e) => handleProviderChange(e.target.value)} required>
                  {providers.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name} ({p.type})
                    </option>
                  ))}
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Provider Model ID * (选择模型自动填入 Display Name / 价格 / Context)</label>
                <div style={{ display: 'flex', gap: '0.5rem' }}>
                  <select
                    className="form-select"
                    style={{ flex: 1 }}
                    value={providerModelId}
                    onChange={(e) => {
                      if (e.target.value !== "custom") {
                        handleSelectModel(e.target.value);
                      }
                    }}
                  >
                    {(() => {
                      const activeP = providers.find((x) => x.id === providerId);
                      const tmpl = templates.find((t) => t.type === activeP?.type);
                      const modelList = tmpl?.models || [];
                      return (
                        <>
                          {modelList.map((m) => (
                            <option key={m.model_id} value={m.model_id}>
                              {m.model_id} ({m.display_name})
                            </option>
                          ))}
                          <option value="custom">-- 自定义 Model ID --</option>
                        </>
                      );
                    })()}
                  </select>
                  <input
                    className="form-input"
                    style={{ flex: 1 }}
                    placeholder="自定义 Model ID"
                    value={providerModelId}
                    onChange={(e) => setProviderModelId(e.target.value)}
                    required
                  />
                </div>
              </div>

              <div className="form-group">
                <label className="form-label">Display Name *</label>
                <input
                  className="form-input"
                  placeholder="e.g. GPT-4o Standard"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                  required
                />
              </div>

              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.75rem' }}>
                <div className="form-group">
                  <label className="form-label">Input Price / 1M ($)</label>
                  <input
                    type="number"
                    step="0.01"
                    className="form-input"
                    value={inputPrice}
                    onChange={(e) => setInputPrice(parseFloat(e.target.value) || 0)}
                  />
                </div>
                <div className="form-group">
                  <label className="form-label">Output Price / 1M ($)</label>
                  <input
                    type="number"
                    step="0.01"
                    className="form-input"
                    value={outputPrice}
                    onChange={(e) => setOutputPrice(parseFloat(e.target.value) || 0)}
                  />
                </div>
              </div>

              <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '0.75rem', marginTop: '1.5rem' }}>
                <button type="button" onClick={() => setShowModal(false)} className="btn btn-secondary">
                  Cancel
                </button>
                <button type="submit" disabled={submitting} className="btn btn-primary">
                  {submitting ? 'Saving...' : 'Register Model'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
