"use client";

import React, { useEffect, useState } from "react";
import { api, getErrorMessage, Provider, ProviderTemplate } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
    Plus,
    Trash2,
    Server,
    Key,
    Lock,
    Pencil,
    RefreshCw,
} from "lucide-react";
import {
    PageHeader,
    Card,
    Button,
    Modal,
    EmptyState,
    LoadingSpinner,
    useToast,
} from "../../components/ui";
import { DataTable, StatusPill } from "../../components/gateway";

export default function ProvidersPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [providers, setProviders] = useState<Provider[]>([]);
    const [templates, setTemplates] = useState<ProviderTemplate[]>([]);
    const [loading, setLoading] = useState(true);
    const [filter, setFilter] = useState("all");
    const [showModal, setShowModal] = useState(false);
    const [editingProvider, setEditingProvider] = useState<Provider | null>(
        null,
    );

    // Form State
    const [name, setName] = useState("");
    const [type, setType] = useState("openai");
    const [baseUrl, setBaseUrl] = useState("https://api.openai.com/v1");
    const [apiKey, setApiKey] = useState("");
    const [status, setStatus] = useState("active");
    const [selectedModels, setSelectedModels] = useState<string[]>([]);
    const [outboundProxy, setOutboundProxy] = useState("");
    const [metadataText, setMetadataText] = useState("");
    const [submitting, setSubmitting] = useState(false);

    const fetchProviders = async () => {
        setLoading(true);
        try {
            const data = await api.getProviders();
            setProviders(data);
        } catch (err: unknown) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    const updateModelsForType = (
        selectedType: string,
        tmplList = templates,
    ) => {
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
        api.getProviderTemplates()
            .then((tmpls) => {
                setTemplates(tmpls);
                const openaiTmpl = tmpls.find((t) => t.type === "openai");
                setSelectedModels(openaiTmpl?.suggested_models ? [...openaiTmpl.suggested_models] : []);
            })
            .catch(() => setTemplates([]));
    }, []);

    useEffect(() => {
        fetchProviders();
    }, []);

    const handleTypeChange = (selectedType: string) => {
        setType(selectedType);
        updateModelsForType(selectedType);
        const tmpl = templates.find((t) => t.type === selectedType);
        if (tmpl) {
            setBaseUrl(tmpl.default_base_url);
        }
    };

    const handleOpenCreateModal = () => {
        setEditingProvider(null);
        setName("");
        setType("openai");
        setBaseUrl("https://api.openai.com/v1");
        setApiKey("");
        setStatus("active");
        setOutboundProxy("");
        setMetadataText("");
        updateModelsForType("openai");
        setShowModal(true);
    };

    const handleOpenEditModal = (p: Provider) => {
        setEditingProvider(p);
        setName(p.name);
        setType(p.type);
        setBaseUrl(p.base_url);
        setApiKey("");
        setStatus(p.status);
        const proxyVal =
            p.metadata && typeof p.metadata.outbound_proxy === "string"
                ? p.metadata.outbound_proxy
                : "";
        setOutboundProxy(proxyVal);
        setMetadataText(p.metadata ? JSON.stringify(p.metadata, null, 2) : "");
        updateModelsForType(p.type);
        setShowModal(true);
    };

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();

        if (!name.trim()) {
            toast.error(t("providers.error.nameRequired"));
            return;
        }

        if (!editingProvider && !apiKey.trim()) {
            toast.error(t("providers.error.keyRequired"));
            return;
        }

        let parsedMetadata: Record<string, unknown> | undefined = undefined;
        if (metadataText.trim()) {
            try {
                parsedMetadata = JSON.parse(metadataText);
            } catch {
                toast.error("JSON error in metadata formatting");
                return;
            }
            if (
                typeof parsedMetadata !== "object" ||
                parsedMetadata === null ||
                Array.isArray(parsedMetadata)
            ) {
                toast.error("Metadata must be a JSON object");
                return;
            }
        }
        const trimmedProxy = outboundProxy.trim();
        if (trimmedProxy) {
            parsedMetadata = { ...(parsedMetadata || {}), outbound_proxy: trimmedProxy };
        } else if (parsedMetadata && "outbound_proxy" in parsedMetadata) {
            const rest = { ...parsedMetadata };
            delete rest.outbound_proxy;
            parsedMetadata = Object.keys(rest).length > 0 ? rest : undefined;
        }

        setSubmitting(true);
        try {
            if (editingProvider) {
                const payload: {
                    name: string;
                    base_url: string;
                    status: string;
                    metadata?: Record<string, unknown>;
                    api_key?: string;
                } = {
                    name,
                    base_url: baseUrl,
                    status,
                    metadata: parsedMetadata,
                };
                if (apiKey.trim()) {
                    payload.api_key = apiKey;
                }
                await api.updateProvider(
                    editingProvider.id,
                    payload,
                );
            } else {
                await api.createProvider({
                    name,
                    type,
                    base_url: baseUrl,
                    api_key: apiKey,
                    metadata: parsedMetadata,
                    selected_models: selectedModels,
                });
            }

            setShowModal(false);
            fetchProviders();
            toast.success("Saved successfully");
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("providers.error.saveFailed")));
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = (id: string, providerName: string) => {
        if (
            !window.confirm(
                `Delete provider "${providerName}"? This cannot be undone.`,
            )
        )
            return;
        api.deleteProvider(id)
            .then(() => {
                fetchProviders();
                toast.success("Deleted successfully");
            })
            .catch((err: unknown) => {
                toast.error(getErrorMessage(err, "Delete failed"));
            });
    };

    const [syncingId, setSyncingId] = useState<string | null>(null);
    const handleQuickSyncModels = async (p: Provider) => {
        setSyncingId(p.id);
        try {
            const res = await api.syncProviderModels(p.id, undefined, true);
            const count = res.imported?.length || 0;
            toast.success(
                count > 0
                    ? `Synced ${count} new model(s) from ${p.name} (${res.source})`
                    : `All models from ${p.name} are already registered (${res.source})`,
            );
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, "Model sync failed"));
        } finally {
            setSyncingId(null);
        }
    };

    const filteredProviders = providers.filter((p) => {
        if (filter === "all") return true;
        return p.status === filter;
    });

    const activeCount = providers.filter((p) => p.status === "active").length;

    return (
        <div>
            <PageHeader
                title={t("providers.title")}
                subtitle={t("providers.subtitle")}
                badge={`${providers.length} Total`}
                action={
                    <Button
                        variant="primary"
                        icon={
                            <Plus style={{ width: "16px", height: "16px" }} />
                        }
                        onClick={handleOpenCreateModal}
                    >
                        {t("providers.add")}
                    </Button>
                }
            />

            {/* Metrics Header */}
            <div
                style={{
                    display: "grid",
                    gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
                    gap: "1rem",
                    marginBottom: "1.75rem",
                    alignItems: "start",
                }}
            >
                <Card>
                    <p
                        style={{
                            fontSize: "0.75rem",
                            textTransform: "uppercase",
                            letterSpacing: "0.05em",
                            color: "var(--muted-foreground)",
                        }}
                    >
                        Active Providers
                    </p>
                    <h3
                        style={{
                            fontSize: "1.75rem",
                            fontWeight: 700,
                            marginTop: "0.2rem",
                            color: "var(--success)",
                        }}
                    >
                        {activeCount}
                    </h3>
                </Card>
                <Card>
                    <p
                        style={{
                            fontSize: "0.75rem",
                            textTransform: "uppercase",
                            letterSpacing: "0.05em",
                            color: "var(--muted-foreground)",
                        }}
                    >
                        Supported Vendors
                    </p>
                    <h3
                        style={{
                            fontSize: "1.75rem",
                            fontWeight: 700,
                            marginTop: "0.2rem",
                            color: "var(--accent)",
                        }}
                    >
                        {templates.length} Preset
                    </h3>
                </Card>
            </div>

            {/* Filter Tabs */}
            <div
                style={{
                    display: "flex",
                    gap: "0.5rem",
                    marginBottom: "1.25rem",
                }}
            >
                {["all", "active", "disabled"].map((f) => (
                    <button
                        key={f}
                        onClick={() => setFilter(f)}
                        style={{
                            padding: "0.4rem 0.9rem",
                            borderRadius: "8px",
                            fontSize: "0.85rem",
                            fontWeight: 500,
                            border: "1px solid var(--border)",
                            backgroundColor:
                                filter === f ? "var(--primary)" : "var(--card)",
                            color:
                                filter === f
                                    ? "var(--primary-foreground)"
                                    : "var(--muted-foreground)",
                            cursor: "pointer",
                        }}
                    >
                        {f === "all"
                            ? "All Providers"
                            : f === "active"
                              ? "Active Only"
                              : "Disabled"}
                    </button>
                ))}
            </div>

            {/* Content Table / Empty State */}
            {loading ? (
                <LoadingSpinner label="Loading providers..." />
            ) : filteredProviders.length === 0 ? (
                <EmptyState
                    icon={<Server style={{ width: "32px", height: "32px" }} />}
                    title={t("providers.empty.title")}
                    description={t("providers.empty.desc")}
                    actionText={t("providers.add")}
                    onAction={handleOpenCreateModal}
                />
            ) : (
                <Card style={{ padding: 0, overflow: "hidden" }}>
                    <DataTable
                        columns={[
                            {
                                key: "name",
                                header: t("providers.col.name"),
                                render: (p: Provider) => (
                                    <div
                                        style={{
                                            display: "flex",
                                            alignItems: "center",
                                            gap: "0.5rem",
                                            fontWeight: 600,
                                        }}
                                    >
                                        <Server
                                            style={{
                                                width: "16px",
                                                height: "16px",
                                                color: "var(--accent)",
                                            }}
                                        />
                                        <span>{p.name}</span>
                                    </div>
                                ),
                            },
                            {
                                key: "type",
                                header: t("providers.col.type"),
                                render: (p: Provider) => (
                                    <StatusPill tone="neutral">
                                        {p.type}
                                    </StatusPill>
                                ),
                            },
                            {
                                key: "baseUrl",
                                header: t("providers.col.baseUrl"),
                                mono: true,
                                render: (p: Provider) => p.base_url,
                            },
                            {
                                key: "keyStatus",
                                header: t("providers.col.keyStatus"),
                                render: (p: Provider) => (
                                    <div
                                        style={{
                                            display: "flex",
                                            alignItems: "center",
                                            gap: "0.35rem",
                                            color: p.has_api_key
                                                ? "var(--success)"
                                                : "var(--warning)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {p.has_api_key ? (
                                            <Lock
                                                style={{
                                                    width: "13px",
                                                    height: "13px",
                                                }}
                                            />
                                        ) : (
                                            <Key
                                                style={{
                                                    width: "13px",
                                                    height: "13px",
                                                }}
                                            />
                                        )}
                                        <span>
                                            {p.has_api_key
                                                ? t("providers.keyConfigured")
                                                : t("providers.noKey")}
                                        </span>
                                    </div>
                                ),
                            },
                            {
                                key: "status",
                                header: t("providers.col.status"),
                                render: (p: Provider) => (
                                    <StatusPill
                                        tone={
                                            p.status === "active"
                                                ? "success"
                                                : p.status === "unhealthy"
                                                  ? "warning"
                                                  : "neutral"
                                        }
                                        dot={p.status === "active"}
                                    >
                                        {p.status}
                                    </StatusPill>
                                ),
                            },
                            {
                                key: "actions",
                                header: t("common.actions"),
                                align: "right",
                                render: (p: Provider) => (
                                    <div
                                        style={{
                                            display: "flex",
                                            justifyContent: "flex-end",
                                            gap: "0.4rem",
                                        }}
                                    >
                                        <Button
                                            variant="ghost"
                                            icon={
                                                <RefreshCw
                                                    style={{
                                                        width: "14px",
                                                        height: "14px",
                                                    }}
                                                />
                                            }
                                            loading={syncingId === p.id}
                                            onClick={() =>
                                                void handleQuickSyncModels(p)
                                            }
                                        >
                                            {t("models.discover")}
                                        </Button>
                                        <Button
                                            variant="ghost"
                                            icon={
                                                <Pencil
                                                    style={{
                                                        width: "14px",
                                                        height: "14px",
                                                    }}
                                                />
                                            }
                                            onClick={() =>
                                                handleOpenEditModal(p)
                                            }
                                        >
                                            {t("providers.edit")}
                                        </Button>
                                        <Button
                                            variant="danger"
                                            icon={
                                                <Trash2
                                                    style={{
                                                        width: "14px",
                                                        height: "14px",
                                                    }}
                                                />
                                            }
                                            onClick={() =>
                                                handleDelete(p.id, p.name)
                                            }
                                        >
                                            {t("common.delete")}
                                        </Button>
                                    </div>
                                ),
                            },
                        ]}
                        data={filteredProviders}
                        rowKey={(p) => p.id}
                    />
                </Card>
            )}

            {/* Create/Edit Provider Modal */}
            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title={
                    editingProvider
                        ? t("providers.editModalTitle")
                        : t("providers.add")
                }
                maxWidth="600px"
            >
                <form
                    onSubmit={handleSubmit}
                    style={{
                        display: "flex",
                        flexDirection: "column",
                        gap: "1rem",
                    }}
                >
                    {!editingProvider && templates.length > 0 && (
                        <div>
                            <label
                                style={{
                                    fontSize: "0.8rem",
                                    fontWeight: 600,
                                    color: "var(--muted-foreground)",
                                    display: "block",
                                    marginBottom: "0.4rem",
                                }}
                            >
                                Provider Preset Template
                            </label>
                            <div
                                style={{
                                    display: "grid",
                                    gridTemplateColumns:
                                        "repeat(auto-fill, minmax(130px, 1fr))",
                                    gap: "0.4rem",
                                    maxHeight: "120px",
                                    overflowY: "auto",
                                    padding: "0.3rem",
                                    border: "1px solid var(--border)",
                                    borderRadius: "8px",
                                }}
                            >
                                {templates.map((tmpl) => (
                                    <button
                                        type="button"
                                        key={tmpl.type}
                                        onClick={() =>
                                            handleTemplateSelect(tmpl)
                                        }
                                        style={{
                                            padding: "0.4rem 0.6rem",
                                            borderRadius: "6px",
                                            border: "1px solid",
                                            borderColor:
                                                type === tmpl.type
                                                    ? "var(--accent)"
                                                    : "var(--border)",
                                            backgroundColor:
                                                type === tmpl.type
                                                    ? "var(--info-surface)"
                                                    : "transparent",
                                            color:
                                                type === tmpl.type
                                                    ? "var(--accent)"
                                                    : "var(--foreground)",
                                            fontSize: "0.75rem",
                                            fontWeight: 500,
                                            textAlign: "center",
                                            cursor: "pointer",
                                        }}
                                    >
                                        {tmpl.name}
                                    </button>
                                ))}
                            </div>
                        </div>
                    )}

                    <div
                        style={{
                            display: "grid",
                            gridTemplateColumns: "1fr 1fr",
                            gap: "1rem",
                        }}
                    >
                        <div>
                            <label
                                style={{
                                    fontSize: "0.8rem",
                                    fontWeight: 600,
                                    color: "var(--muted-foreground)",
                                    display: "block",
                                    marginBottom: "0.3rem",
                                }}
                            >
                                {t("providers.form.name")}
                            </label>
                            <input
                                type="text"
                                className="input"
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                                placeholder="e.g. Primary DeepSeek API"
                                required
                            />
                        </div>
                        <div>
                            <label
                                style={{
                                    fontSize: "0.8rem",
                                    fontWeight: 600,
                                    color: "var(--muted-foreground)",
                                    display: "block",
                                    marginBottom: "0.3rem",
                                }}
                            >
                                {t("providers.form.type")}
                            </label>
                            <select
                                className="input"
                                value={type}
                                onChange={(e) =>
                                    handleTypeChange(e.target.value)
                                }
                                disabled={!!editingProvider}
                            >
                                <option value="openai">OpenAI</option>
                                <option value="deepseek">DeepSeek</option>
                                <option value="anthropic">
                                    Anthropic Claude
                                </option>
                                <option value="gemini">Google Gemini</option>
                                <option value="vertexai">Google Vertex AI</option>
                                <option value="kimi">Moonshot / Kimi</option>
                                <option value="zhipu">Zhipu GLM</option>
                                <option value="qwen">
                                    Aliyun DashScope Qwen
                                </option>
                                <option value="volcengine">
                                    Volcengine Doubao (Ark)
                                </option>
                                <option value="mistral">Mistral AI</option>
                                <option value="cohere">Cohere</option>
                                <option value="ollama">Ollama Local</option>
                                <option value="openai-compatible">
                                    OpenAI Compatible (xAI / vLLM / SiliconFlow)
                                </option>
                                <option value="azure">Azure OpenAI</option>
                                <option value="bedrock">AWS Bedrock</option>
                                <option value="qianfan">Baidu Qianfan</option>
                                <option value="bailian">Alibaba Bailian</option>
                                <option value="yi">01.AI (Yi)</option>
                                <option value="baichuan">Baichuan</option>
                                <option value="hunyuan">Tencent Hunyuan</option>
                            </select>
                        </div>
                    </div>

                    <div>
                        <label
                            style={{
                                fontSize: "0.8rem",
                                fontWeight: 600,
                                color: "var(--muted-foreground)",
                                display: "block",
                                marginBottom: "0.3rem",
                            }}
                        >
                            {t("providers.form.baseUrl")}
                        </label>
                        <input
                            type="text"
                            className="input"
                            value={baseUrl}
                            onChange={(e) => setBaseUrl(e.target.value)}
                            placeholder="https://api.openai.com/v1"
                            required
                        />
                    </div>

                    <div>
                        <label
                            style={{
                                fontSize: "0.8rem",
                                fontWeight: 600,
                                color: "var(--muted-foreground)",
                                display: "block",
                                marginBottom: "0.3rem",
                            }}
                        >
                            {t("providers.form.apiKey")}
                            <span
                                style={{
                                    fontSize: "0.75rem",
                                    fontWeight: 400,
                                    color: "var(--muted-foreground)",
                                    marginLeft: "0.4rem",
                                }}
                            >
                                (Supports multi-key pool: sk-1, sk-2)
                            </span>
                        </label>
                        <input
                            type="password"
                            className="input"
                            value={apiKey}
                            onChange={(e) => setApiKey(e.target.value)}
                            placeholder={
                                editingProvider
                                    ? "Leave blank to keep existing encrypted key"
                                    : "sk-..."
                            }
                        />
                    </div>

                    <div>
                        <label
                            style={{
                                fontSize: "0.8rem",
                                fontWeight: 600,
                                color: "var(--muted-foreground)",
                                display: "block",
                                marginBottom: "0.3rem",
                            }}
                        >
                            {t("providers.form.outboundProxy")}
                            <span
                                style={{
                                    fontSize: "0.75rem",
                                    fontWeight: 400,
                                    color: "var(--muted-foreground)",
                                    marginLeft: "0.4rem",
                                }}
                            >
                                ({t("providers.form.outboundProxyHint")})
                            </span>
                        </label>
                        <input
                            type="text"
                            className="input"
                            value={outboundProxy}
                            onChange={(e) => setOutboundProxy(e.target.value)}
                            placeholder="http://proxy.corp:8080 or socks5://127.0.0.1:1080"
                        />
                    </div>

                    <div
                        style={{
                            display: "flex",
                            justifyContent: "flex-end",
                            gap: "0.75rem",
                            marginTop: "0.5rem",
                        }}
                    >
                        <Button
                            type="button"
                            variant="ghost"
                            onClick={() => setShowModal(false)}
                        >
                            Cancel
                        </Button>
                        <Button
                            type="submit"
                            variant="primary"
                            loading={submitting}
                        >
                            {editingProvider
                                ? "Save Changes"
                                : t("providers.add")}
                        </Button>
                    </div>
                </form>
            </Modal>
        </div>
    );
}
