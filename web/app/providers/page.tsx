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
    Pencil,
    Zap,
} from "lucide-react";
import {
    PageHeader,
    Card,
    Badge,
    Button,
    Modal,
    EmptyState,
    LoadingSpinner,
    useToast,
} from "../../components/ui";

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
    const [metadataText, setMetadataText] = useState("");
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
                updateModelsForType("openai", tmpls);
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
        setMetadataText(p.metadata ? JSON.stringify(p.metadata, null, 2) : "");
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

        let parsedMetadata: Record<string, any> | undefined = undefined;
        if (metadataText.trim()) {
            try {
                parsedMetadata = JSON.parse(metadataText);
            } catch (err) {
                toast.error("JSON error in metadata formatting");
                return;
            }
        }

        setSubmitting(true);
        try {
            let savedProviderID = "";
            if (editingProvider) {
                const payload: any = {
                    name,
                    base_url: baseUrl,
                    status,
                    metadata: parsedMetadata,
                };
                if (apiKey.trim()) {
                    payload.api_key = apiKey;
                }
                const updated = await api.updateProvider(
                    editingProvider.id,
                    payload,
                );
                savedProviderID = updated.id;
            } else {
                const created = await api.createProvider({
                    name,
                    type,
                    base_url: baseUrl,
                    api_key: apiKey,
                    metadata: parsedMetadata,
                });
                savedProviderID = created.id;
            }

            // Auto-register selected models and 1:1 default routing rules
            if (selectedModels.length > 0 && savedProviderID) {
                for (const modelID of selectedModels) {
                    try {
                        const registeredModel = await api.createModel({
                            provider_id: savedProviderID,
                            provider_model_id: modelID,
                            display_name: modelID,
                            context_window: 128000,
                        });

                        await api.createRoutingRule({
                            match_model: modelID,
                            strategy: "explicit",
                            targets: [
                                {
                                    provider_id: savedProviderID,
                                    model_id: registeredModel.id,
                                    priority: 1,
                                    weight: 100,
                                },
                            ],
                        });
                    } catch (mErr) {
                        console.warn(
                            "Auto-register model/route warning:",
                            mErr,
                        );
                    }
                }
            }

            setShowModal(false);
            fetchProviders();
            toast.success("Saved successfully");
        } catch (err: any) {
            toast.error(err.message || t("providers.error.saveFailed"));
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
            .catch((err: any) => {
                toast.error(err.message || "Delete failed");
            });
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
                    <table
                        style={{
                            width: "100%",
                            borderCollapse: "collapse",
                            textAlign: "left",
                            fontSize: "0.875rem",
                        }}
                    >
                        <thead>
                            <tr
                                style={{
                                    borderBottom: "1px solid var(--border)",
                                    backgroundColor: "var(--surface-sunken)",
                                }}
                            >
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    {t("providers.col.name")}
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    {t("providers.col.type")}
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    {t("providers.col.baseUrl")}
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    {t("providers.col.keyStatus")}
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    {t("providers.col.status")}
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                        textAlign: "right",
                                    }}
                                >
                                    Actions
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {filteredProviders.map((p) => (
                                <tr
                                    key={p.id}
                                    style={{
                                        borderBottom: "1px solid var(--border)",
                                    }}
                                >
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            fontWeight: 600,
                                            color: "var(--foreground)",
                                        }}
                                    >
                                        <div
                                            style={{
                                                display: "flex",
                                                alignItems: "center",
                                                gap: "0.5rem",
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
                                    </td>
                                    <td style={{ padding: "0.9rem 1.25rem" }}>
                                        <span
                                            className="badge badge-neutral"
                                            style={{
                                                textTransform: "uppercase",
                                                fontSize: "0.7rem",
                                            }}
                                        >
                                            {p.type}
                                        </span>
                                    </td>
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            fontFamily: "var(--font-mono)",
                                            fontSize: "0.8rem",
                                            color: "var(--muted-foreground)",
                                        }}
                                    >
                                        {p.base_url}
                                    </td>
                                    <td style={{ padding: "0.9rem 1.25rem" }}>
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
                                                    ? "Encrypted API Key"
                                                    : "No Key Configured"}
                                            </span>
                                        </div>
                                    </td>
                                    <td style={{ padding: "0.9rem 1.25rem" }}>
                                        <Badge
                                            variant={
                                                p.status === "active"
                                                    ? "active"
                                                    : "disabled"
                                            }
                                        >
                                            {p.status}
                                        </Badge>
                                    </td>
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            textAlign: "right",
                                        }}
                                    >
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
                                                Edit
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
                                                Delete
                                            </Button>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </Card>
            )}

            {/* Create/Edit Provider Modal */}
            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title={editingProvider ? "Edit Provider" : t("providers.add")}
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
                                <option value="kimi">Moonshot / Kimi</option>
                                <option value="zhipu">Zhipu GLM</option>
                                <option value="qwen">
                                    Aliyun DashScope Qwen
                                </option>
                                <option value="azure">Azure OpenAI</option>
                                <option value="bedrock">AWS Bedrock</option>
                                <option value="qianfan">Baidu Qianfan</option>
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
