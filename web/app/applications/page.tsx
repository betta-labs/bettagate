"use client";

import React, { useEffect, useState } from "react";
import { Plus, Trash2 } from "lucide-react";
import { api, Application } from "../../lib/api";
import { useToast } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";

export default function ApplicationsPage() {
    const { t } = useI18n();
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
            toast.success(t("applications.created"));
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
            <PageHeader
                title={t("applications.title")}
                subtitle={t("applications.subtitle")}
            />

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
                        {t("applications.create")}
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
                            placeholder={t("applications.namePlaceholder")}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                        <input
                            className="form-input"
                            placeholder={t("applications.typePlaceholder")}
                            value={type}
                            onChange={(e) => setType(e.target.value)}
                        />
                        <input
                            className="form-input"
                            placeholder={t("common.description")}
                            value={description}
                            onChange={(e) => setDescription(e.target.value)}
                        />
                        <input
                            className="form-input"
                            type="number"
                            min="0"
                            step="any"
                            placeholder={t("applications.budgetPlaceholder")}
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
                            {t("common.create")}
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
                        {t("applications.listTitle")} ({apps.length})
                    </p>
                    {loading ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            {t("common.loading")}
                        </p>
                    ) : apps.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            {t("applications.empty")}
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
                                            : t("applications.noBudget")}{" "}
                                        · {a.status}
                                    </p>
                                </div>
                                <button
                                    onClick={() => {
                                        if (
                                            !window.confirm(
                                                t("applications.deleteConfirm").replace("{name}", a.name),
                                            )
                                        )
                                            return;
                                        api.deleteApplication(a.id)
                                            .then(() => {
                                                toast.success(t("common.deleted"));
                                                load();
                                            })
                                            .catch((err: any) =>
                                                toast.error(
                                                    err.message ||
                                                        t("common.deleteFailed"),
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
