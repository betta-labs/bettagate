"use client";

import React, { useEffect, useMemo, useState } from "react";
import { api, ModelEntity, Provider, ProviderTemplate } from "../../lib/api";
import { Plus, Boxes, Trash2 } from "lucide-react";
import { useToast, PageHeader, EmptyState, Modal } from "../../components/ui";
import { useI18n } from "../../lib/i18n";

function formatPrice(value: number | null | undefined): string {
    if (value === null || value === undefined) return "—";
    return `$${value}`;
}

export default function ModelsPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [models, setModels] = useState<ModelEntity[]>([]);
    const [providers, setProviders] = useState<Provider[]>([]);
    const [templates, setTemplates] = useState<ProviderTemplate[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);

    // Form state — preset selection is separate from the actual model id
    const [providerId, setProviderId] = useState("");
    const [presetModelId, setPresetModelId] = useState(""); // '' | model_id | '__custom__'
    const [providerModelId, setProviderModelId] = useState("");
    const [displayName, setDisplayName] = useState("");
    const [contextWindow, setContextWindow] = useState<number>(128000);
    const [inputPrice, setInputPrice] = useState<number>(0);
    const [outputPrice, setOutputPrice] = useState<number>(0);
    const [submitting, setSubmitting] = useState(false);

    const activeTemplateModels = useMemo(() => {
        const activeP = providers.find((x) => x.id === providerId);
        const tmpl = templates.find((t) => t.type === activeP?.type);
        return tmpl?.models || [];
    }, [providers, templates, providerId]);

    const applyTemplateModel = (mId: string) => {
        for (const tmpl of templates) {
            const found = tmpl.models?.find((x) => x.model_id === mId);
            if (found) {
                setPresetModelId(found.model_id);
                setProviderModelId(found.model_id);
                setDisplayName(found.display_name);
                setContextWindow(found.context_window || 128000);
                setInputPrice(found.default_input_price ?? 0);
                setOutputPrice(found.default_output_price ?? 0);
                return true;
            }
        }
        return false;
    };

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
                const matchedTmpl = tmplRes.find(
                    (t) => t.type === pRes[0].type,
                );
                if (matchedTmpl?.models?.length) {
                    const first = matchedTmpl.models[0];
                    setPresetModelId(first.model_id);
                    setProviderModelId(first.model_id);
                    setDisplayName(first.display_name);
                    setContextWindow(first.context_window || 128000);
                    setInputPrice(first.default_input_price ?? 0);
                    setOutputPrice(first.default_output_price ?? 0);
                }
            }
        } catch (err) {
            console.error(err);
            toast.error(t("common.error"));
        } finally {
            setLoading(false);
        }
    };

    const handleProviderChange = (pId: string) => {
        setProviderId(pId);
        const p = providers.find((x) => x.id === pId);
        if (!p) return;
        const tmpl = templates.find((t) => t.type === p.type);
        if (tmpl?.models?.length) {
            applyTemplateModel(tmpl.models[0].model_id);
        } else {
            setPresetModelId("__custom__");
            setProviderModelId("");
            setDisplayName("");
        }
    };

    const handlePresetChange = (value: string) => {
        if (value === "__custom__") {
            setPresetModelId("__custom__");
            setProviderModelId("");
            return;
        }
        applyTemplateModel(value);
    };

    useEffect(() => {
        loadData();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const openRegisterModal = () => {
        if (providers.length === 0) {
            toast.error(t("models.noProviders"));
            return;
        }
        setShowModal(true);
    };

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!providerId) {
            toast.error(t("models.noProviders"));
            return;
        }
        if (!providerModelId.trim() || !displayName.trim()) {
            toast.error(t("models.fillRequired"));
            return;
        }

        setSubmitting(true);
        try {
            await api.createModel({
                provider_id: providerId,
                provider_model_id: providerModelId.trim(),
                display_name: displayName.trim(),
                context_window: contextWindow,
                input_price: inputPrice,
                output_price: outputPrice,
            });
            setShowModal(false);
            loadData();
            toast.success(t("common.saved"));
        } catch (err: any) {
            toast.error(err.message || t("models.registerFailed"));
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = (id: string, name: string) => {
        if (
            !window.confirm(t("models.deleteConfirm").replace("{name}", name))
        ) {
            return;
        }
        api.deleteModel(id)
            .then(() => {
                loadData();
                toast.success(t("common.deleted"));
            })
            .catch((err: any) => {
                toast.error(err.message || t("common.deleteFailed"));
            });
    };

    const getProviderName = (id: string) => {
        const p = providers.find((x) => x.id === id);
        return p ? p.name : id.slice(0, 8) + "…";
    };

    return (
        <div>
            <PageHeader
                title={t("models.title")}
                subtitle={t("models.subtitle")}
                action={
                    <button
                        onClick={openRegisterModal}
                        className="btn btn-primary"
                        disabled={loading}
                    >
                        <Plus style={{ width: "16px", height: "16px" }} />
                        {t("models.register")}
                    </button>
                }
            />

            {loading ? (
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        textAlign: "center",
                        padding: "3rem 0",
                    }}
                >
                    {t("common.loading")}
                </p>
            ) : models.length === 0 ? (
                <EmptyState
                    icon={<Boxes style={{ width: "32px", height: "32px" }} />}
                    title={t("models.emptyTitle")}
                    description={t("models.emptyDesc")}
                    actionText={
                        providers.length > 0
                            ? t("models.register")
                            : t("models.goProviders")
                    }
                    onAction={
                        providers.length > 0
                            ? openRegisterModal
                            : () => {
                                  window.location.href = "/providers";
                              }
                    }
                />
            ) : (
                <div
                    style={{
                        display: "grid",
                        gridTemplateColumns:
                            "repeat(auto-fill, minmax(280px, 1fr))",
                        gap: "1.25rem",
                    }}
                >
                    {models.map((m) => (
                        <div
                            key={m.id}
                            className="panel"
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
                                    <span
                                        style={{
                                            fontSize: "0.75rem",
                                            fontWeight: 600,
                                            color: "var(--accent)",
                                            background: "var(--info-surface)",
                                            padding: "0.2rem 0.55rem",
                                            borderRadius: "9999px",
                                        }}
                                    >
                                        {getProviderName(m.provider_id)}
                                    </span>
                                    <span className={`badge badge-${m.status}`}>
                                        {m.status}
                                    </span>
                                </div>
                                <h3
                                    style={{
                                        fontSize: "1.1rem",
                                        fontWeight: 600,
                                        marginBottom: "0.25rem",
                                    }}
                                >
                                    {m.display_name}
                                </h3>
                                <p
                                    style={{
                                        fontSize: "0.75rem",
                                        color: "var(--muted-foreground)",
                                        fontFamily: "var(--font-mono)",
                                        marginBottom: "1rem",
                                    }}
                                >
                                    ID: {m.provider_model_id}
                                </p>

                                <div
                                    style={{
                                        background: "var(--surface-sunken)",
                                        borderRadius: "8px",
                                        padding: "0.75rem",
                                        fontSize: "0.8rem",
                                        display: "flex",
                                        flexDirection: "column",
                                        gap: "0.35rem",
                                        border: "1px solid var(--border)",
                                        marginBottom: "1rem",
                                    }}
                                >
                                    <div
                                        style={{
                                            display: "flex",
                                            justifyContent: "space-between",
                                        }}
                                    >
                                        <span
                                            style={{
                                                color: "var(--muted-foreground)",
                                            }}
                                        >
                                            {t("models.contextWindow")}
                                        </span>
                                        <span style={{ fontWeight: 600 }}>
                                            {m.context_window
                                                ? `${(m.context_window / 1000).toFixed(0)}k`
                                                : "—"}
                                        </span>
                                    </div>
                                    <div
                                        style={{
                                            display: "flex",
                                            justifyContent: "space-between",
                                        }}
                                    >
                                        <span
                                            style={{
                                                color: "var(--muted-foreground)",
                                            }}
                                        >
                                            {t("models.inputPrice")}
                                        </span>
                                        <span
                                            style={{
                                                fontWeight: 600,
                                                color: "var(--success)",
                                            }}
                                        >
                                            {formatPrice(m.input_price)}
                                        </span>
                                    </div>
                                    <div
                                        style={{
                                            display: "flex",
                                            justifyContent: "space-between",
                                        }}
                                    >
                                        <span
                                            style={{
                                                color: "var(--muted-foreground)",
                                            }}
                                        >
                                            {t("models.outputPrice")}
                                        </span>
                                        <span
                                            style={{
                                                fontWeight: 600,
                                                color: "var(--warning)",
                                            }}
                                        >
                                            {formatPrice(m.output_price)}
                                        </span>
                                    </div>
                                </div>
                            </div>

                            <div
                                style={{
                                    paddingTop: "0.75rem",
                                    borderTop: "1px solid var(--border)",
                                    display: "flex",
                                    justifyContent: "flex-end",
                                }}
                            >
                                <button
                                    type="button"
                                    onClick={() =>
                                        handleDelete(m.id, m.display_name)
                                    }
                                    className="btn btn-danger"
                                    style={{
                                        padding: "0.3rem 0.6rem",
                                        fontSize: "0.75rem",
                                    }}
                                    title={t("common.delete")}
                                    aria-label={t("common.delete")}
                                >
                                    <Trash2
                                        style={{
                                            width: "14px",
                                            height: "14px",
                                        }}
                                    />
                                </button>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title={t("models.registerTitle")}
            >
                <form onSubmit={handleCreate}>
                    <div className="form-group">
                        <label className="form-label">
                            {t("models.provider")} *
                        </label>
                        <select
                            className="form-select"
                            value={providerId}
                            onChange={(e) =>
                                handleProviderChange(e.target.value)
                            }
                            required
                            disabled={providers.length === 0}
                        >
                            {providers.length === 0 ? (
                                <option value="">
                                    {t("models.noProviders")}
                                </option>
                            ) : (
                                providers.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.name} ({p.type})
                                    </option>
                                ))
                            )}
                        </select>
                    </div>

                    <div className="form-group">
                        <label className="form-label">
                            {t("models.form.modelIdHint")}
                        </label>
                        <select
                            className="form-select"
                            value={presetModelId || "__custom__"}
                            onChange={(e) => handlePresetChange(e.target.value)}
                            style={{ marginBottom: "0.5rem" }}
                        >
                            {activeTemplateModels.map((m) => (
                                <option key={m.model_id} value={m.model_id}>
                                    {m.model_id} ({m.display_name})
                                </option>
                            ))}
                            <option value="__custom__">
                                {t("models.form.customOption")}
                            </option>
                        </select>
                        <input
                            className="form-input"
                            placeholder={t("models.form.customPlaceholder")}
                            value={providerModelId}
                            onChange={(e) => {
                                setProviderModelId(e.target.value);
                                if (presetModelId !== "__custom__") {
                                    setPresetModelId("__custom__");
                                }
                            }}
                            required
                        />
                    </div>

                    <div className="form-group">
                        <label className="form-label">
                            {t("models.displayName")} *
                        </label>
                        <input
                            className="form-input"
                            placeholder="e.g. GPT-4o Standard"
                            value={displayName}
                            onChange={(e) => setDisplayName(e.target.value)}
                            required
                        />
                    </div>

                    <div
                        style={{
                            display: "grid",
                            gridTemplateColumns: "1fr 1fr",
                            gap: "0.75rem",
                        }}
                    >
                        <div className="form-group">
                            <label className="form-label">
                                {t("models.inputPrice")}
                            </label>
                            <input
                                type="number"
                                step="0.01"
                                min="0"
                                className="form-input"
                                value={inputPrice}
                                onChange={(e) =>
                                    setInputPrice(
                                        parseFloat(e.target.value) || 0,
                                    )
                                }
                            />
                        </div>
                        <div className="form-group">
                            <label className="form-label">
                                {t("models.outputPrice")}
                            </label>
                            <input
                                type="number"
                                step="0.01"
                                min="0"
                                className="form-input"
                                value={outputPrice}
                                onChange={(e) =>
                                    setOutputPrice(
                                        parseFloat(e.target.value) || 0,
                                    )
                                }
                            />
                        </div>
                    </div>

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
                            disabled={submitting || providers.length === 0}
                            className="btn btn-primary"
                        >
                            {submitting
                                ? t("common.loading")
                                : t("models.register")}
                        </button>
                    </div>
                </form>
            </Modal>
        </div>
    );
}
