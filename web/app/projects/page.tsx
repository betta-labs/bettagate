"use client";

import React, { useEffect, useState } from "react";
import { FolderKanban, Plus, Trash2 } from "lucide-react";
import { api, Project } from "../../lib/api";
import { useToast } from "../../components/ui";

export default function ProjectsPage() {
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
            toast.success("Project created successfully");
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
                    <FolderKanban
                        style={{
                            width: "24px",
                            height: "24px",
                            color: "var(--muted-foreground)",
                        }}
                    />
                    Projects
                </h1>
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        fontSize: "0.875rem",
                        marginTop: "0.25rem",
                    }}
                >
                    Team-level grouping of API keys for per-project cost
                    attribution. Bind keys via <code>project_id</code> on the
                    API Keys page.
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
                        Create Project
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
                            placeholder="Name (e.g. search-team)"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                        <input
                            className="form-input"
                            placeholder="Type (optional)"
                            value={type}
                            onChange={(e) => setType(e.target.value)}
                        />
                        <input
                            className="form-input"
                            placeholder="Description"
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
                                                `Delete project "${p.name}"? This cannot be undone.`,
                                            )
                                        )
                                            return;
                                        api.deleteProject(p.id)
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
