"use client";

import React, { useCallback, useEffect, useMemo, useState } from "react";
import {
    api,
    getErrorMessage,
    ModelEntity,
    RoutingRule,
    RoutingStrategy,
    Provider,
    RouteTarget,
    ProviderTemplate,
} from "../../lib/api";
import {
    Plus,
    GitFork,
    Trash2,
    Pencil,
    X,
} from "lucide-react";
import { useToast } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";

export default function RoutingRulesPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [rules, setRules] = useState<RoutingRule[]>([]);
    const [providers, setProviders] = useState<Provider[]>([]);
    const [templates, setTemplates] = useState<ProviderTemplate[]>([]);
    const [models, setModels] = useState<ModelEntity[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [editingRule, setEditingRule] = useState<RoutingRule | null>(null);

    // Form State
    const [matchModel, setMatchModel] = useState("deepseek-v4-pro");
    const [strategy, setStrategy] = useState<RoutingStrategy>("failover");
    const [ruleStatus, setRuleStatus] = useState<"active" | "disabled">("active");
    const [targets, setTargets] = useState<RouteTarget[]>([
        {
            provider_id: "",
            model_id: "deepseek-v4-pro",
            priority: 1,
            weight: 100,
        },
    ]);
    const [conditionsText, setConditionsText] = useState<string[]>([""]);
    const [submitting, setSubmitting] = useState(false);

    const modelOptions = useMemo(() => {
        const set = new Set<string>();
        for (const m of models) {
            if (m.provider_model_id) set.add(m.provider_model_id);
        }
        for (const tmpl of templates) {
            for (const s of tmpl.suggested_models || []) {
                set.add(s);
            }
        }
        if (set.size === 0) {
            set.add("gpt-5.2");
            set.add("claude-sonnet-5.5");
            set.add("deepseek-v4-pro");
        }
        return Array.from(set);
    }, [models, templates]);

    const loadData = useCallback(async () => {
        setLoading(true);
        try {
            const [rRes, pRes, tmplRes, mRes] = await Promise.all([
                api.getRoutingRules(),
                api.getProviders(),
                api.getProviderTemplates().catch(() => []),
                api.getModels().catch(() => []),
            ]);
            setRules(rRes);
            setProviders(pRes);
            setTemplates(tmplRes);
            setModels(mRes);
            if (pRes.length > 0) {
                const p = pRes[0];
                const tmpl = tmplRes.find((tm) => tm.type === p.type);
                const defaultMId =
                    mRes[0]?.provider_model_id ||
                    tmpl?.models?.[0]?.model_id ||
                    "deepseek-v4-pro";
                setTargets((prev) =>
                    prev[0]?.provider_id
                        ? prev
                        : [
                              {
                                  provider_id: p.id,
                                  model_id: defaultMId,
                                  priority: 1,
                                  weight: 100,
                              },
                          ],
                );
            }
        } catch (err: unknown) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        void loadData();
    }, [loadData]);

    const addTargetRow = () => {
        const nextPriority = targets.length + 1;
        const defaultProv = providers[0]?.id || "";
        const p = providers[0];
        const tmpl = templates.find((t) => t.type === p?.type);
        const defaultModel = tmpl?.models?.[0]?.model_id || "";
        setTargets([
            ...targets,
            {
                provider_id: defaultProv,
                model_id: defaultModel,
                priority: nextPriority,
                weight: 100,
            },
        ]);
        setConditionsText([...conditionsText, ""]);
    };

    const removeTargetRow = (index: number) => {
        if (targets.length <= 1) return;
        setTargets(targets.filter((_, i) => i !== index));
        setConditionsText(conditionsText.filter((_, i) => i !== index));
    };

    const updateTargetField = (
        index: number,
        field: keyof RouteTarget,
        val: string | number,
    ) => {
        const newTargets = [...targets];
        newTargets[index] = { ...newTargets[index], [field]: val };
        setTargets(newTargets);
    };

    const openCreateModal = () => {
        setEditingRule(null);
        const defaultM = modelOptions[0] || "deepseek-v4-pro";
        setMatchModel(defaultM);
        setStrategy("failover");
        setRuleStatus("active");
        const pId = providers[0]?.id || "";
        setTargets([{ provider_id: pId, model_id: defaultM, priority: 1, weight: 100 }]);
        setConditionsText([""]);
        setShowModal(true);
    };

    const openEditModal = (rule: RoutingRule) => {
        setEditingRule(rule);
        setMatchModel(rule.match_model);
        setStrategy(rule.strategy);
        setRuleStatus(rule.status === "disabled" ? "disabled" : "active");
        setTargets(rule.targets.map((tgt) => ({ ...tgt })));
        setConditionsText(
            rule.targets.map((tgt) =>
                tgt.conditions && Object.keys(tgt.conditions).length > 0
                    ? JSON.stringify(tgt.conditions)
                    : "",
            ),
        );
        setShowModal(true);
    };

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!matchModel || targets.some((tgt) => !tgt.provider_id || !tgt.model_id)) {
            toast.error(
                t("routing.fillRequired"),
            );
            return;
        }

        setSubmitting(true);
        try {
            const parsedTargets = targets.map((tgt, i) => {
                const raw = (conditionsText[i] || "").trim();
                let conditions: Record<string, string> | undefined;
                if (raw) {
                    const parsed = JSON.parse(raw);
                    if (
                        parsed &&
                        typeof parsed === "object" &&
                        !Array.isArray(parsed)
                    ) {
                        conditions = parsed as Record<string, string>;
                    }
                }
                return { ...tgt, conditions };
            });
            if (editingRule) {
                await api.updateRoutingRule(editingRule.id, {
                    organization_id: editingRule.organization_id,
                    match_model: matchModel,
                    strategy,
                    status: ruleStatus,
                    targets: parsedTargets,
                });
            } else {
                await api.createRoutingRule({
                    match_model: matchModel,
                    strategy,
                    targets: parsedTargets,
                });
            }
            setEditingRule(null);
            setShowModal(false);
            setConditionsText([""]);
            void loadData();
            toast.success(t("common.saved"));
        } catch (err: unknown) {
            toast.error(
                getErrorMessage(err, t("routing.createFailed")),
            );
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = (id: string, model: string) => {
        if (
            !window.confirm(
                t("routing.deleteConfirm").replace("{model}", model),
            )
        )
            return;
        api.deleteRoutingRule(id)
            .then(() => {
                void loadData();
                toast.success(t("common.deleted"));
            })
            .catch((err: unknown) => {
                toast.error(getErrorMessage(err, t("common.deleteFailed")));
            });
    };

    const getProviderName = (id: string) => {
        const found = providers.find((p) => p.id === id);
        return found ? `${found.name} (${found.type})` : id;
    };

    return (
        <div>
            <PageHeader
                title={t("routing.title")}
                subtitle={t("routing.subtitle")}
                action={
                    <button
                        onClick={openCreateModal}
                        className="btn btn-primary"
                    >
                        <Plus style={{ width: "16px", height: "16px" }} />
                        {t("routing.create")}
                    </button>
                }
            />

            {/* Rules Cards List */}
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
            ) : rules.length === 0 ? (
                <div
                    className="panel"
                    style={{
                        padding: "3rem",
                        textAlign: "center",
                        color: "var(--muted-foreground)",
                    }}
                >
                    <GitFork
                        style={{
                            width: "36px",
                            height: "36px",
                            margin: "0 auto 1rem auto",
                            color: "var(--muted-foreground)",
                        }}
                    />
                    <p style={{ fontSize: "0.95rem", fontWeight: 500 }}>
                        {t("routing.empty")}
                    </p>
                    <p
                        style={{
                            fontSize: "0.8rem",
                            color: "var(--muted-foreground)",
                            marginTop: "0.25rem",
                        }}
                    >
                        {t("routing.emptyHint")}
                    </p>
                </div>
            ) : (
                <div
                    style={{
                        display: "flex",
                        flexDirection: "column",
                        gap: "1.25rem",
                    }}
                >
                    {rules.map((rule) => (
                        <div key={rule.id} className="panel">
                            <div
                                style={{
                                    display: "flex",
                                    justifyContent: "space-between",
                                    alignItems: "center",
                                    marginBottom: "1rem",
                                }}
                            >
                                <div
                                    style={{
                                        display: "flex",
                                        alignItems: "center",
                                        gap: "0.75rem",
                                    }}
                                >
                                    <div
                                        style={{
                                            padding: "0.5rem",
                                            borderRadius: "8px",
                                            background: "var(--info-surface)",
                                            color: "var(--accent)",
                                        }}
                                    >
                                        <GitFork
                                            style={{
                                                width: "18px",
                                                height: "18px",
                                            }}
                                        />
                                    </div>
                                    <div>
                                        <h3
                                            style={{
                                                fontSize: "1.1rem",
                                                fontWeight: 600,
                                            }}
                                        >
                                            <code
                                                style={{
                                                    color: "var(--accent)",
                                                }}
                                            >
                                                {rule.match_model}
                                            </code>
                                        </h3>
                                        <span
                                            style={{
                                                fontSize: "0.75rem",
                                                color: "var(--muted-foreground)",
                                            }}
                                        >
                                            {t("routing.strategy")}: {rule.strategy}
                                        </span>
                                    </div>
                                </div>
                                <div
                                    style={{
                                        display: "flex",
                                        alignItems: "center",
                                        gap: "0.75rem",
                                    }}
                                >
                                    <span
                                        className={`badge badge-${rule.status}`}
                                    >
                                        {rule.status}
                                    </span>
                                    <button
                                        onClick={() => openEditModal(rule)}
                                        className="btn btn-secondary"
                                        style={{
                                            padding: "0.3rem 0.6rem",
                                            fontSize: "0.75rem",
                                        }}
                                    >
                                        <Pencil
                                            style={{
                                                width: "14px",
                                                height: "14px",
                                            }}
                                        />
                                    </button>
                                    <button
                                        onClick={() =>
                                            handleDelete(
                                                rule.id,
                                                rule.match_model,
                                            )
                                        }
                                        className="btn btn-danger"
                                        style={{
                                            padding: "0.3rem 0.6rem",
                                            fontSize: "0.75rem",
                                        }}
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

                            {/* Target Stack */}
                            <div
                                style={{
                                    background: "var(--surface-sunken)",
                                    borderRadius: "8px",
                                    padding: "0.75rem 1rem",
                                    border: "1px solid var(--border)",
                                }}
                            >
                                <p
                                    style={{
                                        fontSize: "0.75rem",
                                        color: "var(--muted-foreground)",
                                        marginBottom: "0.5rem",
                                        fontWeight: 500,
                                    }}
                                >
                                    {t("routing.resolutionOrder")}:
                                </p>
                                <div
                                    style={{
                                        display: "flex",
                                        flexDirection: "column",
                                        gap: "0.5rem",
                                    }}
                                >
                                    {rule.targets.map((target, idx) => (
                                        <div
                                            key={idx}
                                            style={{
                                                display: "flex",
                                                alignItems: "center",
                                                justifyContent: "space-between",
                                                padding: "0.5rem 0.75rem",
                                                borderRadius: "6px",
                                                background:
                                                    "var(--surface-sunken)",
                                                fontSize: "0.85rem",
                                            }}
                                        >
                                            <div
                                                style={{
                                                    display: "flex",
                                                    alignItems: "center",
                                                    gap: "0.75rem",
                                                }}
                                            >
                                                <span
                                                    style={{
                                                        fontSize: "0.75rem",
                                                        fontWeight: 700,
                                                        color: "var(--warning)",
                                                        background:
                                                            "var(--warning-surface)",
                                                        padding:
                                                            "0.15rem 0.5rem",
                                                        borderRadius: "4px",
                                                    }}
                                                >
                                                    P{target.priority}
                                                </span>
                                                <span
                                                    style={{ fontWeight: 600 }}
                                                >
                                                    {getProviderName(
                                                        target.provider_id,
                                                    )}
                                                </span>
                                                <span
                                                    style={{
                                                        color: "var(--muted-foreground)",
                                                        fontFamily:
                                                            "var(--font-mono)",
                                                        fontSize: "0.75rem",
                                                    }}
                                                >
                                                    &rarr; {target.model_id}
                                                </span>
                                            </div>
                                            <div
                                                style={{
                                                    fontSize: "0.75rem",
                                                    color: "var(--muted-foreground)",
                                                }}
                                            >
                                                <span>
                                                    {t("routing.weight")}: {target.weight || 100}
                                                </span>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            {/* Modal */}
            {showModal && (
                <div
                    style={{
                        position: "fixed",
                        top: 0,
                        left: 0,
                        right: 0,
                        bottom: 0,
                        backgroundColor: "oklch(0.15 0.01 60 / 0.45)",
                        backdropFilter: "blur(2px)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                        zIndex: 100,
                    }}
                >
                    <div
                        style={{
                            backgroundColor: "var(--card)",
                            border: "1px solid var(--border)",
                            borderRadius: "12px",
                            width: "560px",
                            padding: "1.75rem",
                            maxHeight: "90vh",
                            overflowY: "auto",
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
                                {editingRule ? t("routing.editRule") : t("routing.createModalTitle")}
                            </h3>
                            <button
                                onClick={() => setShowModal(false)}
                                style={{
                                    background: "none",
                                    border: "none",
                                    color: "var(--muted-foreground)",
                                    cursor: "pointer",
                                }}
                            >
                                <X style={{ width: "18px", height: "18px" }} />
                            </button>
                        </div>

                        <form onSubmit={handleCreate}>
                            <div className="form-group">
                                <label className="form-label">
                                    {t("routing.form.matchAliasHint")}
                                </label>
                                <div style={{ display: "flex", gap: "0.5rem" }}>
                                    <select
                                        className="form-select"
                                        style={{ flex: 1 }}
                                        value={
                                            modelOptions.includes(matchModel)
                                                ? matchModel
                                                : "custom"
                                        }
                                        onChange={(e) => {
                                            if (e.target.value !== "custom")
                                                setMatchModel(e.target.value);
                                        }}
                                    >
                                        {modelOptions.map((mId) => (
                                            <option key={mId} value={mId}>
                                                {mId}
                                            </option>
                                        ))}
                                        <option value="custom">
                                            {t("models.form.customOption")}
                                        </option>
                                    </select>
                                    <input
                                        className="form-input"
                                        style={{ flex: 1 }}
                                        placeholder={t(
                                            "routing.form.customPlaceholder",
                                        )}
                                        value={matchModel}
                                        onChange={(e) =>
                                            setMatchModel(e.target.value)
                                        }
                                        required
                                    />
                                </div>
                            </div>

                            <div className="form-group">
                                <label className="form-label">{t("routing.strategyLabel")}</label>
                                <select
                                    className="form-select"
                                    value={strategy}
                                    onChange={(e) =>
                                        setStrategy(e.target.value as RoutingStrategy)
                                    }
                                >
                                    <option value="failover">{t("routing.strategyFailover")}</option>
                                    <option value="explicit">{t("routing.strategyExplicit")}</option>
                                    <option value="weighted">{t("routing.strategyWeighted")}</option>
                                    <option value="round_robin">{t("routing.strategyRoundRobin")}</option>
                                    <option value="canary">{t("routing.strategyCanary")}</option>
                                    <option value="least_latency">{t("routing.strategyLeastLatency")}</option>
                                </select>
                            </div>

                            {editingRule && (
                                <div className="form-group">
                                    <label className="form-label">{t("routing.statusLabel")}</label>
                                    <select
                                        className="form-select"
                                        value={ruleStatus}
                                        onChange={(e) =>
                                            setRuleStatus(e.target.value as "active" | "disabled")
                                        }
                                    >
                                        <option value="active">active</option>
                                        <option value="disabled">disabled</option>
                                    </select>
                                </div>
                            )}

                            {/* Target List Editor */}
                            <div
                                style={{
                                    marginTop: "1.25rem",
                                    marginBottom: "1.25rem",
                                }}
                            >
                                <div
                                    style={{
                                        display: "flex",
                                        justifyContent: "space-between",
                                        alignItems: "center",
                                        marginBottom: "0.75rem",
                                    }}
                                >
                                    <label className="form-label">{t("routing.targetsLabel")}</label>
                                    <button
                                        type="button"
                                        onClick={addTargetRow}
                                        className="btn btn-secondary"
                                        style={{
                                            padding: "0.25rem 0.6rem",
                                            fontSize: "0.75rem",
                                        }}
                                    >
                                        {t("routing.addTarget")}
                                    </button>
                                </div>

                                {targets.map((target, idx) => (
                                    <div
                                        key={idx}
                                        style={{
                                            display: "flex",
                                            flexWrap: "wrap",
                                            gap: "0.5rem",
                                            marginBottom: "0.6rem",
                                            alignItems: "center",
                                        }}
                                    >
                                        <select
                                            className="form-select"
                                            style={{ flex: 2 }}
                                            value={target.provider_id}
                                            onChange={(e) =>
                                                updateTargetField(
                                                    idx,
                                                    "provider_id",
                                                    e.target.value,
                                                )
                                            }
                                            required
                                        >
                                            <option value="">
                                                {t("routing.selectProvider")}
                                            </option>
                                            {providers.map((p) => (
                                                <option key={p.id} value={p.id}>
                                                    {p.name} ({p.type})
                                                </option>
                                            ))}
                                        </select>

                                        <div
                                            style={{
                                                flex: 2,
                                                display: "flex",
                                                gap: "0.25rem",
                                            }}
                                        >
                                            <select
                                                className="form-select"
                                                style={{ flex: 1 }}
                                                value={target.model_id}
                                                onChange={(e) => {
                                                    if (
                                                        e.target.value !==
                                                        "custom"
                                                    ) {
                                                        updateTargetField(
                                                            idx,
                                                            "model_id",
                                                            e.target.value,
                                                        );
                                                    }
                                                }}
                                            >
                                                {(() => {
                                                    const targetP =
                                                        providers.find(
                                                            (x) =>
                                                                x.id ===
                                                                target.provider_id,
                                                        );
                                                    const tmpl = templates.find(
                                                        (tp) =>
                                                            tp.type ===
                                                            targetP?.type,
                                                    );
                                                    const modelList =
                                                        tmpl?.models || [];
                                                    return (
                                                        <>
                                                            {modelList.map(
                                                                (m) => (
                                                                    <option
                                                                        key={
                                                                            m.model_id
                                                                        }
                                                                        value={
                                                                            m.model_id
                                                                        }
                                                                    >
                                                                        {
                                                                            m.model_id
                                                                        }
                                                                    </option>
                                                                ),
                                                            )}
                                                            <option value="custom">
                                                                {t("routing.customModel")}
                                                            </option>
                                                        </>
                                                    );
                                                })()}
                                            </select>
                                            <input
                                                className="form-input"
                                                style={{ flex: 1 }}
                                                placeholder={t("routing.modelId")}
                                                value={target.model_id}
                                                onChange={(e) =>
                                                    updateTargetField(
                                                        idx,
                                                        "model_id",
                                                        e.target.value,
                                                    )
                                                }
                                                required
                                            />
                                        </div>

                                        <input
                                            type="number"
                                            className="form-input"
                                            style={{ width: "60px" }}
                                            title={t("routing.priority")}
                                            value={target.priority}
                                            onChange={(e) =>
                                                updateTargetField(
                                                    idx,
                                                    "priority",
                                                    parseInt(e.target.value) ||
                                                        1,
                                                )
                                            }
                                        />

                                        <input
                                            type="number"
                                            className="form-input"
                                            style={{ width: "70px" }}
                                            title={t("routing.weightTitle")}
                                            value={target.weight || 100}
                                            onChange={(e) =>
                                                updateTargetField(
                                                    idx,
                                                    "weight",
                                                    parseInt(e.target.value) ||
                                                        100,
                                                )
                                            }
                                        />

                                        <input
                                            className="form-input"
                                            style={{ flex: "1 1 100%" }}
                                            placeholder={t("routing.conditionsPlaceholder")}
                                            value={conditionsText[idx] || ""}
                                            onChange={(e) => {
                                                const next = [
                                                    ...conditionsText,
                                                ];
                                                next[idx] = e.target.value;
                                                setConditionsText(next);
                                            }}
                                        />

                                        {targets.length > 1 && (
                                            <button
                                                type="button"
                                                onClick={() =>
                                                    removeTargetRow(idx)
                                                }
                                                style={{
                                                    background: "none",
                                                    border: "none",
                                                    color: "var(--danger)",
                                                    cursor: "pointer",
                                                }}
                                            >
                                                <X
                                                    style={{
                                                        width: "16px",
                                                        height: "16px",
                                                    }}
                                                />
                                            </button>
                                        )}
                                    </div>
                                ))}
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
                                    disabled={submitting}
                                    className="btn btn-primary"
                                >
                                    {submitting
                                        ? t("routing.saving")
                                        : t("routing.save")}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
