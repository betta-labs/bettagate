"use client";

import React, { useEffect, useState } from "react";
import { api, UsageSummary, UsageEvent, AppUsageSummary } from "../../lib/api";
import { BarChart3, RefreshCw } from "lucide-react";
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
    const [logs, setLogs] = useState<UsageEvent[]>([]);
    const [appBreakdown, setAppBreakdown] = useState<AppUsageSummary[]>([]);
    const [loading, setLoading] = useState(true);

    const loadData = async () => {
        setLoading(true);
        try {
            const [sumRes, logsRes, appRes] = await Promise.all([
                api.getUsageSummary().catch(() => null),
                api.getRequestLogs(50).catch(() => []),
                api.getAppUsageBreakdown().catch(() => []),
            ]);
            setSummary(sumRes);
            setLogs(logsRes);
            setAppBreakdown(appRes);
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

            <Panel
                bodyClassName="row-divide"
                style={{ padding: 0, marginBottom: "1.5rem" }}
            >
                <div
                    className="metric-grid"
                >
                    <div
                        style={{
                            padding: "1.1rem 1.25rem",
                        }}
                    >
                        <Metric
                            label={t("usage.metricRequests")}
                            value={(
                                summary?.total_requests || 0
                            ).toLocaleString()}
                        />
                    </div>
                    <div
                        style={{
                            padding: "1.1rem 1.25rem",
                        }}
                    >
                        <Metric
                            label={t("usage.metricPromptTokens")}
                            value={(
                                summary?.total_prompt_tokens || 0
                            ).toLocaleString()}
                        />
                    </div>
                    <div
                        style={{
                            padding: "1.1rem 1.25rem",
                        }}
                    >
                        <Metric
                            label={t("usage.metricCompletionTokens")}
                            value={(
                                summary?.total_completion_tokens || 0
                            ).toLocaleString()}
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

            <Panel
                title={t("usage.costByApp")}
                style={{ marginBottom: "1.5rem" }}
                actions={
                    <a
                        href={`${apiBase}/usage/apps/export?organization_id=*`}
                        className="btn btn-secondary"
                        style={{ fontSize: "0.75rem", padding: "0.3rem 0.6rem" }}
                    >
                        {t("usage.exportCsv")}
                    </a>
                }
            >
                {appBreakdown.length === 0 ? (
                    <p
                        style={{
                            color: "var(--muted-foreground)",
                            padding: "2rem",
                            textAlign: "center",
                        }}
                    >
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
                                        {!a.app_name ||
                                        a.app_name === "unknown" ? (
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
                                render: (a: AppUsageSummary) =>
                                    a.total_requests.toLocaleString(),
                            },
                            {
                                key: "tokens",
                                header: t("usage.tokens"),
                                render: (a: AppUsageSummary) =>
                                    a.total_tokens.toLocaleString(),
                            },
                            {
                                key: "cost",
                                header: t("usage.cost"),
                                align: "right",
                                render: (a: AppUsageSummary) =>
                                    `$${a.total_cost.toFixed(4)}`,
                            },
                        ]}
                        data={appBreakdown}
                        rowKey={(a, i) => a.application_id || String(i)}
                    />
                )}
            </Panel>

            <Panel
                title={t("usage.logsTitle")}
                actions={
                    <span
                        style={{
                            fontSize: "0.75rem",
                            color: "var(--muted-foreground)",
                        }}
                    >
                        {t("usage.privacyNote")}
                    </span>
                }
            >
                {loading ? (
                    <p
                        style={{
                            color: "var(--muted-foreground)",
                            textAlign: "center",
                            padding: "3rem 0",
                        }}
                    >
                        {t("common.loading")}
                    </p>
                ) : logs.length === 0 ? (
                    <EmptyState
                        icon={
                            <BarChart3
                                style={{ width: "32px", height: "32px" }}
                            />
                        }
                        title={t("usage.noLogs")}
                        description={t("usage.noLogsDesc")}
                    />
                ) : (
                    <DataTable
                        columns={[
                            {
                                key: "requestId",
                                header: t("usage.requestId"),
                                render: (evt: UsageEvent) => (
                                    <Mono>
                                        {evt.request_id || evt.id.slice(0, 12)}
                                    </Mono>
                                ),
                            },
                            {
                                key: "time",
                                header: t("usage.time"),
                                render: (evt: UsageEvent) => (
                                    <span
                                        style={{
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {new Date(
                                            evt.created_at,
                                        ).toLocaleString()}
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
                                                : evt.status === "error"
                                                  ? "danger"
                                                  : "neutral"
                                        }
                                    >
                                        {evt.status}
                                        {evt.error_code
                                            ? ` · ${evt.error_code}`
                                            : ""}
                                    </StatusPill>
                                ),
                            },
                            {
                                key: "model",
                                header: t("usage.model"),
                                mono: true,
                                render: (evt: UsageEvent) =>
                                    displayModel(evt.model_id),
                            },
                            {
                                key: "tokens",
                                header: t("usage.tokensInOut"),
                                render: (evt: UsageEvent) => (
                                    <>
                                        <span>{evt.input_tokens}</span>
                                        <span
                                            style={{
                                                color: "var(--muted-foreground)",
                                                margin: "0 0.25rem",
                                            }}
                                        >
                                            /
                                        </span>
                                        <span>{evt.output_tokens}</span>
                                        <span
                                            style={{
                                                color: "var(--muted-foreground)",
                                                fontSize: "0.75rem",
                                                marginLeft: "0.5rem",
                                            }}
                                        >
                                            ({evt.total_tokens} {t("usage.totalLabel")})
                                        </span>
                                    </>
                                ),
                            },
                            {
                                key: "latency",
                                header: t("usage.latency"),
                                render: (evt: UsageEvent) =>
                                    evt.latency_ms
                                        ? `${evt.latency_ms} ms`
                                        : "—",
                            },
                        ]}
                        data={logs}
                        rowKey={(evt) => evt.id}
                    />
                )}
            </Panel>
        </div>
    );
}
