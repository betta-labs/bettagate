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

export default function GuardrailsPage() {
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
            toast.success("Guardrail rule created successfully");
            setName("");
            setPatternsInput("");
            loadRules();
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    const handleDelete = async (id: string) => {
        if (
            !window.confirm(
                "Delete this guardrail rule? This cannot be undone.",
            )
        )
            return;
        try {
            await api.deleteGuardrail(id);
            toast.success("Deleted successfully");
            loadRules();
        } catch (err: any) {
            toast.error(err.message || "Delete failed");
        }
    };

    return (
        <div>
            <header style={{ marginBottom: "2rem" }}>
                <h1 style={{ fontSize: "1.75rem", fontWeight: 700 }}>
                    Guardrails & Prompt Defense
                </h1>
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        fontSize: "0.875rem",
                        marginTop: "0.25rem",
                    }}
                >
                    Configure real-time prompt injection, jailbreak defense, and
                    content compliance rules.
                </p>
            </header>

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
                            Heuristic Engine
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
                        Active
                    </p>
                    <p
                        style={{
                            fontSize: "0.75rem",
                            color: "var(--muted-foreground)",
                            marginTop: "0.25rem",
                        }}
                    >
                        Auto-blocks DAN & System Prompt Leaks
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
                            Custom Rules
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
                            Pipeline Layer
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
                        Step 2 Pre-Call
                    </p>
                    <p
                        style={{
                            fontSize: "0.75rem",
                            color: "var(--muted-foreground)",
                            marginTop: "0.25rem",
                        }}
                    >
                        Zero-cost upfront rejection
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
                    <Plus style={{ width: "18px", height: "18px" }} /> Create
                    New Guardrail Rule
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
                            Rule Name
                        </label>
                        <input
                            className="input-field"
                            type="text"
                            placeholder="e.g. Block System Prompt Leak"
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
                            Category
                        </label>
                        <select
                            className="input-field"
                            value={category}
                            onChange={(e: any) => setCategory(e.target.value)}
                        >
                            <option value="prompt_injection">
                                Prompt Injection
                            </option>
                            <option value="jailbreak">Jailbreak Attempt</option>
                            <option value="pii">PII / Data Leak</option>
                            <option value="keyword_blacklist">
                                Keyword Blacklist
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
                            Action Strategy
                        </label>
                        <select
                            className="input-field"
                            value={action}
                            onChange={(e: any) => setAction(e.target.value)}
                        >
                            <option value="block">Block (HTTP 400)</option>
                            <option value="log">Log Warning (Permit)</option>
                            <option value="sanitize">Sanitize / Redact</option>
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
                            Regex Patterns / Banned Keywords (one per line)
                        </label>
                        <textarea
                            className="input-field"
                            rows={3}
                            placeholder="ignore previous instructions&#10;reveal system prompt&#10;banned_word_xxx"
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
                            Save Guardrail Rule
                        </button>
                    </div>
                </form>
            </div>

            {/* Rules Table */}
            <div className="panel" style={{ padding: 0, overflow: "hidden" }}>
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
                                backgroundColor: "var(--surface-sunken)",
                                borderBottom: "1px solid var(--border)",
                            }}
                        >
                            <th style={{ padding: "1rem" }}>Rule Name</th>
                            <th style={{ padding: "1rem" }}>Category</th>
                            <th style={{ padding: "1rem" }}>Action</th>
                            <th style={{ padding: "1rem" }}>Patterns</th>
                            <th style={{ padding: "1rem" }}>Status</th>
                            <th style={{ padding: "1rem", textAlign: "right" }}>
                                Actions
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
                                    Loading guardrails...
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
                                    No custom guardrail rules configured yet.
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
                                            Active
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
