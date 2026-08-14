"use client";

import React, { useEffect, useState } from "react";
import {
    api,
    RoutingRule,
    Provider,
    RouteTarget,
    ProviderTemplate,
} from "../../lib/api";
import {
    Plus,
    GitFork,
    Trash2,
    ArrowDown,
    Layers,
    ShieldCheck,
    X,
} from "lucide-react";
import { useToast } from "../../components/ui";
import { useI18n } from "../../lib/i18n";

export default function RoutingRulesPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [rules, setRules] = useState<RoutingRule[]>([]);
    const [providers, setProviders] = useState<Provider[]>([]);
    const [templates, setTemplates] = useState<ProviderTemplate[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);

    // Form State
    const [matchModel, setMatchModel] = useState("deepseek-v4-flash");
    const [strategy, setStrategy] = useState<
        "explicit" | "failover" | "weighted" | "round_robin" | "canary"
    >("failover");
    const [targets, setTargets] = useState<RouteTarget[]>([
        {
            provider_id: "",
            model_id: "deepseek-v4-flash",
            priority: 1,
            weight: 100,
        },
    ]);
    const [conditionsText, setConditionsText] = useState<string[]>([""]);
    const [submitting, setSubmitting] = useState(false);

    const loadData = async () => {
        setLoading(true);
        try {
            const [rRes, pRes, tmplRes] = await Promise.all([
                api.getRoutingRules(),
                api.getProviders(),
                api.getProviderTemplates().catch(() => []),
            ]);
            setRules(rRes);
            setProviders(pRes);
            setTemplates(tmplRes);
            if (pRes.length > 0 && !targets[0].provider_id) {
                const p = pRes[0];
                const tmpl = tmplRes.find((t) => t.type === p.type);
                const defaultMId =
                    tmpl && tmpl.models && tmpl.models.length > 0
                        ? tmpl.models[0].model_id
                        : "deepseek-v4-flash";
                setTargets([
                    {
                        provider_id: p.id,
                        model_id: defaultMId,
                        priority: 1,
                        weight: 100,
                    },
                ]);
                setConditionsText([""]);
            }
        } catch (err: any) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        loadData();
    }, []);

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
        val: any,
    ) => {
        const newTargets = [...targets];
        newTargets[index] = { ...newTargets[index], [field]: val };
        setTargets(newTargets);
    };

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!matchModel || targets.some((t) => !t.provider_id || !t.model_id)) {
            toast.error(
                "Please fill in all required fields for match model and target providers",
            );
            return;
        }

        setSubmitting(true);
        try {
            const parsedTargets = targets.map((t, i) => {
                const raw = (conditionsText[i] || "").trim();
                let conditions: Record<string, string> | undefined;
                if (raw) {
                    const parsed = JSON.parse(raw);
                    if (
                        parsed &&
                        typeof parsed === "object" &&
                        !Array.isArray(parsed)
                    ) {
                        conditions = parsed;
                    }
                }
                return { ...t, conditions };
            });
            await api.createRoutingRule({
                match_model: matchModel,
                strategy,
                targets: parsedTargets,
            });
            setShowModal(false);
            setConditionsText([""]);
            loadData();
            toast.success("Saved successfully");
        } catch (err: any) {
            toast.error(
                err.message ||
                    'Failed to create rule (conditions must be valid JSON, e.g. {"tier":"gold"})',
            );
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = (id: string, model: string) => {
        if (
            !window.confirm(
                `Delete routing rule for "${model}"? This cannot be undone.`,
            )
        )
            return;
        api.deleteRoutingRule(id)
            .then(() => {
                loadData();
                toast.success("Deleted successfully");
            })
            .catch((err: any) => {
                toast.error(err.message || "Delete failed");
            });
    };

    const getProviderName = (id: string) => {
        const found = providers.find((p) => p.id === id);
        return found ? `${found.name} (${found.type})` : id;
    };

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
                        Same-Model Routing Rules
                    </h1>
                    <p
                        style={{
                            color: "var(--muted-foreground)",
                            fontSize: "0.875rem",
                            marginTop: "0.25rem",
                        }}
                    >
                        Configure priority & Smooth Weighted Round-Robin (Nginx
                        WRR) for logical model aliases
                    </p>
                </div>
                <button
                    onClick={() => setShowModal(true)}
                    className="btn btn-primary"
                >
                    <Plus style={{ width: "16px", height: "16px" }} />
                    Create Routing Rule
                </button>
            </div>

            {/* Rules Cards List */}
            {loading ? (
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        textAlign: "center",
                        padding: "3rem 0",
                    }}
                >
                    Loading rules...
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
                        No routing rules configured.
                    </p>
                    <p
                        style={{
                            fontSize: "0.8rem",
                            color: "var(--muted-foreground)",
                            marginTop: "0.25rem",
                        }}
                    >
                        Click "Create Routing Rule" to link a logical model to
                        upstream provider targets.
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
                                            Strategy: {rule.strategy}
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
                                    Target Resolution Order (Strict Same-Model
                                    Failover Order):
                                </p>
                                <div
                                    style={{
                                        display: "flex",
                                        flexDirection: "column",
                                        gap: "0.5rem",
                                    }}
                                >
                                    {rule.targets.map((t, idx) => (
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
                                                    P{t.priority}
                                                </span>
                                                <span
                                                    style={{ fontWeight: 600 }}
                                                >
                                                    {getProviderName(
                                                        t.provider_id,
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
                                                    &rarr; {t.model_id}
                                                </span>
                                            </div>
                                            <div
                                                style={{
                                                    fontSize: "0.75rem",
                                                    color: "var(--muted-foreground)",
                                                }}
                                            >
                                                <span>
                                                    Weight: {t.weight || 100}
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
                                Create Same-Model Routing Rule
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
                                            [
                                                "deepseek-v4-flash",
                                                "deepseek-v4-pro",
                                                "gpt-5.5",
                                                "gpt-4o",
                                                "gpt-4o-mini",
                                                "claude-sonnet-5",
                                                "gemini-3.5-flash",
                                                "kimi-k3",
                                                "zai-org/glm-5.2",
                                                "qwen3.7-max",
                                            ].includes(matchModel)
                                                ? matchModel
                                                : "custom"
                                        }
                                        onChange={(e) => {
                                            if (e.target.value !== "custom")
                                                setMatchModel(e.target.value);
                                        }}
                                    >
                                        <option value="deepseek-v4-flash">
                                            deepseek-v4-flash (DeepSeek V4
                                            Flash)
                                        </option>
                                        <option value="deepseek-v4-pro">
                                            deepseek-v4-pro (DeepSeek V4 Pro)
                                        </option>
                                        <option value="gpt-5.5">
                                            gpt-5.5 (OpenAI Flagship)
                                        </option>
                                        <option value="gpt-4o">
                                            gpt-4o (OpenAI)
                                        </option>
                                        <option value="gpt-4o-mini">
                                            gpt-4o-mini (OpenAI)
                                        </option>
                                        <option value="claude-sonnet-5">
                                            claude-sonnet-5 (Claude)
                                        </option>
                                        <option value="gemini-3.5-flash">
                                            gemini-3.5-flash (Gemini)
                                        </option>
                                        <option value="kimi-k3">
                                            kimi-k3 (Kimi)
                                        </option>
                                        <option value="zai-org/glm-5.2">
                                            zai-org/glm-5.2 (GLM 5.2)
                                        </option>
                                        <option value="qwen3.7-max">
                                            qwen3.7-max (Qwen)
                                        </option>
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
                                <label className="form-label">
                                    Routing Strategy *
                                </label>
                                <select
                                    className="form-select"
                                    value={strategy}
                                    onChange={(e: any) =>
                                        setStrategy(e.target.value)
                                    }
                                >
                                    <option value="failover">
                                        Failover (Priority + Smooth WRR Weight)
                                    </option>
                                    <option value="explicit">
                                        Explicit Single Target
                                    </option>
                                    <option value="weighted">
                                        Weighted (Smooth WRR Distribution)
                                    </option>
                                    <option value="round_robin">
                                        Round Robin (Even Distribution)
                                    </option>
                                    <option value="canary">
                                        Canary (Conditional Weighted Split)
                                    </option>
                                </select>
                            </div>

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
                                    <label className="form-label">
                                        Upstream Targets (Priority Order)
                                    </label>
                                    <button
                                        type="button"
                                        onClick={addTargetRow}
                                        className="btn btn-secondary"
                                        style={{
                                            padding: "0.25rem 0.6rem",
                                            fontSize: "0.75rem",
                                        }}
                                    >
                                        + Add Target
                                    </button>
                                </div>

                                {targets.map((t, idx) => (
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
                                            value={t.provider_id}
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
                                                Select Provider...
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
                                                value={t.model_id}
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
                                                                t.provider_id,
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
                                                                Custom...
                                                            </option>
                                                        </>
                                                    );
                                                })()}
                                            </select>
                                            <input
                                                className="form-input"
                                                style={{ flex: 1 }}
                                                placeholder="Model ID"
                                                value={t.model_id}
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
                                            title="Priority (1 = highest)"
                                            value={t.priority}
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
                                            title="Weight (e.g. 100)"
                                            value={t.weight || 100}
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
                                            placeholder='Conditions JSON (optional), e.g. {"tier":"gold"} — matches X-BettaGate-Tier header'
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
                                    Cancel
                                </button>
                                <button
                                    type="submit"
                                    disabled={submitting}
                                    className="btn btn-primary"
                                >
                                    {submitting
                                        ? "Saving..."
                                        : "Save Routing Rule"}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
