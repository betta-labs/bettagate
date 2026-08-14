"use client";

import React, { useEffect, useState } from "react";
import { Plus, Trash2 } from "lucide-react";
import { api, Project } from "../../lib/api";
import { useToast } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";

export default function ProjectsPage() {
    const { t } = useI18n();
    const [projects, setProjects] = useState<Project[]>([]);
    const [name, setName] = useState("");
    const [type, setType] = useState("");
    const [description, setDescription] = useState("");
    const [loading, setLoading] = useState(true);
    const toast = useToast();

    const load = async () => {
        setLoading(true);
        try {
            setProjects(await api.getProjects());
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
            await api.createProject({
                name,
                ...(type ? { type } : {}),
                ...(description ? { description } : {}),
            });
            toast.success(t("projects.created"));
            setName("");
            setType("");
            setDescription("");
            load();
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    return (
        <div>
            <PageHeader
                title={t("projects.title")}
                subtitle={t("projects.subtitle")}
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
                        {t("projects.create")}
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
                            placeholder={t("projects.namePlaceholder")}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                        <input
                            className="form-input"
                            placeholder={t("projects.typePlaceholder")}
                            value={type}
                            onChange={(e) => setType(e.target.value)}
                        />
                        <input
                            className="form-input"
                            placeholder={t("common.description")}
                            value={description}
                            onChange={(e) => setDescription(e.target.value)}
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
                        Projects ({projects.length})
                    </p>
                    {loading ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            Loading…
                        </p>
                    ) : projects.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)" }}>
                            No projects yet.
                        </p>
                    ) : (
                        projects.map((p) => (
                            <div
                                key={p.id}
                                style={{
                                    display: "flex",
                                    alignItems: "center",
                                    justifyContent: "space-between",
                                    padding: "0.7rem 0",
                                    borderBottom: "1px solid var(--border)",
                                }}
                            >
                                <div>
                                    <p style={{ fontWeight: 600 }}>{p.name}</p>
                                    <p
                                        style={{
                                            fontSize: "0.75rem",
                                            color: "var(--muted-foreground)",
                                        }}
                                    >
                                        {p.type || "project"} · {p.status}
                                    </p>
                                </div>
                                <button
                                    onClick={() => {
                                        if (
                                            !window.confirm(
                                                t("projects.deleteConfirm").replace("{name}", p.name),
                                            )
                                        )
                                            return;
                                        api.deleteProject(p.id)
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
