"use client";

import React, { useEffect, useState } from "react";
import { Plus, Trash2, AppWindow } from "lucide-react";
import { api, Application } from "../../lib/api";
import {
    useToast,
    PageHeader,
    Card,
    Button,
    Modal,
    EmptyState,
    LoadingSpinner,
} from "../../components/ui";
import { DataTable, StatusPill } from "../../components/gateway";
import { useI18n } from "../../lib/i18n";

export default function ApplicationsPage() {
    const { t } = useI18n();
    const [apps, setApps] = useState<Application[]>([]);
    const [name, setName] = useState("");
    const [type, setType] = useState("agent");
    const [description, setDescription] = useState("");
    const [budget, setBudget] = useState("");
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [submitting, setSubmitting] = useState(false);
    const toast = useToast();

    const load = async () => {
        setLoading(true);
        try {
            const data = await api.getApplications();
            setApps(data);
        } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : t("common.error");
            toast.error(msg);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        load();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim()) return;
        setSubmitting(true);
        try {
            await api.createApplication({
                name: name.trim(),
                ...(type ? { type: type.trim() } : {}),
                ...(description ? { description: description.trim() } : {}),
                ...(budget ? { monthly_budget_usd: parseFloat(budget) } : {}),
            });
            toast.success(t("applications.created"));
            setName("");
            setType("agent");
            setDescription("");
            setBudget("");
            setShowModal(false);
            load();
        } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : t("common.error");
            toast.error(msg);
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = async (app: Application) => {
        if (!window.confirm(t("applications.deleteConfirm").replace("{name}", app.name))) {
            return;
        }
        try {
            await api.deleteApplication(app.id);
            toast.success(t("common.deleted"));
            load();
        } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : t("common.deleteFailed");
            toast.error(msg);
        }
    };

    const columns = [
        {
            key: "name",
            header: t("applications.namePlaceholder") || "应用名称",
            render: (a: Application) => (
                <div>
                    <div style={{ fontWeight: 600, color: "var(--foreground)" }}>{a.name}</div>
                    {a.description && (
                        <div style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", marginTop: "2px" }}>
                            {a.description}
                        </div>
                    )}
                </div>
            ),
        },
        {
            key: "type",
            header: "类型",
            render: (a: Application) => (
                <span
                    style={{
                        fontSize: "0.75rem",
                        fontFamily: "var(--font-mono)",
                        background: "var(--surface-raised)",
                        padding: "2px 8px",
                        borderRadius: "4px",
                        border: "1px solid var(--border)",
                    }}
                >
                    {a.type || "app"}
                </span>
            ),
        },
        {
            key: "budget",
            header: "月度预算",
            render: (a: Application) => (
                <span style={{ fontFamily: "var(--font-mono)", fontWeight: 500 }}>
                    {a.monthly_budget_usd ? `$${a.monthly_budget_usd.toFixed(2)}/mo` : "无限制"}
                </span>
            ),
        },
        {
            key: "status",
            header: "状态",
            render: (a: Application) => (
                <StatusPill tone={a.status === "active" ? "success" : "neutral"} dot>
                    {a.status || "active"}
                </StatusPill>
            ),
        },
        {
            key: "actions",
            header: "",
            align: "right" as const,
            render: (a: Application) => (
                <button
                    onClick={() => handleDelete(a)}
                    className="btn btn-danger"
                    style={{ padding: "4px 8px", fontSize: "0.75rem", display: "inline-flex", alignItems: "center" }}
                    title={t("common.delete")}
                    aria-label={t("common.delete")}
                >
                    <Trash2 style={{ width: "13px", height: "13px" }} />
                </button>
            ),
        },
    ];

    return (
        <div>
            <PageHeader
                title={t("applications.title")}
                subtitle={t("applications.subtitle")}
                action={
                    <Button onClick={() => setShowModal(true)}>
                        <Plus style={{ width: "16px", height: "16px", marginRight: "0.4rem" }} />
                        {t("applications.create")}
                    </Button>
                }
            />

            <Card>
                {loading ? (
                    <LoadingSpinner />
                ) : apps.length === 0 ? (
                    <EmptyState
                        icon={<AppWindow style={{ width: "32px", height: "32px" }} />}
                        title={t("applications.empty") || "暂无应用"}
                        description="创建应用以按消费方（CLI、IDE、后端服务、Agent）归因用量与管控预算。"
                        actionText={t("applications.create")}
                        onAction={() => setShowModal(true)}
                    />
                ) : (
                    <DataTable
                        columns={columns}
                        data={apps}
                        rowKey={(a: Application) => a.id}
                    />
                )}
            </Card>

            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title={t("applications.create")}
            >
                <form onSubmit={handleCreate}>
                    <div className="form-group">
                        <label className="form-label">
                            {t("applications.namePlaceholder")} *
                        </label>
                        <input
                            className="form-input"
                            placeholder="例如: Claude Code, Dify-Production, Cursor IDE"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                    </div>

                    <div className="form-group">
                        <label className="form-label">
                            {t("applications.typePlaceholder")}
                        </label>
                        <select
                            className="form-select"
                            value={type}
                            onChange={(e) => setType(e.target.value)}
                        >
                            <option value="agent">Agent (智能体)</option>
                            <option value="cli">CLI 工具</option>
                            <option value="ide">IDE / 编程助手</option>
                            <option value="backend">后端微服务</option>
                            <option value="other">其他</option>
                        </select>
                    </div>

                    <div className="form-group">
                        <label className="form-label">
                            {t("common.description")}
                        </label>
                        <input
                            className="form-input"
                            placeholder="应用用途说明"
                            value={description}
                            onChange={(e) => setDescription(e.target.value)}
                        />
                    </div>

                    <div className="form-group">
                        <label className="form-label">
                            {t("applications.budgetPlaceholder")} (USD)
                        </label>
                        <input
                            className="form-input"
                            type="number"
                            min="0"
                            step="any"
                            placeholder="例如: 100"
                            value={budget}
                            onChange={(e) => setBudget(e.target.value)}
                        />
                    </div>

                    <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.5rem", marginTop: "1.5rem" }}>
                        <Button
                            variant="secondary"
                            type="button"
                            onClick={() => setShowModal(false)}
                        >
                            {t("common.cancel")}
                        </Button>
                        <Button
                            variant="primary"
                            type="submit"
                            disabled={submitting || !name.trim()}
                        >
                            {submitting ? t("common.saving") : t("common.create")}
                        </Button>
                    </div>
                </form>
            </Modal>
        </div>
    );
}
