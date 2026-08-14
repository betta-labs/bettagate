"use client";

import React, { useEffect, useState } from "react";
import { FileText, Plus, Trash2, ChevronDown, ChevronUp } from "lucide-react";
import { api, Prompt, PromptVersion } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { useToast } from "../../components/ui";

export default function PromptsPage() {
    const { t } = useI18n();
    const [prompts, setPrompts] = useState<Prompt[]>([]);
    const [name, setName] = useState("");
    const [template, setTemplate] = useState("");
    const [variables, setVariables] = useState("");
    const [loading, setLoading] = useState(true);
    const [expanded, setExpanded] = useState<string | null>(null);
    const [versions, setVersions] = useState<PromptVersion[]>([]);
    const [newVersionTemplate, setNewVersionTemplate] = useState("");
    const toast = useToast();

    const load = async () => {
        setLoading(true);
        try {
            setPrompts(await api.getPrompts());
        } catch (err: any) {
            toast.error(err.message);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        load();
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name || !template) return;
        try {
            await api.createPrompt({
                name,
                template,
                ...(variables
                    ? {
                          variables: variables
                              .split(",")
                              .map((v) => v.trim())
                              .filter(Boolean),
                      }
                    : {}),
            });
            toast.success("Prompt created successfully");
            setName("");
            setTemplate("");
            setVariables("");
            load();
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    const toggleVersions = async (id: string) => {
        if (expanded === id) {
            setExpanded(null);
            return;
        }
        setExpanded(id);
        setNewVersionTemplate("");
        try {
            setVersions(await api.getPromptVersions(id));
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    const handleAddVersion = async (id: string) => {
        if (!newVersionTemplate) return;
        try {
            await api.addPromptVersion(id, { template: newVersionTemplate });
            toast.success("Version added successfully");
            setNewVersionTemplate("");
            setVersions(await api.getPromptVersions(id));
            load();
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    return (
        <div>
            <header style={{ marginBottom: "2rem" }}>
                <h1
                    style={{
                        fontSize: "1.75rem",
                        fontWeight: 700,
                        display: "flex",
                        alignItems: "center",
                        gap: "0.6rem",
                    }}
                >
                    <FileText
                        style={{
                            width: "24px",
                            height: "24px",
                            color: "var(--success)",
                        }}
                    />
                    {t("prompts.title")}
                </h1>
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        fontSize: "0.875rem",
                        marginTop: "0.25rem",
                    }}
                >
                    Versioned templates with{" "}
                    <code
                        style={{
                            background: "var(--surface-sunken)",
                            padding: "0 0.3rem",
                            borderRadius: "4px",
                        }}
                    >
                        {"{{variable}}"}
                    </code>{" "}
                    placeholders. Send <code>X-BettaGate-Prompt-ID</code> +{" "}
                    <code>X-BettaGate-Prompt-Variables</code> headers to inject.
                </p>
            </header>

            <div
                style={{
                    display: "grid",
                    gridTemplateColumns: "1fr 2fr",
                    gap: "1.5rem",
                    alignItems: "start",
                }}
            >
                <div className="panel">
                    <p
                        style={{
                            fontSize: "0.85rem",
                            fontWeight: 600,
                            marginBottom: "1rem",
                        }}
                    >
                        {t("prompts.create")}
                    </p>
                    <form
                        onSubmit={handleCreate}
                        style={{
                            display: "flex",
                            flexDirection: "column",
                            gap: "0.9rem",
                        }}
                    >
                        <input
                            className="form-input"
                            placeholder="Name (e.g. support-reply)"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                        <textarea
                            className="form-input"
                            rows={5}
                            placeholder="Template with {{variable}} placeholders"
                            value={template}
                            onChange={(e) => setTemplate(e.target.value)}
                            required
                            style={{
                                fontFamily: "var(--font-mono)",
                                fontSize: "0.85rem",
                            }}
                        />
                        <input
                            className="form-input"
                            placeholder={`${t("prompts.variables")} ${t("common.optional")}`}
                            value={variables}
                            onChange={(e) => setVariables(e.target.value)}
                        />
                        <button
                            type="submit"
                            className="btn btn-primary"
                            style={{
                                display: "flex",
                                alignItems: "center",
                                gap: "0.4rem",
                                justifyContent: "center",
                            }}
                        >
                            <Plus style={{ width: "14px", height: "14px" }} />{" "}
                            Create
                        </button>
                    </form>
                </div>

                <div className="panel">
                    <p
                        style={{
                            fontSize: "0.85rem",
                            fontWeight: 600,
                            marginBottom: "1rem",
                        }}
                    >
                        Prompts ({prompts.length})
                    </p>
                    {loading ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            Loading…
                        </p>
                    ) : prompts.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            No prompts yet.
                        </p>
                    ) : (
                        prompts.map((p) => (
                            <div
                                key={p.id}
                                style={{
                                    borderBottom: "1px solid var(--border)",
                                    padding: "0.75rem 0",
                                }}
                            >
                                <div
                                    style={{
                                        display: "flex",
                                        alignItems: "center",
                                        justifyContent: "space-between",
                                    }}
                                >
                                    <button
                                        onClick={() => toggleVersions(p.id)}
                                        style={{
                                            background: "none",
                                            border: "none",
                                            color: "inherit",
                                            cursor: "pointer",
                                            textAlign: "left",
                                            display: "flex",
                                            alignItems: "center",
                                            gap: "0.5rem",
                                        }}
                                    >
                                        {expanded === p.id ? (
                                            <ChevronUp
                                                style={{
                                                    width: "16px",
                                                    height: "16px",
                                                }}
                                            />
                                        ) : (
                                            <ChevronDown
                                                style={{
                                                    width: "16px",
                                                    height: "16px",
                                                }}
                                            />
                                        )}
                                        <span style={{ fontWeight: 600 }}>
                                            {p.name}
                                        </span>
                                        <span
                                            style={{
                                                fontSize: "0.75rem",
                                                color: "var(--muted-foreground)",
                                            }}
                                        >
                                            v{p.current_version || 1}
                                        </span>
                                    </button>
                                    <button
                                        onClick={() => {
                                            if (
                                                !window.confirm(
                                                    `Delete prompt "${p.name}"? This cannot be undone.`,
                                                )
                                            )
                                                return;
                                            api.deletePrompt(p.id)
                                                .then(() => {
                                                    toast.success(
                                                        "Deleted successfully",
                                                    );
                                                    load();
                                                })
                                                .catch((err: any) =>
                                                    toast.error(
                                                        err.message ||
                                                            "Delete failed",
                                                    ),
                                                );
                                        }}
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
                                </div>
                                <p
                                    style={{
                                        fontSize: "0.8rem",
                                        color: "var(--muted-foreground)",
                                        marginTop: "0.35rem",
                                        whiteSpace: "pre-wrap",
                                        fontFamily: "var(--font-mono)",
                                    }}
                                >
                                    {p.template}
                                </p>

                                {expanded === p.id && (
                                    <div
                                        style={{
                                            marginTop: "0.75rem",
                                            paddingLeft: "1.25rem",
                                            display: "flex",
                                            flexDirection: "column",
                                            gap: "0.5rem",
                                        }}
                                    >
                                        {versions.map((v) => (
                                            <div
                                                key={v.id}
                                                style={{
                                                    fontSize: "0.8rem",
                                                    background:
                                                        "var(--surface-sunken)",
                                                    padding: "0.5rem 0.75rem",
                                                    borderRadius: "6px",
                                                }}
                                            >
                                                <span
                                                    style={{
                                                        color: "var(--success)",
                                                        fontWeight: 600,
                                                    }}
                                                >
                                                    v{v.version}
                                                </span>
                                                <span
                                                    style={{
                                                        color: "var(--muted-foreground)",
                                                        marginLeft: "0.75rem",
                                                        whiteSpace: "pre-wrap",
                                                        fontFamily:
                                                            "var(--font-mono)",
                                                    }}
                                                >
                                                    {v.template}
                                                </span>
                                            </div>
                                        ))}
                                        <textarea
                                            className="form-input"
                                            rows={3}
                                            placeholder={t(
                                                "prompts.newVersion",
                                            )}
                                            value={newVersionTemplate}
                                            onChange={(e) =>
                                                setNewVersionTemplate(
                                                    e.target.value,
                                                )
                                            }
                                            style={{
                                                fontFamily: "var(--font-mono)",
                                                fontSize: "0.8rem",
                                            }}
                                        />
                                        <button
                                            onClick={() =>
                                                handleAddVersion(p.id)
                                            }
                                            className="btn btn-secondary"
                                            style={{ alignSelf: "flex-start" }}
                                        >
                                            {t("prompts.saveVersion")}
                                        </button>
                                    </div>
                                )}
                            </div>
                        ))
                    )}
                </div>
            </div>
        </div>
    );
}
