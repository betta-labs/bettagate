"use client";

import React, { useEffect, useState } from "react";
import { api, APIKey, Application } from "../../lib/api";
import { Plus, KeyRound, Copy, Check, Trash2 } from "lucide-react";
import { useI18n } from "../../lib/i18n";
import {
    PageHeader,
    Card,
    Button,
    Modal,
    EmptyState,
    LoadingSpinner,
    useToast,
} from "../../components/ui";
import { DataTable, StatusPill } from "../../components/gateway";

export default function APIKeysPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [keys, setKeys] = useState<APIKey[]>([]);
    const [applications, setApplications] = useState<Application[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [createdRawKey, setCreatedRawKey] = useState<string | null>(null);
    const [copied, setCopied] = useState(false);

    // Form
    const [name, setName] = useState("");
    const [prefix, setPrefix] = useState("sk-betta-live");
    const [monthlyBudget, setMonthlyBudget] = useState("");
    const [applicationId, setApplicationId] = useState("");
    const [submitting, setSubmitting] = useState(false);

    const fetchKeys = async () => {
        setLoading(true);
        try {
            const data = await api.getAPIKeys();
            setKeys(data);
        } catch (err: any) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchKeys();
        api.getApplications()
            .then(setApplications)
            .catch(() => setApplications([]));
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim()) {
            toast.error(t("apikeys.nameRequired"));
            return;
        }

        setSubmitting(true);
        try {
            const res = await api.createAPIKey({
                name,
                key_prefix: prefix,
                ...(applicationId ? { application_id: applicationId } : {}),
                ...(monthlyBudget
                    ? { monthly_budget_usd: parseFloat(monthlyBudget) }
                    : {}),
            });
            if (res.raw_key) {
                setCreatedRawKey(res.raw_key);
            }
            setShowModal(false);
            setName("");
            setMonthlyBudget("");
            setApplicationId("");
            fetchKeys();
            toast.success(t("common.saved"));
        } catch (err: any) {
            toast.error(err.message || t("apikeys.generateFailed"));
        } finally {
            setSubmitting(false);
        }
    };

    const handleRevoke = (id: string, keyName: string) => {
        if (
            !window.confirm(
                t("apikeys.revokeConfirm").replace("{name}", keyName),
            )
        )
            return;
        api.revokeAPIKey(id)
            .then(() => {
                fetchKeys();
                toast.success(t("common.deleted"));
            })
            .catch((err: any) => {
                toast.error(err.message || t("common.deleteFailed"));
            });
    };

    const copyToClipboard = async (text: string) => {
        try {
            await navigator.clipboard.writeText(text);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        } catch {
            toast.error("Copy failed — clipboard unavailable");
        }
    };

    return (
        <div>
            <PageHeader
                title={t("apikeys.title")}
                subtitle={t("apikeys.subtitle")}
                badge={`${keys.length} ${t("apikeys.keys")}`}
                action={
                    <Button
                        variant="primary"
                        icon={
                            <Plus style={{ width: "16px", height: "16px" }} />
                        }
                        onClick={() => setShowModal(true)}
                    >
                        {t("apikeys.create")}
                    </Button>
                }
            />

            {/* Raw Key Newly Generated Banner */}
            {createdRawKey && (
                <Card
                    style={{
                        backgroundColor: "var(--success-surface)",
                        borderColor: "var(--success)",
                        marginBottom: "1.5rem",
                    }}
                >
                    <div
                        style={{
                            display: "flex",
                            alignItems: "flex-start",
                            justifyContent: "space-between",
                            gap: "1rem",
                        }}
                    >
                        <div>
                            <div
                                style={{
                                    display: "flex",
                                    alignItems: "center",
                                    gap: "0.5rem",
                                    color: "var(--success)",
                                    fontWeight: 600,
                                    fontSize: "0.95rem",
                                }}
                            >
                                <Check
                                    style={{ width: "18px", height: "18px" }}
                                />
                                <span>{t("apikeys.generated")}</span>
                            </div>
                            <p
                                style={{
                                    fontSize: "0.8rem",
                                    color: "var(--muted-foreground)",
                                    marginTop: "0.3rem",
                                }}
                            >
                                {t("apikeys.saveWarning")}
                            </p>
                            <div
                                style={{
                                    display: "flex",
                                    alignItems: "center",
                                    gap: "0.5rem",
                                    marginTop: "0.75rem",
                                }}
                            >
                                <code
                                    style={{
                                        padding: "0.5rem 0.8rem",
                                        background: "var(--terminal)",
                                        border: "1px solid var(--border-strong)",
                                        borderRadius: "var(--radius)",
                                        fontSize: "0.85rem",
                                        color: "var(--terminal-foreground)",
                                        fontFamily: "var(--font-mono)",
                                    }}
                                >
                                    {createdRawKey}
                                </code>
                                <Button
                                    variant="secondary"
                                    icon={
                                        copied ? (
                                            <Check
                                                style={{
                                                    width: "14px",
                                                    height: "14px",
                                                    color: "var(--success)",
                                                }}
                                            />
                                        ) : (
                                            <Copy
                                                style={{
                                                    width: "14px",
                                                    height: "14px",
                                                }}
                                            />
                                        )
                                    }
                                    onClick={() =>
                                        copyToClipboard(createdRawKey)
                                    }
                                >
                                    {copied ? t("apikeys.copied") : t("apikeys.copyKey")}
                                </Button>
                            </div>
                        </div>
                        <button
                            onClick={() => setCreatedRawKey(null)}
                            style={{
                                background: "none",
                                border: "none",
                                color: "var(--muted-foreground)",
                                cursor: "pointer",
                            }}
                        >
                            {t("common.dismiss")}
                        </button>
                    </div>
                </Card>
            )}

            {/* Content Table / Empty State */}
            {loading ? (
                <LoadingSpinner label={t("common.loading")} />
            ) : keys.length === 0 ? (
                <EmptyState
                    icon={
                        <KeyRound style={{ width: "32px", height: "32px" }} />
                    }
                    title={t("apikeys.emptyTitle")}
                    description={t("apikeys.emptyDesc")}
                    actionText={t("apikeys.generate")}
                    onAction={() => setShowModal(true)}
                />
            ) : (
                <Card style={{ padding: 0, overflow: "hidden" }}>
                    <DataTable
                        columns={[
                            {
                                key: "name",
                                header: t("common.name"),
                                render: (k: APIKey) => (
                                    <div
                                        style={{
                                            display: "flex",
                                            alignItems: "center",
                                            gap: "0.5rem",
                                            fontWeight: 600,
                                        }}
                                    >
                                        <KeyRound
                                            style={{
                                                width: "16px",
                                                height: "16px",
                                                color: "var(--muted-foreground)",
                                            }}
                                        />
                                        <span>{k.name}</span>
                                    </div>
                                ),
                            },
                            {
                                key: "hint",
                                header: t("apikeys.keyHint"),
                                mono: true,
                                render: (k: APIKey) =>
                                    `${k.key_prefix}...${
                                        k.key_hash
                                            ? k.key_hash.slice(-4)
                                            : "****"
                                    }`,
                            },
                            {
                                key: "budget",
                                header: t("apikeys.monthlyBudget"),
                                render: (k: APIKey) =>
                                    k.monthly_budget_usd
                                        ? `$${k.monthly_budget_usd.toFixed(2)}/mo`
                                        : t("apikeys.unlimited"),
                            },
                            {
                                key: "application",
                                header: t("apikeys.application"),
                                render: (k: APIKey) => {
                                    const app = applications.find(
                                        (a) => a.id === k.application_id,
                                    );
                                    return app
                                        ? app.name
                                        : t("apikeys.defaultApp");
                                },
                            },
                            {
                                key: "status",
                                header: t("common.status"),
                                render: (k: APIKey) => (
                                    <StatusPill
                                        tone={
                                            k.status === "active"
                                                ? "success"
                                                : "neutral"
                                        }
                                        dot={k.status === "active"}
                                    >
                                        {k.status}
                                    </StatusPill>
                                ),
                            },
                            {
                                key: "created",
                                header: t("apikeys.createdAt"),
                                render: (k: APIKey) => (
                                    <span
                                        style={{
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {new Date(
                                            k.created_at,
                                        ).toLocaleDateString()}
                                    </span>
                                ),
                            },
                            {
                                key: "actions",
                                header: t("common.actions"),
                                align: "right",
                                render: (k: APIKey) =>
                                    k.status === "active" ? (
                                        <Button
                                            variant="danger"
                                            icon={
                                                <Trash2
                                                    style={{
                                                        width: "14px",
                                                        height: "14px",
                                                    }}
                                                />
                                            }
                                            onClick={() =>
                                                handleRevoke(k.id, k.name)
                                            }
                                        >
                                            {t("apikeys.revoke")}
                                        </Button>
                                    ) : null,
                            },
                        ]}
                        data={keys}
                        rowKey={(k) => k.id}
                    />
                </Card>
            )}

            {/* Create Key Modal */}
            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title={t("apikeys.create")}
                maxWidth="500px"
            >
                <form
                    onSubmit={handleCreate}
                    style={{
                        display: "flex",
                        flexDirection: "column",
                        gap: "1rem",
                    }}
                >
                    <div>
                        <label
                            style={{
                                fontSize: "0.8rem",
                                fontWeight: 600,
                                color: "var(--muted-foreground)",
                                display: "block",
                                marginBottom: "0.3rem",
                            }}
                        >
                            {t("apikeys.nameLabel")}
                        </label>
                        <input
                            type="text"
                            className="input"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            placeholder={t("apikeys.namePlaceholder")}
                            required
                        />
                    </div>

                    <div>
                        <label
                            style={{
                                fontSize: "0.8rem",
                                fontWeight: 600,
                                color: "var(--muted-foreground)",
                                display: "block",
                                marginBottom: "0.3rem",
                            }}
                        >
                            {t("apikeys.application")}
                        </label>
                        <select
                            className="input"
                            value={applicationId}
                            onChange={(e) => setApplicationId(e.target.value)}
                        >
                            <option value="">{t("apikeys.defaultApp")}</option>
                            {applications.map((a) => (
                                <option key={a.id} value={a.id}>
                                    {a.name}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div
                        style={{
                            display: "grid",
                            gridTemplateColumns: "1fr 1fr",
                            gap: "1rem",
                        }}
                    >
                        <div>
                            <label
                                style={{
                                    fontSize: "0.8rem",
                                    fontWeight: 600,
                                    color: "var(--muted-foreground)",
                                    display: "block",
                                    marginBottom: "0.3rem",
                                }}
                            >
                                {t("apikeys.prefix")}
                            </label>
                            <select
                                className="input"
                                value={prefix}
                                onChange={(e) => setPrefix(e.target.value)}
                            >
                                <option value="sk-betta-live">
                                    sk-betta-live
                                </option>
                                <option value="sk-betta-dev">
                                    sk-betta-dev
                                </option>
                                <option value="sk-betta-test">
                                    sk-betta-test
                                </option>
                            </select>
                        </div>
                        <div>
                            <label
                                style={{
                                    fontSize: "0.8rem",
                                    fontWeight: 600,
                                    color: "var(--muted-foreground)",
                                    display: "block",
                                    marginBottom: "0.3rem",
                                }}
                            >
                                {t("apikeys.budgetLabel")}
                            </label>
                            <input
                                type="number"
                                step="0.01"
                                className="input"
                                value={monthlyBudget}
                                onChange={(e) =>
                                    setMonthlyBudget(e.target.value)
                                }
                                placeholder={t("apikeys.budgetPlaceholder")}
                            />
                        </div>
                    </div>

                    <div
                        style={{
                            display: "flex",
                            justifyContent: "flex-end",
                            gap: "0.75rem",
                            marginTop: "0.5rem",
                        }}
                    >
                        <Button
                            type="button"
                            variant="ghost"
                            onClick={() => setShowModal(false)}
                        >
                            {t("common.cancel")}
                        </Button>
                        <Button
                            type="submit"
                            variant="primary"
                            loading={submitting}
                        >
                            {t("apikeys.generate")}
                        </Button>
                    </div>
                </form>
            </Modal>
        </div>
    );
}
