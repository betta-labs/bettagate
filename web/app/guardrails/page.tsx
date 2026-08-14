"use client";

import React, { useEffect, useState } from "react";
import {
    ShieldAlert,
    Plus,
    Trash2,
    CheckCircle2,
    AlertTriangle,
    ShieldCheck,
} from "lucide-react";
import { api, GuardrailRule } from "../../lib/api";
import { useToast } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";

export default function GuardrailsPage() {
    const { t } = useI18n();
    const [rules, setRules] = useState<GuardrailRule[]>([]);
    const [loading, setLoading] = useState(true);
    const toast = useToast();

    // Form State
    const [name, setName] = useState("");
    const [category, setCategory] = useState<
        "prompt_injection" | "jailbreak" | "pii" | "keyword_blacklist"
    >("prompt_injection");
    const [action, setAction] = useState<"block" | "log" | "sanitize">("block");
    const [patternsInput, setPatternsInput] = useState("");

    const loadRules = () => {
        setLoading(true);
        api.getGuardrails()
            .then((res) => setRules(res))
            .catch((err) => toast.error(err.message))
            .finally(() => setLoading(false));
    };

    useEffect(() => {
        loadRules();
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name || !patternsInput) return;

        const patterns = patternsInput
            .split("\n")
            .map((p) => p.trim())
            .filter((p) => p.length > 0);

        try {
            await api.createGuardrail({ name, category, action, patterns });
            toast.success(t("guardrails.created"));
            setName("");
            setPatternsInput("");
            loadRules();
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    const handleDelete = async (id: string) => {
        if (
            !window.confirm(t("guardrails.deleteConfirm"))
        )
            return;
        try {
            await api.deleteGuardrail(id);
            toast.success(t("common.deleted"));
            loadRules();
        } catch (err: any) {
            toast.error(err.message || t("common.deleteFailed"));
        }
    };

    return (
        <div>
            <PageHeader
                title={t("guardrails.title")}
                subtitle={t("guardrails.subtitle")}
            />

            {/* Overview Cards */}
            <div
                style={{
                    display: "grid",
                    gridTemplateColumns: "repeat(3, 1fr)",
                    gap: "1.25rem",
                    marginBottom: "2rem",
                }}
            >
                <div className="panel">
                    <div
                        style={{
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                        }}
                    >
                        <span
                            style={{
                                color: "var(--muted-foreground)",
                                fontSize: "0.85rem",
                            }}
                        >
                            {t("guardrails.heuristicEngine")}
                        </span>
                        <ShieldCheck
                            style={{
                                color: "var(--success)",
                                width: "20px",
                                height: "20px",
                            }}
                        />
                    </div>
                    <p
                        style={{
                            fontSize: "1.25rem",
                            fontWeight: 700,
                            marginTop: "0.5rem",
                            color: "var(--success)",
                        }}
                    >
                        {t("common.active")}
                    </p>
                    <p
                        style={{
                            fontSize: "0.75rem",
                            color: "var(--muted-foreground)",
                            marginTop: "0.25rem",
                        }}
                    >
                        {t("guardrails.heuristicDesc")}
                    </p>
                </div>

                <div className="panel">
                    <div
                        style={{
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                        }}
                    >
                        <span
                            style={{
                                color: "var(--muted-foreground)",
                                fontSize: "0.85rem",
                            }}
                        >
                            {t("guardrails.customRules")}
                        </span>
                        <ShieldAlert
                            style={{
                                color: "var(--accent)",
                                width: "20px",
                                height: "20px",
                            }}
                        />
                    </div>
                    <p
                        style={{
                            fontSize: "1.5rem",
                            fontWeight: 700,
                            marginTop: "0.5rem",
                        }}
                    >
                        {rules.length}
                    </p>
                </div>

                <div className="panel">
                    <div
                        style={{
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                        }}
                    >
                        <span
                            style={{
                                color: "var(--muted-foreground)",
                                fontSize: "0.85rem",
                            }}
                        >
                            {t("guardrails.pipelineLayer")}
                        </span>
                        <AlertTriangle
                            style={{
                                color: "var(--warning)",
                                width: "20px",
                                height: "20px",
                            }}
                        />
                    </div>
                    <p
                        style={{
                            fontSize: "1.25rem",
                            fontWeight: 700,
                            marginTop: "0.5rem",
                            color: "var(--warning)",
                        }}
                    >
                        {t("guardrails.step2PreCall")}
                    </p>
                    <p
                        style={{
                            fontSize: "0.75rem",
                            color: "var(--muted-foreground)",
                            marginTop: "0.25rem",
                        }}
                    >
                        {t("guardrails.zeroCost")}
                    </p>
                </div>
            </div>

            {/* Create Rule Form */}
            <div className="panel" style={{ marginBottom: "2rem" }}>
                <h2
                    style={{
                        fontSize: "1.1rem",
                        fontWeight: 600,
                        marginBottom: "1rem",
                        display: "flex",
                        alignItems: "center",
                        gap: "0.5rem",
                    }}
                >
                    <Plus style={{ width: "18px", height: "18px" }} />{" "}
                    {t("guardrails.create")}
                </h2>
                <form
                    onSubmit={handleCreate}
                    style={{
                        display: "grid",
                        gridTemplateColumns: "1fr 1fr 1fr",
                        gap: "1rem",
                    }}
                >
                    <div>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("guardrails.ruleName")}
                        </label>
                        <input
                            className="input-field"
                            type="text"
                            placeholder={t("guardrails.ruleNamePlaceholder")}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                    </div>

                    <div>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("guardrails.category")}
                        </label>
                        <select
                            className="input-field"
                            value={category}
                            onChange={(e: any) => setCategory(e.target.value)}
                        >
                            <option value="prompt_injection">
                                {t("guardrails.catPromptInjection")}
                            </option>
                            <option value="jailbreak">{t("guardrails.catJailbreak")}</option>
                            <option value="pii">{t("guardrails.catPII")}</option>
                            <option value="keyword_blacklist">
                                {t("guardrails.catKeyword")}
                            </option>
                        </select>
                    </div>

                    <div>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("guardrails.actionStrategy")}
                        </label>
                        <select
                            className="input-field"
                            value={action}
                            onChange={(e: any) => setAction(e.target.value)}
                        >
                            <option value="block">{t("guardrails.actionBlock")}</option>
                            <option value="log">{t("guardrails.actionLog")}</option>
                            <option value="sanitize">{t("guardrails.actionSanitize")}</option>
                        </select>
                    </div>

                    <div style={{ gridColumn: "span 3" }}>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("guardrails.patternsLabel")}
                        </label>
                        <textarea
                            className="input-field"
                            rows={3}
                            placeholder={t("guardrails.patternsPlaceholder")}
                            value={patternsInput}
                            onChange={(e) => setPatternsInput(e.target.value)}
                            required
                        />
                    </div>

                    <div
                        style={{
                            gridColumn: "span 3",
                            display: "flex",
                            justifyContent: "flex-end",
                        }}
                    >
                        <button className="btn btn-primary" type="submit">
                            {t("guardrails.save")}
                        </button>
                    </div>
                </form>
            </div>

            {/* Rules Table */}
            <div className="panel" style={{ padding: 0, overflow: "hidden" }}>
                <table className="data-table">
                    <thead>
                        <tr>
                            <th>{t("guardrails.ruleName")}</th>
                            <th>{t("guardrails.category")}</th>
                            <th>{t("guardrails.action")}</th>
                            <th>{t("guardrails.patterns")}</th>
                            <th>{t("common.status")}</th>
                            <th>
                                {t("common.actions")}
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {loading ? (
                            <tr>
                                <td
                                    colSpan={6}
                                    style={{
                                        padding: "2rem",
                                        textAlign: "center",
                                        color: "var(--muted-foreground)",
                                    }}
                                >
                                    {t("common.loading")}
                                </td>
                            </tr>
                        ) : rules.length === 0 ? (
                            <tr>
                                <td
                                    colSpan={6}
                                    style={{
                                        padding: "2rem",
                                        textAlign: "center",
                                        color: "var(--muted-foreground)",
                                    }}
                                >
                                    {t("guardrails.empty")}
                                </td>
                            </tr>
                        ) : (
                            rules.map((rule) => (
                                <tr
                                    key={rule.id}
                                    style={{
                                        borderBottom: "1px solid var(--border)",
                                    }}
                                >
                                    <td
                                        style={{
                                            padding: "1rem",
                                            fontWeight: 600,
                                        }}
                                    >
                                        {rule.name}
                                    </td>
                                    <td
                                        style={{
                                            padding: "1rem",
                                            color: "var(--muted-foreground)",
                                            textTransform: "capitalize",
                                        }}
                                    >
                                        {rule.category.replace("_", " ")}
                                    </td>
                                    <td style={{ padding: "1rem" }}>
                                        <span
                                            style={{
                                                padding: "0.2rem 0.5rem",
                                                borderRadius: "4px",
                                                fontSize: "0.75rem",
                                                fontWeight: 600,
                                                backgroundColor:
                                                    rule.action === "block"
                                                        ? "var(--danger-surface)"
                                                        : "var(--warning-surface)",
                                                color:
                                                    rule.action === "block"
                                                        ? "var(--danger)"
                                                        : "var(--warning)",
                                            }}
                                        >
                                            {rule.action.toUpperCase()}
                                        </span>
                                    </td>
                                    <td
                                        style={{
                                            padding: "1rem",
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                            fontFamily: "var(--font-mono)",
                                        }}
                                    >
                                        {rule.patterns.join(", ")}
                                    </td>
                                    <td style={{ padding: "1rem" }}>
                                        <span
                                            style={{
                                                display: "flex",
                                                alignItems: "center",
                                                gap: "0.35rem",
                                                color: "var(--success)",
                                                fontSize: "0.75rem",
                                            }}
                                        >
                                            <CheckCircle2
                                                style={{
                                                    width: "14px",
                                                    height: "14px",
                                                }}
                                            />{" "}
                                            {t("common.active")}
                                        </span>
                                    </td>
                                    <td
                                        style={{
                                            padding: "1rem",
                                            textAlign: "right",
                                        }}
                                    >
                                        <button
                                            onClick={() =>
                                                handleDelete(rule.id)
                                            }
                                            style={{
                                                background: "none",
                                                border: "none",
                                                color: "var(--danger)",
                                                cursor: "pointer",
                                            }}
                                        >
                                            <Trash2
                                                style={{
                                                    width: "16px",
                                                    height: "16px",
                                                }}
                                            />
                                        </button>
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
