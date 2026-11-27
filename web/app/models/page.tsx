"use client";

import React, { useEffect, useMemo, useState } from "react";
import { api, DiscoveredModel, getErrorMessage, ModelEntity, Provider, ProviderTemplate } from "../../lib/api";
import { Plus, Boxes, Trash2, RefreshCw, Check } from "lucide-react";
import { useToast, PageHeader, EmptyState, Modal, Button } from "../../components/ui";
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

    // Discover & Sync Modal state
    const [showDiscoverModal, setShowDiscoverModal] = useState(false);
    const [discoverProviderId, setDiscoverProviderId] = useState("");
    const [discovering, setDiscovering] = useState(false);
    const [discoveredModels, setDiscoveredModels] = useState<DiscoveredModel[]>([]);
    const [discoverSource, setDiscoverSource] = useState("");
    const [discoverWarning, setDiscoverWarning] = useState("");
    const [selectedSyncIds, setSelectedSyncIds] = useState<string[]>([]);
    const [syncing, setSyncing] = useState(false);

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

    const runDiscovery = async (pId: string) => {
        if (!pId) return;
        setDiscovering(true);
        setDiscoverWarning("");
        try {
            const res = await api.discoverProviderModels(pId);
            setDiscoveredModels(res.data || []);
            setDiscoverSource(res.source || "");
            setDiscoverWarning(res.warning || "");
            const freshIds = (res.data || [])
                .filter((m) => !m.already_registered)
                .map((m) => m.id);
            setSelectedSyncIds(freshIds);
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.error")));
            setDiscoveredModels([]);
        } finally {
            setDiscovering(false);
        }
    };

    const openDiscoverModal = () => {
        if (providers.length === 0) {
            toast.error(t("models.noProviders"));
            return;
        }
        const initialId = discoverProviderId || providerId || providers[0].id;
        setDiscoverProviderId(initialId);
        setShowDiscoverModal(true);
        void runDiscovery(initialId);
    };

    const toggleSyncModel = (id: string) => {
        setSelectedSyncIds((prev) =>
            prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
        );
    };

    const handleSyncSelected = async () => {
        if (!discoverProviderId || selectedSyncIds.length === 0) return;
        setSyncing(true);
        try {
            const res = await api.syncProviderModels(discoverProviderId, selectedSyncIds, true);
            toast.success(`Imported ${res.imported?.length || 0} model(s)`);
            setShowDiscoverModal(false);
            await loadData();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("models.registerFailed")));
        } finally {
            setSyncing(false);
        }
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
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("models.registerFailed")));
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
            .catch((err: unknown) => {
                toast.error(getErrorMessage(err, t("common.deleteFailed")));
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
                    <div style={{ display: "flex", gap: "0.5rem" }}>
                        <Button
                            variant="secondary"
                            icon={<RefreshCw style={{ width: "15px", height: "15px" }} />}
                            onClick={openDiscoverModal}
                            disabled={loading || providers.length === 0}
                        >
                            {t("models.discover")}
                        </Button>
                        <button
                            onClick={openRegisterModal}
                            className="btn btn-primary"
                            disabled={loading}
                        >
                            <Plus style={{ width: "16px", height: "16px" }} />
                            {t("models.register")}
                        </button>
                    </div>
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
                            "repeat(auto-fill, minmax(290px, 1fr))",
                        gap: "1.25rem",
                        alignItems: "stretch",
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
                                padding: "1.25rem",
                            }}
                        >
                            <div>
                                <div
                                    style={{
                                        display: "flex",
                                        justifyContent: "space-between",
                                        alignItems: "center",
                                        marginBottom: "0.75rem",
                                    }}
                                >
                                    <span
                                        style={{
                                            fontSize: "0.75rem",
                                            fontFamily: "var(--font-mono)",
                                            fontWeight: 600,
                                            color: "var(--accent)",
                                            background: "var(--info-surface)",
                                            padding: "0.15rem 0.5rem",
                                            borderRadius: "4px",
                                            border: "1px solid var(--border)",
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
                                        fontSize: "1.05rem",
                                        fontWeight: 600,
                                        marginBottom: "0.2rem",
                                        color: "var(--foreground)",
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
                                        display: "flex",
                                        flexDirection: "column",
                                        gap: "0.45rem",
                                        fontSize: "0.8rem",
                                        padding: "0.75rem 0",
                                        borderTop: "1px solid var(--border)",
                                        borderBottom: "1px solid var(--border)",
                                        marginBottom: "0.75rem",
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
                                        <span style={{ fontWeight: 600, fontFamily: "var(--font-mono)" }}>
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
                                                fontFamily: "var(--font-mono)",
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
                                                fontFamily: "var(--font-mono)",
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
                                    display: "flex",
                                    justifyContent: "flex-end",
                                    alignItems: "center",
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
                                        display: "inline-flex",
                                        alignItems: "center",
                                        gap: "0.3rem",
                                    }}
                                    title={t("common.delete")}
                                    aria-label={t("common.delete")}
                                >
                                    <Trash2
                                        style={{
                                            width: "13px",
                                            height: "13px",
                                        }}
                                    />
                                    {t("common.delete")}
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

            {/* Discover & Sync Live Upstream Models Modal */}
            <Modal
                isOpen={showDiscoverModal}
                onClose={() => setShowDiscoverModal(false)}
                title={t("models.discoverTitle")}
                maxWidth="640px"
            >
                <div style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <div style={{ display: "flex", gap: "0.75rem", alignItems: "flex-end" }}>
                        <div style={{ flex: 1 }}>
                            <label className="form-label">{t("models.provider")}</label>
                            <select
                                className="form-select"
                                value={discoverProviderId}
                                onChange={(e) => {
                                    setDiscoverProviderId(e.target.value);
                                    void runDiscovery(e.target.value);
                                }}
                            >
                                {providers.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.name} ({p.type})
                                    </option>
                                ))}
                            </select>
                        </div>
                        <Button
                            type="button"
                            variant="secondary"
                            icon={<RefreshCw style={{ width: "14px", height: "14px" }} />}
                            loading={discovering}
                            onClick={() => void runDiscovery(discoverProviderId)}
                        >
                            {t("models.fetchLive")}
                        </Button>
                    </div>

                    {discoverSource && (
                        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", fontSize: "0.78rem", color: "var(--muted-foreground)" }}>
                            <span>
                                Source:{" "}
                                <strong style={{ color: discoverSource === "upstream" ? "var(--success)" : "var(--foreground)" }}>
                                    {discoverSource === "upstream" ? t("models.sourceUpstream") : t("models.sourceFallback")}
                                </strong>
                                {" "}({discoveredModels.length})
                            </span>
                            <button
                                type="button"
                                className="btn btn-secondary"
                                style={{ padding: "0.2rem 0.6rem", fontSize: "0.75rem" }}
                                onClick={() =>
                                    setSelectedSyncIds(
                                        discoveredModels.filter((m) => !m.already_registered).map((m) => m.id),
                                    )
                                }
                            >
                                {t("models.selectAllNew")}
                            </button>
                        </div>
                    )}

                    {discoverWarning && (
                        <p style={{ fontSize: "0.75rem", color: "var(--warning)", margin: 0 }}>
                            Upstream /models fallback note: {discoverWarning}
                        </p>
                    )}

                    <div
                        style={{
                            maxHeight: "320px",
                            overflowY: "auto",
                            border: "1px solid var(--border)",
                            borderRadius: "6px",
                        }}
                    >
                        {discovering ? (
                            <p style={{ padding: "2rem", textAlign: "center", color: "var(--muted-foreground)" }}>
                                {t("common.loading")}
                            </p>
                        ) : discoveredModels.length === 0 ? (
                            <p style={{ padding: "2rem", textAlign: "center", color: "var(--muted-foreground)" }}>
                                No models returned.
                            </p>
                        ) : (
                            discoveredModels.map((m) => {
                                const checked = selectedSyncIds.includes(m.id);
                                return (
                                    <label
                                        key={m.id}
                                        style={{
                                            display: "flex",
                                            alignItems: "center",
                                            justifyContent: "space-between",
                                            padding: "0.55rem 0.85rem",
                                            borderBottom: "1px solid var(--border)",
                                            cursor: m.already_registered ? "default" : "pointer",
                                            opacity: m.already_registered ? 0.6 : 1,
                                            gap: "0.75rem",
                                        }}
                                    >
                                        <div style={{ display: "flex", alignItems: "center", gap: "0.6rem", minWidth: 0 }}>
                                            <input
                                                type="checkbox"
                                                checked={m.already_registered || checked}
                                                disabled={m.already_registered}
                                                onChange={() => toggleSyncModel(m.id)}
                                            />
                                            <div style={{ minWidth: 0 }}>
                                                <div style={{ fontFamily: "var(--font-mono)", fontSize: "0.82rem", fontWeight: 600 }}>
                                                    {m.id}
                                                </div>
                                                {m.display_name && m.display_name !== m.id && (
                                                    <div style={{ fontSize: "0.72rem", color: "var(--muted-foreground)" }}>
                                                        {m.display_name}
                                                    </div>
                                                )}
                                            </div>
                                        </div>
                                        <div style={{ display: "flex", alignItems: "center", gap: "0.5rem", flexShrink: 0, fontSize: "0.72rem", fontFamily: "var(--font-mono)", color: "var(--muted-foreground)" }}>
                                            {(m.input_price || m.output_price) ? (
                                                <span>${m.input_price ?? 0} / ${m.output_price ?? 0}</span>
                                            ) : null}
                                            {m.already_registered && (
                                                <span className="badge badge-active" style={{ display: "inline-flex", alignItems: "center", gap: "0.2rem" }}>
                                                    <Check style={{ width: "11px", height: "11px" }} />
                                                    {t("models.alreadyRegistered")}
                                                </span>
                                            )}
                                        </div>
                                    </label>
                                );
                            })
                        )}
                    </div>

                    <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.75rem" }}>
                        <Button type="button" variant="ghost" onClick={() => setShowDiscoverModal(false)}>
                            {t("common.cancel")}
                        </Button>
                        <Button
                            type="button"
                            variant="primary"
                            loading={syncing}
                            disabled={selectedSyncIds.length === 0 || discovering}
                            onClick={() => void handleSyncSelected()}
                        >
                            {t("models.importSelected")} ({selectedSyncIds.length})
                        </Button>
                    </div>
                </div>
            </Modal>
        </div>
    );
}
