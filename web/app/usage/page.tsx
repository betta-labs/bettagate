"use client";

import React, { useEffect, useState } from "react";
import {
    api,
    UsageSummary,
    UsageEvent,
    AppUsageSummary,
    UserUsageSummary,
    InterceptionSummary,
} from "../../lib/api";
import {
    BarChart3,
    RefreshCw,
    ShieldAlert,
    Users,
    FolderKanban,
    Layers,
    ListFilter,
    Download,
} from "lucide-react";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";
import { Panel, Metric, Mono, DataTable, StatusPill } from "../../components/gateway";
import { EmptyState } from "../../components/ui/EmptyState";

const apiBase = process.env.NEXT_PUBLIC_ADMIN_API || "/api/v1";

function displayAppName(name?: string | null): string {
    if (!name || name === "unknown" || name === "*") return "—";
    return name;
}

function displayModel(modelId?: string | null): string {
    if (!modelId || modelId === "default" || modelId === "*") return "—";
    return modelId;
}

export default function UsagePage() {
    const { t } = useI18n();
    const [summary, setSummary] = useState<UsageSummary | null>(null);
    const [interceptions, setInterceptions] = useState<InterceptionSummary | null>(null);
    const [logs, setLogs] = useState<UsageEvent[]>([]);
    const [appBreakdown, setAppBreakdown] = useState<AppUsageSummary[]>([]);
    const [projectBreakdown, setProjectBreakdown] = useState<AppUsageSummary[]>([]);
    const [userBreakdown, setUserBreakdown] = useState<UserUsageSummary[]>([]);
    const [activeTab, setActiveTab] = useState<"users" | "projects" | "apps" | "logs">("users");
    const [loading, setLoading] = useState(true);

    const loadData = async () => {
        setLoading(true);
        try {
            const [sumRes, interRes, logsRes, appRes, projRes, userRes] = await Promise.all([
                api.getUsageSummary().catch(() => null),
                api.getInterceptionSummary().catch(() => null),
                api.getRequestLogs(50).catch(() => []),
                api.getAppUsageBreakdown().catch(() => []),
                api.getProjectUsageBreakdown().catch(() => []),
                api.getUserUsageBreakdown().catch(() => []),
            ]);
            setSummary(sumRes);
            setInterceptions(interRes);
            setLogs(logsRes);
            setAppBreakdown(appRes);
            setProjectBreakdown(projRes);
            setUserBreakdown(userRes);
        } catch (err) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        loadData();
    }, []);

    return (
        <div>
            <PageHeader
                title={t("usage.title")}
                subtitle={t("usage.subtitle")}
                action={
                    <button
                        onClick={loadData}
                        className="btn btn-secondary"
                        style={{
                            display: "flex",
                            alignItems: "center",
                            gap: "0.4rem",
                        }}
                    >
                        <RefreshCw
                            style={{
                                width: "14px",
                                height: "14px",
                                animation: loading
                                    ? "spin 1s linear infinite"
                                    : "none",
                            }}
                        />
                        {t("common.refresh")}
                    </button>
                }
            />

            {/* Top Row: Overall Usage Overview */}
            <Panel
                bodyClassName="row-divide"
                style={{ padding: 0, marginBottom: "1.5rem" }}
            >
                <div className="metric-grid">
                    <div style={{ padding: "1.1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.metricRequests")}
                            value={(summary?.total_requests || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1.1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.metricPromptTokens")}
                            value={(summary?.total_prompt_tokens || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1.1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.metricCompletionTokens")}
                            value={(summary?.total_completion_tokens || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1.1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.metricCost")}
                            value={`$${(summary?.total_cost || 0).toFixed(4)}`}
                        />
                    </div>
                </div>
            </Panel>

            {/* Second Row: Security & Governance Interceptions */}
            <Panel
                title={
                    <span style={{ display: "flex", alignItems: "center", gap: "0.5rem" }}>
                        <ShieldAlert style={{ width: "16px", height: "16px", color: "var(--warning)" }} />
                        {t("usage.interceptionsTitle")}
                    </span>
                }
                bodyClassName="row-divide"
                style={{ padding: 0, marginBottom: "1.5rem" }}
            >
                <div className="metric-grid" style={{ gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))" }}>
                    <div style={{ padding: "1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.blockedTotal")}
                            value={(interceptions?.total_blocked || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.blockedPii")}
                            value={(interceptions?.pii_blocked || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.blockedGuardrail")}
                            value={(interceptions?.guardrail_blocked || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.blockedQuota")}
                            value={(interceptions?.quota_blocked || 0).toLocaleString()}
                        />
                    </div>
                    <div style={{ padding: "1rem 1.25rem" }}>
                        <Metric
                            label={t("usage.blockedRateLimit")}
                            value={(interceptions?.rate_limit_blocked || 0).toLocaleString()}
                        />
                    </div>
                </div>
            </Panel>

            {/* Breakdown Navigation Tabs */}
            <div
                style={{
                    display: "flex",
                    alignItems: "center",
                    gap: "0.5rem",
                    marginBottom: "1rem",
                    borderBottom: "1px solid var(--border)",
                    paddingBottom: "0.5rem",
                }}
            >
                <button
                    onClick={() => setActiveTab("users")}
                    className={`btn ${activeTab === "users" ? "btn-primary" : "btn-secondary"}`}
                    style={{ fontSize: "0.8rem", display: "flex", alignItems: "center", gap: "0.4rem" }}
                >
                    <Users style={{ width: "14px", height: "14px" }} />
                    {t("usage.tabUsers")}
                </button>
                <button
                    onClick={() => setActiveTab("projects")}
                    className={`btn ${activeTab === "projects" ? "btn-primary" : "btn-secondary"}`}
                    style={{ fontSize: "0.8rem", display: "flex", alignItems: "center", gap: "0.4rem" }}
                >
                    <FolderKanban style={{ width: "14px", height: "14px" }} />
                    {t("usage.tabProjects")}
                </button>
                <button
                    onClick={() => setActiveTab("apps")}
                    className={`btn ${activeTab === "apps" ? "btn-primary" : "btn-secondary"}`}
                    style={{ fontSize: "0.8rem", display: "flex", alignItems: "center", gap: "0.4rem" }}
                >
                    <Layers style={{ width: "14px", height: "14px" }} />
                    {t("usage.tabApps")}
                </button>
                <button
                    onClick={() => setActiveTab("logs")}
                    className={`btn ${activeTab === "logs" ? "btn-primary" : "btn-secondary"}`}
                    style={{ fontSize: "0.8rem", display: "flex", alignItems: "center", gap: "0.4rem" }}
                >
                    <ListFilter style={{ width: "14px", height: "14px" }} />
                    {t("usage.tabLogs")}
                </button>
            </div>

            {/* Tab 1: Employee / User Breakdown */}
            {activeTab === "users" && (
                <Panel
                    title={t("usage.costByUser")}
                    style={{ marginBottom: "1.5rem" }}
                    actions={
                        <a
                            href={`${apiBase}/usage/users/export?organization_id=*`}
                            className="btn btn-secondary"
                            style={{ fontSize: "0.75rem", padding: "0.3rem 0.6rem", display: "flex", alignItems: "center", gap: "0.3rem" }}
                        >
                            <Download style={{ width: "12px", height: "12px" }} />
                            {t("usage.exportUserCsv")}
                        </a>
                    }
                >
                    {userBreakdown.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)", padding: "2rem", textAlign: "center" }}>
                            {t("usage.noUserAttribution")}
                        </p>
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "user",
                                    header: t("usage.user"),
                                    render: (u: UserUsageSummary) => <Mono>{u.user_id}</Mono>,
                                },
                                {
                                    key: "email",
                                    header: t("usage.email"),
                                    render: (u: UserUsageSummary) => u.user_email || "—",
                                },
                                {
                                    key: "requests",
                                    header: t("usage.requests"),
                                    render: (u: UserUsageSummary) => u.total_requests.toLocaleString(),
                                },
                                {
                                    key: "tokens",
                                    header: t("usage.tokens"),
                                    render: (u: UserUsageSummary) => u.total_tokens.toLocaleString(),
                                },
                                {
                                    key: "cost",
                                    header: t("usage.cost"),
                                    align: "right",
                                    render: (u: UserUsageSummary) => `$${u.total_cost.toFixed(4)}`,
                                },
                            ]}
                            data={userBreakdown}
                            rowKey={(u, i) => u.user_id || String(i)}
                        />
                    )}
                </Panel>
            )}

            {/* Tab 2: Project / Team Breakdown */}
            {activeTab === "projects" && (
                <Panel
                    title={t("usage.costByProject")}
                    style={{ marginBottom: "1.5rem" }}
                    actions={
                        <a
                            href={`${apiBase}/usage/projects/export?organization_id=*`}
                            className="btn btn-secondary"
                            style={{ fontSize: "0.75rem", padding: "0.3rem 0.6rem", display: "flex", alignItems: "center", gap: "0.3rem" }}
                        >
                            <Download style={{ width: "12px", height: "12px" }} />
                            {t("usage.exportCsv")}
                        </a>
                    }
                >
                    {projectBreakdown.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)", padding: "2rem", textAlign: "center" }}>
                            {t("usage.noProjectAttribution")}
                        </p>
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "project",
                                    header: t("common.name"),
                                    render: (p: AppUsageSummary) => p.project_name || "—",
                                },
                                {
                                    key: "requests",
                                    header: t("usage.requests"),
                                    render: (p: AppUsageSummary) => p.total_requests.toLocaleString(),
                                },
                                {
                                    key: "tokens",
                                    header: t("usage.tokens"),
                                    render: (p: AppUsageSummary) => p.total_tokens.toLocaleString(),
                                },
                                {
                                    key: "cost",
                                    header: t("usage.cost"),
                                    align: "right",
                                    render: (p: AppUsageSummary) => `$${p.total_cost.toFixed(4)}`,
                                },
                            ]}
                            data={projectBreakdown}
                            rowKey={(p, i) => p.project_name || String(i)}
                        />
                    )}
                </Panel>
            )}

            {/* Tab 3: Application Breakdown */}
            {activeTab === "apps" && (
                <Panel
                    title={t("usage.costByApp")}
                    style={{ marginBottom: "1.5rem" }}
                    actions={
                        <a
                            href={`${apiBase}/usage/apps/export?organization_id=*`}
                            className="btn btn-secondary"
                            style={{ fontSize: "0.75rem", padding: "0.3rem 0.6rem", display: "flex", alignItems: "center", gap: "0.3rem" }}
                        >
                            <Download style={{ width: "12px", height: "12px" }} />
                            {t("usage.exportCsv")}
                        </a>
                    }
                >
                    {appBreakdown.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)", padding: "2rem", textAlign: "center" }}>
                            {t("usage.noAppAttribution")}
                        </p>
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "name",
                                    header: t("common.name"),
                                    render: (a: AppUsageSummary) => (
                                        <>
                                            {displayAppName(a.app_name)}
                                            {!a.app_name || a.app_name === "unknown" ? (
                                                <span
                                                    style={{
                                                        marginLeft: "0.5rem",
                                                        fontSize: "0.7rem",
                                                        fontWeight: 500,
                                                        color: "var(--muted-foreground)",
                                                    }}
                                                >
                                                    {t("usage.unattributed")}
                                                </span>
                                            ) : null}
                                        </>
                                    ),
                                },
                                {
                                    key: "requests",
                                    header: t("usage.requests"),
                                    render: (a: AppUsageSummary) => a.total_requests.toLocaleString(),
                                },
                                {
                                    key: "tokens",
                                    header: t("usage.tokens"),
                                    render: (a: AppUsageSummary) => a.total_tokens.toLocaleString(),
                                },
                                {
                                    key: "cost",
                                    header: t("usage.cost"),
                                    align: "right",
                                    render: (a: AppUsageSummary) => `$${a.total_cost.toFixed(4)}`,
                                },
                            ]}
                            data={appBreakdown}
                            rowKey={(a, i) => a.application_id || String(i)}
                        />
                    )}
                </Panel>
            )}

            {/* Tab 4: Live Request Logs */}
            {activeTab === "logs" && (
                <Panel
                    title={t("usage.logsTitle")}
                    actions={
                        <span style={{ fontSize: "0.75rem", color: "var(--muted-foreground)" }}>
                            {t("usage.privacyNote")}
                        </span>
                    }
                >
                    {loading ? (
                        <p style={{ color: "var(--muted-foreground)", textAlign: "center", padding: "3rem 0" }}>
                            {t("common.loading")}
                        </p>
                    ) : logs.length === 0 ? (
                        <EmptyState
                            icon={<BarChart3 style={{ width: "32px", height: "32px" }} />}
                            title={t("usage.noLogs")}
                            description={t("usage.noLogsDesc")}
                        />
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "requestId",
                                    header: t("usage.requestId"),
                                    render: (evt: UsageEvent) => <Mono>{evt.request_id || evt.id.slice(0, 12)}</Mono>,
                                },
                                {
                                    key: "time",
                                    header: t("usage.time"),
                                    render: (evt: UsageEvent) => (
                                        <span style={{ color: "var(--muted-foreground)", fontSize: "0.8rem" }}>
                                            {new Date(evt.created_at).toLocaleString()}
                                        </span>
                                    ),
                                },
                                {
                                    key: "status",
                                    header: t("common.status"),
                                    render: (evt: UsageEvent) => (
                                        <StatusPill
                                            tone={
                                                evt.status === "success"
                                                    ? "success"
                                                    : evt.status === "error" || evt.status === "blocked"
                                                      ? "danger"
                                                      : "neutral"
                                            }
                                        >
                                            {evt.status}
                                            {evt.error_code ? ` · ${evt.error_code}` : ""}
                                        </StatusPill>
                                    ),
                                },
                                {
                                    key: "model",
                                    header: t("usage.model"),
                                    mono: true,
                                    render: (evt: UsageEvent) => displayModel(evt.model_id),
                                },
                                {
                                    key: "tokens",
                                    header: t("usage.tokensInOut"),
                                    render: (evt: UsageEvent) => (
                                        <>
                                            <span>{evt.input_tokens}</span>
                                            <span style={{ color: "var(--muted-foreground)", margin: "0 0.25rem" }}>/</span>
                                            <span>{evt.output_tokens}</span>
                                            <span style={{ color: "var(--muted-foreground)", fontSize: "0.75rem", marginLeft: "0.5rem" }}>
                                                ({evt.total_tokens} {t("usage.totalLabel")})
                                            </span>
                                        </>
                                    ),
                                },
                                {
                                    key: "latency",
                                    header: t("usage.latency"),
                                    render: (evt: UsageEvent) => (evt.latency_ms ? `${evt.latency_ms} ms` : "—"),
                                },
                            ]}
                            data={logs}
                            rowKey={(evt) => evt.id}
                        />
                    )}
                </Panel>
            )}
        </div>
    );
}
