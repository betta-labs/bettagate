"use client";

import React, { useCallback, useEffect, useState } from "react";
import { Plus, Trash2, Send, Lock } from "lucide-react";
import { api, getErrorMessage, WebhookEndpoint } from "../../lib/api";
import { useToast } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { PageHeader } from "../../components/ui/PageHeader";
import { DataTable, StatusPill } from "../../components/gateway";

export default function WebhooksPage() {
    const { t } = useI18n();
    const [endpoints, setEndpoints] = useState<WebhookEndpoint[]>([]);
    const [loading, setLoading] = useState(true);
    const toast = useToast();

    // Form State
    const [name, setName] = useState("");
    const [url, setUrl] = useState("");
    const [secret, setSecret] = useState("");

    const loadEndpoints = useCallback(() => {
        setLoading(true);
        api.getWebhooks()
            .then((res) => setEndpoints(res))
            .catch((err: unknown) => toast.error(getErrorMessage(err)))
            .finally(() => setLoading(false));
    }, [toast]);

    useEffect(() => {
        loadEndpoints();
    }, [loadEndpoints]);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name || !url) return;

        try {
            await api.createWebhook({ name, url, secret, events: ["*"] });
            toast.success(t("webhooks.created"));
            setName("");
            setUrl("");
            setSecret("");
            loadEndpoints();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const handleDelete = async (id: string) => {
        if (
            !window.confirm(t("webhooks.deleteConfirm"))
        )
            return;
        try {
            await api.deleteWebhook(id);
            toast.success(t("common.deleted"));
            loadEndpoints();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.deleteFailed")));
        }
    };

    const handleTest = async (epUrl: string, epSecret?: string) => {
        try {
            const res = await api.testWebhook({ url: epUrl, secret: epSecret });
            toast.success(`${t("webhooks.testDispatched")} ${res.url}`);
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    return (
        <div>
            <PageHeader
                title={t("webhooks.title")}
                subtitle={t("webhooks.subtitle")}
            />

            {/* Create Webhook Endpoint Form */}
            <div className="panel" style={{ marginBottom: "2rem" }}>
                <h2
                    style={{
                        fontSize: "1.1rem",
                        fontWeight: 600,
                        marginBottom: "1rem",
                        display: "flex",
                        alignItems: "center",
                        gap: "0.5rem",
                    }}
                >
                    <Plus style={{ width: "18px", height: "18px" }} />{" "}
                    {t("webhooks.add")}
                </h2>
                <form
                    onSubmit={handleCreate}
                    style={{
                        display: "grid",
                        gridTemplateColumns: "1fr 2fr 1fr",
                        gap: "1rem",
                    }}
                >
                    <div>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("webhooks.name")}
                        </label>
                        <input
                            className="input"
                            type="text"
                            placeholder={t("webhooks.namePlaceholder")}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                    </div>

                    <div>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("webhooks.payloadUrl")}
                        </label>
                        <input
                            className="input"
                            type="url"
                            placeholder="https://hooks.slack.com/services/..."
                            value={url}
                            onChange={(e) => setUrl(e.target.value)}
                            required
                        />
                    </div>

                    <div>
                        <label
                            style={{
                                display: "block",
                                fontSize: "0.75rem",
                                color: "var(--muted-foreground)",
                                marginBottom: "0.25rem",
                            }}
                        >
                            {t("webhooks.secretKey")}
                        </label>
                        <input
                            className="input"
                            type="password"
                            placeholder="secret_wh_key..."
                            value={secret}
                            onChange={(e) => setSecret(e.target.value)}
                        />
                    </div>

                    <div
                        style={{
                            gridColumn: "span 3",
                            display: "flex",
                            justifyContent: "flex-end",
                        }}
                    >
                        <button className="btn btn-primary" type="submit">
                            {t("webhooks.register")}
                        </button>
                    </div>
                </form>
            </div>

            {/* Endpoints Table */}
            <div className="panel" style={{ padding: 0, overflow: "hidden" }}>
                {loading ? (
                    <p
                        style={{
                            color: "var(--muted-foreground)",
                            padding: "2rem",
                            textAlign: "center",
                        }}
                    >
                        {t("common.loading")}
                    </p>
                ) : endpoints.length === 0 ? (
                    <p
                        style={{
                            color: "var(--muted-foreground)",
                            padding: "2rem",
                            textAlign: "center",
                        }}
                    >
                        {t("webhooks.empty")}
                    </p>
                ) : (
                    <DataTable
                        columns={[
                            {
                                key: "name",
                                header: t("common.name"),
                                render: (ep: WebhookEndpoint) => (
                                    <span style={{ fontWeight: 600 }}>
                                        {ep.name}
                                    </span>
                                ),
                            },
                            {
                                key: "url",
                                header: t("webhooks.targetUrl"),
                                mono: true,
                                render: (ep: WebhookEndpoint) => ep.url,
                            },
                            {
                                key: "security",
                                header: t("webhooks.security"),
                                render: (ep: WebhookEndpoint) =>
                                    ep.secret ? (
                                        <span
                                            style={{
                                                display: "flex",
                                                alignItems: "center",
                                                gap: "0.25rem",
                                                color: "var(--accent)",
                                                fontSize: "0.75rem",
                                            }}
                                        >
                                            <Lock
                                                style={{
                                                    width: "12px",
                                                    height: "12px",
                                                }}
                                            />{" "}
                                            {t("webhooks.hmacSigned")}
                                        </span>
                                    ) : (
                                        <span
                                            style={{
                                                color: "var(--muted-foreground)",
                                                fontSize: "0.75rem",
                                            }}
                                        >
                                            {t("webhooks.standardHttp")}
                                        </span>
                                    ),
                            },
                            {
                                key: "events",
                                header: t("webhooks.subscribedEvents"),
                                render: (ep: WebhookEndpoint) => (
                                    <span
                                        style={{
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {ep.events.join(", ")}
                                    </span>
                                ),
                            },
                            {
                                key: "status",
                                header: t("common.status"),
                                render: () => (
                                    <StatusPill tone="success" dot>
                                        {t("common.active")}
                                    </StatusPill>
                                ),
                            },
                            {
                                key: "actions",
                                header: t("common.actions"),
                                align: "right",
                                render: (ep: WebhookEndpoint) => (
                                    <div
                                        style={{
                                            display: "flex",
                                            alignItems: "center",
                                            justifyContent: "flex-end",
                                            gap: "0.5rem",
                                        }}
                                    >
                                        <button
                                            onClick={() =>
                                                handleTest(ep.url, ep.secret)
                                            }
                                            className="btn btn-secondary"
                                            style={{
                                                padding: "0.3rem 0.6rem",
                                                fontSize: "0.75rem",
                                            }}
                                            title={t("webhooks.sendTest")}
                                        >
                                            <Send
                                                style={{
                                                    width: "12px",
                                                    height: "12px",
                                                }}
                                            />{" "}
                                            {t("webhooks.test")}
                                        </button>
                                        <button
                                            onClick={() => handleDelete(ep.id)}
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
                                ),
                            },
                        ]}
                        data={endpoints}
                        rowKey={(ep) => ep.id}
                    />
                )}
            </div>
        </div>
    );
}
