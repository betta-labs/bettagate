"use client";

import React, { useCallback, useEffect, useState } from "react";
import { ClipboardCheck, Download, RefreshCw, Search, Copy, Check } from "lucide-react";
import {
    AdminAuditEvent,
    api,
    getErrorMessage,
    RequestAuditLog,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { Button, EmptyState, PageHeader, useToast } from "../../components/ui";
import { DataTable, Mono, Panel, StatusPill } from "../../components/gateway";

export default function AuditPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [tab, setTab] = useState<"admin" | "requests">("admin");
    const [adminEvents, setAdminEvents] = useState<AdminAuditEvent[]>([]);
    const [adminForbidden, setAdminForbidden] = useState(false);
    const [reqLogs, setReqLogs] = useState<RequestAuditLog[]>([]);
    const [searchReqId, setSearchReqId] = useState("");
    const [loading, setLoading] = useState(true);
    const [copiedId, setCopiedId] = useState<string | null>(null);

    const loadData = useCallback(async (reqFilter?: string) => {
        setLoading(true);
        try {
            const [eventsRes, reqRes] = await Promise.all([
                api.getAdminAuditEvents(100)
                    .then((data) => {
                        setAdminForbidden(false);
                        return data;
                    })
                    .catch((err: unknown) => {
                        const msg = getErrorMessage(err);
                        if (msg.toLowerCase().includes("platform admin") || msg.includes("403")) {
                            setAdminForbidden(true);
                        }
                        return [] as AdminAuditEvent[];
                    }),
                api.getAuditRequests(50, 0, reqFilter).catch(() => [] as RequestAuditLog[]),
            ]);
            setAdminEvents(eventsRes);
            setReqLogs(reqRes);
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        } finally {
            setLoading(false);
        }
    }, [toast]);

    useEffect(() => {
        void loadData();
    }, [loadData]);

    const handleSearchRequests = (e: React.FormEvent) => {
        e.preventDefault();
        void loadData(searchReqId);
    };

    const handleCopyCurl = async (id: string, cmd?: string) => {
        if (!cmd) return;
        try {
            await navigator.clipboard.writeText(cmd);
            setCopiedId(id);
            setTimeout(() => setCopiedId(null), 2000);
        } catch {
            toast.error("Copy failed");
        }
    };

    return (
        <div>
            <PageHeader
                title={t("audit.title")}
                subtitle={t("audit.subtitle")}
                action={
                    <div style={{ display: "flex", gap: "0.5rem" }}>
                        <Button
                            variant="secondary"
                            icon={<RefreshCw style={{ width: "14px", height: "14px" }} />}
                            onClick={() => void loadData(searchReqId)}
                        >
                            {t("common.refresh")}
                        </Button>
                        {!adminForbidden && (
                            <a
                                href={api.getAuditExportURL(1000)}
                                className="btn btn-primary"
                                style={{ display: "inline-flex", alignItems: "center", gap: "0.4rem" }}
                            >
                                <Download style={{ width: "14px", height: "14px" }} />
                                {t("audit.exportCsv")}
                            </a>
                        )}
                    </div>
                }
            />

            <div style={{ display: "flex", gap: "0.5rem", marginBottom: "1.25rem", borderBottom: "1px solid var(--border)", paddingBottom: "0.5rem" }}>
                <Button
                    variant={tab === "admin" ? "primary" : "ghost"}
                    onClick={() => setTab("admin")}
                >
                    {t("audit.tabAdmin")}
                </Button>
                <Button
                    variant={tab === "requests" ? "primary" : "ghost"}
                    onClick={() => setTab("requests")}
                >
                    {t("audit.tabRequests")}
                </Button>
            </div>

            {tab === "admin" ? (
                <Panel style={{ padding: 0, overflow: "hidden" }}>
                    {adminForbidden ? (
                        <EmptyState
                            icon={<ClipboardCheck style={{ width: "28px", height: "28px" }} />}
                            title={t("audit.tabAdmin")}
                            description={t("audit.adminOnlyHint")}
                        />
                    ) : adminEvents.length === 0 && !loading ? (
                        <EmptyState
                            icon={<ClipboardCheck style={{ width: "28px", height: "28px" }} />}
                            title={t("audit.tabAdmin")}
                            description={t("audit.emptyAdmin")}
                        />
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "time",
                                    header: t("audit.time"),
                                    render: (e: AdminAuditEvent) => (
                                        <span style={{ fontSize: "0.78rem", color: "var(--muted-foreground)" }}>
                                            {new Date(e.created_at).toLocaleString()}
                                        </span>
                                    ),
                                },
                                {
                                    key: "actor",
                                    header: t("audit.actor"),
                                    render: (e: AdminAuditEvent) => (
                                        <div>
                                            <Mono>{e.actor_user_id}</Mono>
                                            <span style={{ marginLeft: "0.4rem", fontSize: "0.72rem", color: "var(--muted-foreground)" }}>
                                                ({e.actor_role})
                                            </span>
                                        </div>
                                    ),
                                },
                                {
                                    key: "action",
                                    header: t("audit.action"),
                                    render: (e: AdminAuditEvent) => (
                                        <StatusPill tone={e.action.includes("delete") || e.action.includes("revoke") ? "warning" : "info"}>
                                            {e.action}
                                        </StatusPill>
                                    ),
                                },
                                {
                                    key: "resource",
                                    header: t("audit.resource"),
                                    render: (e: AdminAuditEvent) => (
                                        <span style={{ fontSize: "0.8rem" }}>
                                            {e.resource_type} <Mono>{e.resource_id}</Mono>
                                        </span>
                                    ),
                                },
                                {
                                    key: "detail",
                                    header: t("audit.detail"),
                                    render: (e: AdminAuditEvent) => (
                                        <span style={{ fontSize: "0.74rem", color: "var(--muted-foreground)" }}>
                                            <Mono>{e.detail ? JSON.stringify(e.detail) : "—"}</Mono>
                                        </span>
                                    ),
                                },
                            ]}
                            data={adminEvents}
                            rowKey={(e) => e.id}
                        />
                    )}
                </Panel>
            ) : (
                <div style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <form onSubmit={handleSearchRequests} style={{ display: "flex", gap: "0.5rem", maxWidth: "460px" }}>
                        <input
                            type="text"
                            className="input"
                            value={searchReqId}
                            onChange={(e) => setSearchReqId(e.target.value)}
                            placeholder={t("audit.requestIdPlaceholder")}
                        />
                        <Button type="submit" variant="secondary" icon={<Search style={{ width: "14px", height: "14px" }} />}>
                            {t("audit.search")}
                        </Button>
                    </form>

                    <Panel style={{ padding: 0, overflow: "hidden" }}>
                        {reqLogs.length === 0 && !loading ? (
                            <EmptyState
                                icon={<ClipboardCheck style={{ width: "28px", height: "28px" }} />}
                                title={t("audit.tabRequests")}
                                description={t("audit.emptyRequests")}
                            />
                        ) : (
                            <DataTable
                                columns={[
                                    {
                                        key: "req",
                                        header: "Request ID",
                                        render: (l: RequestAuditLog) => <Mono>{l.request_id}</Mono>,
                                    },
                                    {
                                        key: "model",
                                        header: t("audit.model"),
                                        render: (l: RequestAuditLog) => <Mono>{l.model}</Mono>,
                                    },
                                    {
                                        key: "status",
                                        header: t("audit.statusCode"),
                                        render: (l: RequestAuditLog) => (
                                            <StatusPill tone={l.status_code >= 400 ? "danger" : "success"}>
                                                {l.status_code}
                                            </StatusPill>
                                        ),
                                    },
                                    {
                                        key: "prompt",
                                        header: t("audit.promptPreview"),
                                        render: (l: RequestAuditLog) => (
                                            <div style={{ maxWidth: "280px", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", fontSize: "0.78rem" }}>
                                                {l.anonymized_prompt || "—"}
                                            </div>
                                        ),
                                    },
                                    {
                                        key: "hint",
                                        header: t("audit.diagnosticHint"),
                                        render: (l: RequestAuditLog) => (
                                            <span style={{ fontSize: "0.78rem", color: "var(--muted-foreground)" }}>
                                                {l.diagnostic_hint || "—"}
                                            </span>
                                        ),
                                    },
                                    {
                                        key: "actions",
                                        header: t("common.actions"),
                                        align: "right",
                                        render: (l: RequestAuditLog) =>
                                            l.curl_command ? (
                                                <Button
                                                    variant="ghost"
                                                    icon={
                                                        copiedId === l.id ? (
                                                            <Check style={{ width: "13px", height: "13px", color: "var(--success)" }} />
                                                        ) : (
                                                            <Copy style={{ width: "13px", height: "13px" }} />
                                                        )
                                                    }
                                                    onClick={() => void handleCopyCurl(l.id, l.curl_command)}
                                                >
                                                    {t("audit.copyCurl")}
                                                </Button>
                                            ) : null,
                                    },
                                ]}
                                data={reqLogs}
                                rowKey={(l) => l.id || l.request_id}
                            />
                        )}
                    </Panel>
                </div>
            )}
        </div>
    );
}
