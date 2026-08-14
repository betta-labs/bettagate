"use client";

import React, { useEffect, useState } from "react";
import { LayoutGrid, Plus, Trash2 } from "lucide-react";
import { api, Application } from "../../lib/api";
import { useToast } from "../../components/ui";

export default function ApplicationsPage() {
    const [apps, setApps] = useState<Application[]>([]);
    const [name, setName] = useState("");
    const [type, setType] = useState("");
    const [description, setDescription] = useState("");
    const [budget, setBudget] = useState("");
    const [loading, setLoading] = useState(true);
    const toast = useToast();

    const load = async () => {
        setLoading(true);
        try {
            setApps(await api.getApplications());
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
        if (!name) return;
        try {
            await api.createApplication({
                name,
                ...(type ? { type } : {}),
                ...(description ? { description } : {}),
                ...(budget ? { monthly_budget_usd: parseFloat(budget) } : {}),
            });
            toast.success("Application created successfully");
            setName("");
            setType("");
            setDescription("");
            setBudget("");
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
                    <LayoutGrid
                        style={{
                            width: "24px",
                            height: "24px",
                            color: "var(--muted-foreground)",
                        }}
                    />
                    Applications
                </h1>
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        fontSize: "0.875rem",
                        marginTop: "0.25rem",
                    }}
                >
                    Logical consumers (CLI, IDE, backend, agent) for per-app
                    cost attribution and budgets.
                </p>
            </header>

            <div
                style={{
                    display: "grid",
                    gridTemplateColumns: "1fr 2fr",
                    gap: "1.5rem",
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
                        Create Application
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
                            placeholder="Name (e.g. Claude Code)"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                        <input
                            className="form-input"
                            placeholder="Type (cli / ide / backend / agent)"
                            value={type}
                            onChange={(e) => setType(e.target.value)}
                        />
                        <input
                            className="form-input"
                            placeholder="Description"
                            value={description}
                            onChange={(e) => setDescription(e.target.value)}
                        />
                        <input
                            className="form-input"
                            type="number"
                            min="0"
                            step="any"
                            placeholder="Monthly budget USD (optional)"
                            value={budget}
                            onChange={(e) => setBudget(e.target.value)}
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
                        Applications ({apps.length})
                    </p>
                    {loading ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            Loading…
                        </p>
                    ) : apps.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            No applications yet.
                        </p>
                    ) : (
                        apps.map((a) => (
                            <div
                                key={a.id}
                                style={{
                                    display: "flex",
                                    alignItems: "center",
                                    justifyContent: "space-between",
                                    padding: "0.7rem 0",
                                    borderBottom: "1px solid var(--border)",
                                }}
                            >
                                <div>
                                    <p style={{ fontWeight: 600 }}>{a.name}</p>
                                    <p
                                        style={{
                                            fontSize: "0.75rem",
                                            color: "var(--muted-foreground)",
                                        }}
                                    >
                                        {a.type || "app"} ·{" "}
                                        {a.monthly_budget_usd
                                            ? `$${a.monthly_budget_usd}/mo`
                                            : "no budget"}{" "}
                                        · {a.status}
                                    </p>
                                </div>
                                <button
                                    onClick={() => {
                                        if (
                                            !window.confirm(
                                                `Delete application "${a.name}"? This cannot be undone.`,
                                            )
                                        )
                                            return;
                                        api.deleteApplication(a.id)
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
                        ))
                    )}
                </div>
            </div>
        </div>
    );
}
