"use client";

import React, { useEffect, useState } from "react";
import { api, Provider, ProviderTemplate } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
    Plus,
    Trash2,
    Server,
    Key,
    Lock,
    CheckCircle2,
    AlertTriangle,
    X,
    Pencil,
    Zap,
} from "lucide-react";

export default function ProvidersPage() {
    const { t } = useI18n();
    const [providers, setProviders] = useState<Provider[]>([]);
    const [templates, setTemplates] = useState<ProviderTemplate[]>([]);
    const [loading, setLoading] = useState(true);
    const [filter, setFilter] = useState("all");
    const [showModal, setShowModal] = useState(false);
    const [editingProvider, setEditingProvider] = useState<Provider | null>(null);

    // Form State
    const [name, setName] = useState("");
    const [type, setType] = useState("openai");
    const [baseUrl, setBaseUrl] = useState("https://api.openai.com/v1");
    const [apiKey, setApiKey] = useState("");
    const [status, setStatus] = useState("active");
    const [selectedModels, setSelectedModels] = useState<string[]>([]);
    const [metadataText, setMetadataText] = useState("");
    const [error, setError] = useState("");
    const [submitting, setSubmitting] = useState(false);

    const fetchProviders = async () => {
        setLoading(true);
        try {
            const data = await api.getProviders();
            setProviders(data);
        } catch (err: any) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    const updateModelsForType = (selectedType: string, tmplList = templates) => {
        const tmpl = tmplList.find((t) => t.type === selectedType);
        if (tmpl && tmpl.suggested_models) {
            setSelectedModels([...tmpl.suggested_models]);
        } else {
            setSelectedModels([]);
        }
    };

    const handleTemplateSelect = (tmpl: ProviderTemplate | null) => {
        if (!tmpl) return;
        setType(tmpl.type);
        setBaseUrl(tmpl.default_base_url);
        if (tmpl.suggested_models) {
            setSelectedModels([...tmpl.suggested_models]);
        }
    };

    useEffect(() => {
        api.getProviderTemplates().then((tmpls) => {
            setTemplates(tmpls);
            updateModelsForType("openai", tmpls);
        }).catch(() => setTemplates([]));
    }, []);

    useEffect(() => {
        fetchProviders();
    }, []);

    const handleTypeChange = (selectedType: string) => {
        setType(selectedType);
        updateModelsForType(selectedType);
        if (selectedType === "openai") setBaseUrl("https://api.openai.com/v1");
        else if (selectedType === "anthropic")
            setBaseUrl("https://api.anthropic.com");
        else if (selectedType === "gemini")
            setBaseUrl("https://generativelanguage.googleapis.com");
        else if (selectedType === "deepseek")
            setBaseUrl("https://api.deepseek.com/v1");
        else if (selectedType === "kimi")
            setBaseUrl("https://api.moonshot.cn/v1");
        else if (selectedType === "zhipu")
            setBaseUrl("https://open.bigmodel.cn/api/paas/v4/");
        else if (selectedType === "qwen")
            setBaseUrl("https://dashscope.aliyuncs.com/compatible-mode/v1");
        else if (selectedType === "azure")
            setBaseUrl("https://{resource}.openai.azure.com/");
        else if (selectedType === "bedrock") setBaseUrl("us-east-1");
        else if (selectedType === "qianfan")
            setBaseUrl("https://aip.baidubce.com");
        else if (selectedType === "bailian")
            setBaseUrl("https://dashscope.aliyuncs.com/compatible-mode/v1");
        else if (selectedType === "volcengine")
            setBaseUrl("https://ark.cn-beijing.volces.com/api/v3");
        else if (selectedType === "mistral")
            setBaseUrl("https://api.mistral.ai/v1");
        else if (selectedType === "cohere")
            setBaseUrl("https://api.cohere.com/compatibility/v1");
        else if (selectedType === "ollama")
            setBaseUrl("http://localhost:11434/v1");
        else if (selectedType === "yi")
            setBaseUrl("https://api.01.ai/v1");
        else if (selectedType === "baichuan")
            setBaseUrl("https://api.baichuan-ai.com/v1");
        else if (selectedType === "hunyuan")
            setBaseUrl("https://api.hunyuan.cloud.tencent.com/v1");
        else if (selectedType === "vertexai") setBaseUrl("us-central1");
    };

    const handleOpenAdd = () => {
        setEditingProvider(null);
        setName("");
        setType("openai");
        setBaseUrl("https://api.openai.com/v1");
        setApiKey("");
        setStatus("active");
        setMetadataText("");
        setError("");
        updateModelsForType("openai");
        setShowModal(true);
    };

    const handleOpenEdit = (p: Provider) => {
        setEditingProvider(p);
        setName(p.name);
        setType(p.type);
        setBaseUrl(p.base_url);
        setApiKey("");
        setStatus(p.status);
        setMetadataText(p.metadata ? JSON.stringify(p.metadata, null, 2) : "");
        setError("");
        setShowModal(true);
    };

    const handleSave = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        if (!name || !baseUrl || (!editingProvider && !apiKey)) {
            setError("Please fill in all required fields");
            return;
        }
        let metadata: Record<string, unknown> | undefined;
        if (metadataText.trim() !== "") {
            try {
                const parsed = JSON.parse(metadataText);
                if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
                    throw new Error("metadata must be a JSON object");
                }
                metadata = parsed;
            } catch (parseErr: any) {
                setError(`Invalid metadata JSON: ${parseErr.message || parseErr}`);
                return;
            }
        }

        setSubmitting(true);
        try {
            if (editingProvider) {
                await api.updateProvider(editingProvider.id, {
                    name,
                    base_url: baseUrl,
                    status,
                    api_key: apiKey || undefined,
                    metadata,
                });
            } else {
                await api.createProvider({
                    name,
                    type,
                    base_url: baseUrl,
                    api_key: apiKey,
                    selected_models: selectedModels,
                    metadata,
                });
            }
            setShowModal(false);
            setEditingProvider(null);
            setName("");
            setApiKey("");
            setMetadataText("");
            fetchProviders();
        } catch (err: any) {
            setError(err.message || "Failed to save provider");
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = async (id: string, name: string) => {
        if (!confirm(`Are you sure you want to remove provider "${name}"?`))
            return;
        try {
            await api.deleteProvider(id);
            fetchProviders();
        } catch (err: any) {
            alert(err.message);
        }
    };

    const filteredProviders =
        filter === "all"
            ? providers
            : providers.filter((p) => p.type === filter);

    return (
        <div>
            {/* Header */}
            <div
                style={{
                    display: "flex",
                    justifyContent: "space-between",
                    alignItems: "center",
                    marginBottom: "2rem",
                }}
            >
                <div>
                    <h1
                        style={{
                            fontSize: "1.75rem",
                            fontWeight: 700,
                            letterSpacing: "-0.02em",
                        }}
                    >
                        {t("providers.title")}
                    </h1>
                    <p
                        style={{
                            color: "var(--text-muted)",
                            fontSize: "0.875rem",
                            marginTop: "0.25rem",
                        }}
                    >
                        {t("providers.subtitle")}
                    </p>
                </div>
                <button
                    onClick={() => setShowModal(true)}
                    className="btn btn-primary"
                >
                    <Plus style={{ width: "16px", height: "16px" }} />
                    {t("providers.add")}
                </button>
            </div>

            {/* Filter Tabs */}
            <div
                style={{
                    display: "flex",
                    gap: "0.5rem",
                    marginBottom: "1.5rem",
                }}
            >
                {[
                    "all",
                    "openai",
                    "anthropic",
                    "gemini",
                    "openai-compatible",
                ].map((t) => (
                    <button
                        key={t}
                        onClick={() => setFilter(t)}
                        className="btn btn-secondary"
                        style={{
                            fontSize: "0.8rem",
                            padding: "0.4rem 0.85rem",
                            textTransform: "capitalize",
                            borderColor:
                                filter === t
                                    ? "var(--border-focus)"
                                    : "var(--border)",
                            background:
                                filter === t
                                    ? "rgba(59, 130, 246, 0.15)"
                                    : "rgba(255, 255, 255, 0.04)",
                            color:
                                filter === t ? "#60a5fa" : "var(--text-muted)",
                        }}
                    >
                        {t}
                    </button>
                ))}
            </div>

            {/* Provider Card Grid */}
            {loading ? (
                <p
                    style={{
                        color: "var(--text-dim)",
                        textAlign: "center",
                        padding: "3rem 0",
                    }}
                >
                    Loading providers...
                </p>
            ) : filteredProviders.length === 0 ? (
                <div
                    className="glass"
                    style={{
                        padding: "3rem",
                        textAlign: "center",
                        color: "var(--text-muted)",
                    }}
                >
                    <Server
                        style={{
                            width: "36px",
                            height: "36px",
                            margin: "0 auto 1rem auto",
                            color: "var(--text-dim)",
                        }}
                    />
                    <p style={{ fontSize: "0.95rem", fontWeight: 500 }}>
                        No providers found in this category.
                    </p>
                    <p
                        style={{
                            fontSize: "0.8rem",
                            color: "var(--text-dim)",
                            marginTop: "0.25rem",
                        }}
                    >
                        Click "Add Provider" above to register an upstream API
                        endpoint.
                    </p>
                </div>
            ) : (
                <div
                    style={{
                        display: "grid",
                        gridTemplateColumns: "repeat(3, 1fr)",
                        gap: "1.25rem",
                    }}
                >
                    {filteredProviders.map((p) => (
                        <div
                            key={p.id}
                            className="glass-card"
                            style={{
                                display: "flex",
                                flexDirection: "column",
                                justifyContent: "space-between",
                            }}
                        >
                            <div>
                                <div
                                    style={{
                                        display: "flex",
                                        justifyContent: "space-between",
                                        alignItems: "flex-start",
                                        marginBottom: "0.75rem",
                                    }}
                                >
                                    <span className={`badge badge-${p.type}`}>
                                        {p.type}
                                    </span>
                                    <span className={`badge badge-${p.status}`}>
                                        {p.status}
                                    </span>
                                </div>
                                <h3
                                    style={{
                                        fontSize: "1.1rem",
                                        fontWeight: 600,
                                        marginBottom: "0.35rem",
                                    }}
                                >
                                    {p.name}
                                </h3>
                                <p
                                    style={{
                                        fontSize: "0.75rem",
                                        color: "var(--text-dim)",
                                        fontFamily: "monospace",
                                        wordBreak: "break-all",
                                        marginBottom: "1rem",
                                    }}
                                >
                                    {p.base_url}
                                </p>
                            </div>

                            <div
                                style={{
                                    paddingTop: "0.75rem",
                                    borderTop: "1px solid var(--border)",
                                    display: "flex",
                                    justifyContent: "space-between",
                                    alignItems: "center",
                                }}
                            >
                                <div
                                    style={{
                                        display: "flex",
                                        alignItems: "center",
                                        gap: "0.35rem",
                                        fontSize: "0.75rem",
                                        color: "#34d399",
                                    }}
                                >
                                    <Lock
                                        style={{
                                            width: "12px",
                                            height: "12px",
                                        }}
                                    />
                                    <span>AES-256 Encrypted</span>
                                </div>
                                <div style={{ display: "flex", gap: "0.4rem" }}>
                                    <button
                                        onClick={() => handleOpenEdit(p)}
                                        className="btn btn-secondary"
                                        style={{
                                            padding: "0.3rem 0.6rem",
                                            fontSize: "0.75rem",
                                            display: "flex",
                                            alignItems: "center",
                                            gap: "0.3rem",
                                        }}
                                        title="Edit Provider"
                                    >
                                        <Pencil style={{ width: "13px", height: "13px" }} />
                                        <span>Edit</span>
                                    </button>
                                    <button
                                        onClick={() => handleDelete(p.id, p.name)}
                                        className="btn btn-danger"
                                        style={{
                                            padding: "0.3rem 0.6rem",
                                            fontSize: "0.75rem",
                                        }}
                                        title="Remove Provider"
                                    >
                                        <Trash2
                                            style={{
                                                width: "13px",
                                                height: "13px",
                                            }}
                                        />
                                    </button>
                                </div>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            {/* Add/Edit Provider Modal */}
            {showModal && (
                <div
                    style={{
                        position: "fixed",
                        top: 0,
                        left: 0,
                        right: 0,
                        bottom: 0,
                        backgroundColor: "rgba(0, 0, 0, 0.75)",
                        backdropFilter: "blur(4px)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                        zIndex: 100,
                    }}
                >
                    <div
                        style={{
                            backgroundColor: "var(--bg-modal)",
                            border: "1px solid var(--border)",
                            borderRadius: "12px",
                            width: "460px",
                            padding: "1.75rem",
                            boxShadow: "0 20px 25px -5px rgba(0, 0, 0, 0.5)",
                        }}
                    >
                        <div
                            style={{
                                display: "flex",
                                justifyContent: "space-between",
                                alignItems: "center",
                                marginBottom: "1.25rem",
                            }}
                        >
                            <h3 style={{ fontSize: "1.1rem", fontWeight: 600 }}>
                                {editingProvider ? "Edit Provider" : "Add Upstream Provider"}
                            </h3>
                            <button
                                onClick={() => setShowModal(false)}
                                style={{
                                    background: "none",
                                    border: "none",
                                    color: "var(--text-muted)",
                                    cursor: "pointer",
                                }}
                            >
                                <X style={{ width: "18px", height: "18px" }} />
                            </button>
                        </div>

                        {error && (
                            <div
                                style={{
                                    padding: "0.65rem 0.85rem",
                                    background: "rgba(244, 63, 94, 0.15)",
                                    border: "1px solid rgba(244, 63, 94, 0.3)",
                                    borderRadius: "6px",
                                    color: "#fb7185",
                                    fontSize: "0.8rem",
                                    marginBottom: "1rem",
                                }}
                            >
                                {error}
                            </div>
                        )}

                        <form onSubmit={handleSave}>
                            {!editingProvider && templates.length > 0 && (
                                <div className="form-group">
                                    <label className="form-label">
                                        {t("providers.add")} — {t("common.optional")}
                                    </label>
                                    <select
                                        className="form-select"
                                        defaultValue=""
                                        onChange={(e) => {
                                            const tmpl = templates.find((x) => x.type === e.target.value);
                                            handleTemplateSelect(tmpl || null);
                                        }}
                                    >
                                        <option value="">— Select template —</option>
                                        {templates.map((tmpl) => (
                                            <option key={tmpl.type} value={tmpl.type}>
                                                {tmpl.name}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                            )}
                            <div className="form-group">
                                <label className="form-label">
                                    {t("common.name")} *
                                </label>
                                <input
                                    className="form-input"
                                    placeholder="e.g. OpenAI Official US-East"
                                    value={name}
                                    onChange={(e) => setName(e.target.value)}
                                    required
                                />
                            </div>

                            {!editingProvider && (
                                <div className="form-group">
                                    <label className="form-label">
                                        {t("providers.type")} *
                                    </label>
                                    <select
                                        className="form-select"
                                        value={type}
                                        onChange={(e) =>
                                            handleTypeChange(e.target.value)
                                        }
                                    >
                                        <option value="openai">
                                            OpenAI Official
                                        </option>
                                        <option value="anthropic">
                                            Anthropic Claude
                                        </option>
                                        <option value="gemini">
                                            Google Gemini
                                        </option>
                                        <option value="openai-compatible">
                                            OpenAI Compatible (vLLM, Ollama)
                                        </option>
                                        <option value="deepseek">
                                            DeepSeek (v4 flash/ V4 pro)
                                        </option>
                                        <option value="kimi">
                                            Kimi / Moonshot (月之暗面)
                                        </option>
                                        <option value="zhipu">智谱 GLM-4</option>
                                        <option value="qwen">通义千问 Qwen</option>
                                        <option value="azure">Azure OpenAI</option>
                                        <option value="bedrock">AWS Bedrock</option>
                                        <option value="qianfan">
                                            百度文心千帆
                                        </option>
                                        <option value="bailian">
                                            阿里百炼 DashScope
                                        </option>
                                        <option value="volcengine">
                                            火山引擎豆包
                                        </option>
                                        <option value="mistral">
                                            Mistral AI
                                        </option>
                                        <option value="cohere">
                                            Cohere
                                        </option>
                                        <option value="ollama">
                                            Ollama (Local)
                                        </option>
                                        <option value="yi">零一万物 Yi</option>
                                        <option value="baichuan">百川 Baichuan</option>
                                        <option value="hunyuan">腾讯混元 Hunyuan</option>
                                        <option value="vertexai">Google Vertex AI</option>
                                    </select>
                                </div>
                            )}

                            {editingProvider && (
                                <div className="form-group">
                                    <label className="form-label">
                                        Status *
                                    </label>
                                    <select
                                        className="form-select"
                                        value={status}
                                        onChange={(e) => setStatus(e.target.value)}
                                    >
                                        <option value="active">Active</option>
                                        <option value="disabled">Disabled</option>
                                    </select>
                                </div>
                            )}

                            <div className="form-group">
                                <label className="form-label">{t("providers.baseUrl")} *</label>
                                <input
                                    className="form-input"
                                    placeholder="https://api.openai.com/v1"
                                    value={baseUrl}
                                    onChange={(e) => setBaseUrl(e.target.value)}
                                    required
                                />
                            </div>

                            <div className="form-group">
                                <label className="form-label">
                                    {t("providers.apiKey")} {editingProvider ? "(Leave blank to keep existing key)" : "*"}
                                </label>
                                <input
                                    type="password"
                                    className="form-input"
                                    placeholder={editingProvider ? "••••••••••••••••" : "sk-..."}
                                    value={apiKey}
                                    onChange={(e) => setApiKey(e.target.value)}
                                    required={!editingProvider}
                                />
                            </div>

                            <div className="form-group">
                                <label className="form-label">
                                    Metadata JSON ({t("common.optional")})
                                </label>
                                <textarea
                                    className="form-input"
                                    rows={3}
                                    placeholder={'{"region":"us-east-1","api_version":"2025-05-01-preview"}'}
                                    value={metadataText}
                                    onChange={(e) => setMetadataText(e.target.value)}
                                />
                                <small className="form-hint">
                                    region (Bedrock/VertexAI), api_version (Azure), project (VertexAI)
                                </small>
                            </div>

                            {!editingProvider && (
                                <div className="form-group" style={{ marginTop: "1rem", padding: "0.75rem", background: "rgba(59, 130, 246, 0.08)", borderRadius: "8px", border: "1px solid rgba(59, 130, 246, 0.2)" }}>
                                    <label className="form-label" style={{ color: "#60a5fa", fontWeight: 600, display: "flex", alignItems: "center", gap: "0.4rem", marginBottom: "0.5rem" }}>
                                        <Zap style={{ width: "14px", height: "14px" }} />
                                        <span>一键自动配置模型目录与 1:1 默认路由</span>
                                    </label>
                                    <p style={{ fontSize: "0.75rem", color: "var(--text-dim)", marginBottom: "0.6rem" }}>
                                        保存后系统将自动为您注册勾选的在线模型，并自动建立 1:1 路由规则，无需手动分步配置：
                                    </p>
                                    <div style={{ display: "flex", flexDirection: "column", gap: "0.4rem" }}>
                                        {templates.find((t) => t.type === type)?.models?.map((m) => (
                                            <label key={m.model_id} style={{ display: "flex", alignItems: "center", gap: "0.5rem", fontSize: "0.8rem", cursor: "pointer", color: "var(--text-main)" }}>
                                                <input
                                                    type="checkbox"
                                                    checked={selectedModels.includes(m.model_id)}
                                                    onChange={(e) => {
                                                        if (e.target.checked) {
                                                            setSelectedModels([...selectedModels, m.model_id]);
                                                        } else {
                                                            setSelectedModels(selectedModels.filter((id) => id !== m.model_id));
                                                        }
                                                    }}
                                                    style={{ accentColor: "#3b82f6" }}
                                                />
                                                <span style={{ fontWeight: 600 }}>{m.model_id}</span>
                                                <span style={{ color: "var(--text-dim)", fontSize: "0.75rem" }}>({m.display_name})</span>
                                            </label>
                                        ))}
                                    </div>
                                </div>
                            )}

                            <div
                                style={{
                                    display: "flex",
                                    justifyContent: "flex-end",
                                    gap: "0.75rem",
                                    marginTop: "1.5rem",
                                }}
                            >
                                <button
                                    type="button"
                                    onClick={() => setShowModal(false)}
                                    className="btn btn-secondary"
                                >
                                    {t("common.cancel")}
                                </button>
                                <button
                                    type="submit"
                                    disabled={submitting}
                                    className="btn btn-primary"
                                >
                                    {submitting
                                        ? "Saving..."
                                        : t("common.save")}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
