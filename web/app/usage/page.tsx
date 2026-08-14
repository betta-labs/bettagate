"use client";

import React, { useEffect, useState } from "react";
import { api, UsageSummary, UsageEvent, AppUsageSummary } from "../../lib/api";
import { BarChart3, RefreshCw } from "lucide-react";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";
import { Panel } from "../../components/ui/Panel";
import { Metric } from "../../components/ui/Metric";
import { Mono } from "../../components/ui/Mono";
import { EmptyState } from "../../components/ui/EmptyState";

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
                    style={{
                        display: "grid",
                        gridTemplateColumns: "repeat(4, 1fr)",
                    }}
                >
                    <div
                        style={{
                            padding: "1.1rem 1.25rem",
                            borderRight: "1px solid var(--border)",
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
                            borderRight: "1px solid var(--border)",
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
                            borderRight: "1px solid var(--border)",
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
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>{t("common.name")}</th>
                                <th>{t("usage.requests")}</th>
                                <th>{t("usage.tokens")}</th>
                                <th>{t("usage.cost")}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {appBreakdown.map((a, i) => (
                                <tr key={a.application_id || i}>
                                    <td style={{ fontWeight: 600 }}>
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
                                    </td>
                                    <td>{a.total_requests.toLocaleString()}</td>
                                    <td>{a.total_tokens.toLocaleString()}</td>
                                    <td style={{ textAlign: "right" }}>
                                        ${a.total_cost.toFixed(4)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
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
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>{t("usage.requestId")}</th>
                                <th>{t("usage.time")}</th>
                                <th>{t("common.status")}</th>
                                <th>{t("usage.model")}</th>
                                <th>{t("usage.tokensInOut")}</th>
                                <th>{t("usage.latency")}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {logs.map((evt) => (
                                <tr key={evt.id}>
                                    <td>
                                        <Mono>
                                            {evt.request_id ||
                                                evt.id.slice(0, 12)}
                                        </Mono>
                                    </td>
                                    <td
                                        style={{
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {new Date(
                                            evt.created_at,
                                        ).toLocaleString()}
                                    </td>
                                    <td>
                                        <span
                                            className={`badge ${evt.status === "success" ? "badge-active" : "badge-unhealthy"}`}
                                            title={evt.error_code || evt.status}
                                        >
                                            {evt.status}
                                            {evt.error_code
                                                ? ` · ${evt.error_code}`
                                                : ""}
                                        </span>
                                    </td>
                                    <td>
                                        <Mono>
                                            {displayModel(evt.model_id)}
                                        </Mono>
                                    </td>
                                    <td style={{ fontSize: "0.85rem" }}>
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
                                            ({evt.total_tokens} total)
                                        </span>
                                    </td>
                                    <td
                                        style={{
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {evt.latency_ms
                                            ? `${evt.latency_ms} ms`
                                            : "—"}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </Panel>
        </div>
    );
}
