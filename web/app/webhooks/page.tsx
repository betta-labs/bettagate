"use client";

import React, { useEffect, useState } from "react";
import { Bell, Plus, Trash2, CheckCircle2, Send, Lock } from "lucide-react";
import { api, WebhookEndpoint } from "../../lib/api";
import { useToast } from "../../components/ui";

export default function WebhooksPage() {
    const [endpoints, setEndpoints] = useState<WebhookEndpoint[]>([]);
    const [loading, setLoading] = useState(true);
    const toast = useToast();

    // Form State
    const [name, setName] = useState("");
    const [url, setUrl] = useState("");
    const [secret, setSecret] = useState("");

    const loadEndpoints = () => {
        setLoading(true);
        api.getWebhooks()
            .then((res) => setEndpoints(res))
            .catch((err) => toast.error(err.message))
            .finally(() => setLoading(false));
    };

    useEffect(() => {
        loadEndpoints();
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name || !url) return;

        try {
            await api.createWebhook({ name, url, secret, events: ["*"] });
            toast.success("Webhook created successfully");
            setName("");
            setUrl("");
            setSecret("");
            loadEndpoints();
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    const handleDelete = async (id: string) => {
        if (
            !window.confirm(
                "Delete this webhook endpoint? This cannot be undone.",
            )
        )
            return;
        try {
            await api.deleteWebhook(id);
            toast.success("Deleted successfully");
            loadEndpoints();
        } catch (err: any) {
            toast.error(err.message || "Delete failed");
        }
    };

    const handleTest = async (epUrl: string, epSecret?: string) => {
        try {
            const res = await api.testWebhook({ url: epUrl, secret: epSecret });
            toast.success(`Test Event Dispatched to ${res.url}`);
        } catch (err: any) {
            toast.error(err.message);
        }
    };

    return (
        <div>
            <header style={{ marginBottom: "2rem" }}>
                <h1 style={{ fontSize: "1.75rem", fontWeight: 700 }}>
                    Webhook Notifications
                </h1>
                <p
                    style={{
                        color: "var(--muted-foreground)",
                        fontSize: "0.875rem",
                        marginTop: "0.25rem",
                    }}
                >
                    Configure real-time Webhook endpoints for circuit breaker
                    trips, budget alerts, and guardrail blocks.
                </p>
            </header>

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
                    <Plus style={{ width: "18px", height: "18px" }} /> Add
                    Webhook Endpoint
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
                            Endpoint Name
                        </label>
                        <input
                            className="input-field"
                            type="text"
                            placeholder="e.g. Slack Alert Channel"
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
                            Payload Target URL
                        </label>
                        <input
                            className="input-field"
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
                            HMAC Secret Key (Optional)
                        </label>
                        <input
                            className="input-field"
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
                            Register Endpoint
                        </button>
                    </div>
                </form>
            </div>

            {/* Endpoints Table */}
            <div className="panel" style={{ padding: 0, overflow: "hidden" }}>
                <table
                    style={{
                        width: "100%",
                        borderCollapse: "collapse",
                        textAlign: "left",
                        fontSize: "0.875rem",
                    }}
                >
                    <thead>
                        <tr
                            style={{
                                backgroundColor: "var(--surface-sunken)",
                                borderBottom: "1px solid var(--border)",
                            }}
                        >
                            <th style={{ padding: "1rem" }}>Name</th>
                            <th style={{ padding: "1rem" }}>Target URL</th>
                            <th style={{ padding: "1rem" }}>Security</th>
                            <th style={{ padding: "1rem" }}>
                                Subscribed Events
                            </th>
                            <th style={{ padding: "1rem" }}>Status</th>
                            <th style={{ padding: "1rem", textAlign: "right" }}>
                                Actions
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {loading ? (
                            <tr>
                                <td
                                    colSpan={6}
                                    style={{
                                        padding: "2rem",
                                        textAlign: "center",
                                        color: "var(--muted-foreground)",
                                    }}
                                >
                                    Loading endpoints...
                                </td>
                            </tr>
                        ) : endpoints.length === 0 ? (
                            <tr>
                                <td
                                    colSpan={6}
                                    style={{
                                        padding: "2rem",
                                        textAlign: "center",
                                        color: "var(--muted-foreground)",
                                    }}
                                >
                                    No Webhook endpoints registered yet.
                                </td>
                            </tr>
                        ) : (
                            endpoints.map((ep) => (
                                <tr
                                    key={ep.id}
                                    style={{
                                        borderBottom: "1px solid var(--border)",
                                    }}
                                >
                                    <td
                                        style={{
                                            padding: "1rem",
                                            fontWeight: 600,
                                        }}
                                    >
                                        {ep.name}
                                    </td>
                                    <td
                                        style={{
                                            padding: "1rem",
                                            color: "var(--muted-foreground)",
                                            fontFamily: "var(--font-mono)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {ep.url}
                                    </td>
                                    <td style={{ padding: "1rem" }}>
                                        {ep.secret ? (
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
                                                HMAC Signed
                                            </span>
                                        ) : (
                                            <span
                                                style={{
                                                    color: "var(--muted-foreground)",
                                                    fontSize: "0.75rem",
                                                }}
                                            >
                                                Standard HTTP
                                            </span>
                                        )}
                                    </td>
                                    <td
                                        style={{
                                            padding: "1rem",
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {ep.events.join(", ")}
                                    </td>
                                    <td style={{ padding: "1rem" }}>
                                        <span
                                            style={{
                                                display: "flex",
                                                alignItems: "center",
                                                gap: "0.35rem",
                                                color: "var(--success)",
                                                fontSize: "0.75rem",
                                            }}
                                        >
                                            <CheckCircle2
                                                style={{
                                                    width: "14px",
                                                    height: "14px",
                                                }}
                                            />{" "}
                                            Active
                                        </span>
                                    </td>
                                    <td
                                        style={{
                                            padding: "1rem",
                                            textAlign: "right",
                                        }}
                                    >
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
                                                    handleTest(
                                                        ep.url,
                                                        ep.secret,
                                                    )
                                                }
                                                className="btn btn-secondary"
                                                style={{
                                                    padding: "0.3rem 0.6rem",
                                                    fontSize: "0.75rem",
                                                }}
                                                title="Send Test Payload"
                                            >
                                                <Send
                                                    style={{
                                                        width: "12px",
                                                        height: "12px",
                                                    }}
                                                />{" "}
                                                Test
                                            </button>
                                            <button
                                                onClick={() =>
                                                    handleDelete(ep.id)
                                                }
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
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>
        </div>
    );
}
