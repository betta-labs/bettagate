"use client";

import React, { useEffect, useState } from "react";
import { api, APIKey } from "../../lib/api";
import { Plus, KeyRound, Copy, Check, ShieldAlert, Trash2 } from "lucide-react";
import {
    PageHeader,
    Card,
    Badge,
    Button,
    Modal,
    EmptyState,
    LoadingSpinner,
    useToast,
} from "../../components/ui";

export default function APIKeysPage() {
    const toast = useToast();
    const [keys, setKeys] = useState<APIKey[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [createdRawKey, setCreatedRawKey] = useState<string | null>(null);
    const [copied, setCopied] = useState(false);

    // Form
    const [name, setName] = useState("");
    const [prefix, setPrefix] = useState("sk-betta-live");
    const [monthlyBudget, setMonthlyBudget] = useState("");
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
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim()) {
            toast.error("Key name is required");
            return;
        }

        setSubmitting(true);
        try {
            const res = await api.createAPIKey({
                name,
                key_prefix: prefix,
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
            fetchKeys();
            toast.success("Saved successfully");
        } catch (err: any) {
            toast.error(err.message || "Failed to generate key");
        } finally {
            setSubmitting(false);
        }
    };

    const handleRevoke = (id: string, keyName: string) => {
        if (
            !window.confirm(
                `Revoke API key "${keyName}"? This cannot be undone.`,
            )
        )
            return;
        api.revokeAPIKey(id)
            .then(() => {
                fetchKeys();
                toast.success("Deleted successfully");
            })
            .catch((err: any) => {
                toast.error(err.message || "Delete failed");
            });
    };

    const copyToClipboard = (text: string) => {
        navigator.clipboard.writeText(text);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    return (
        <div>
            <PageHeader
                title="API Keys"
                subtitle="Manage access keys for client applications, employees, and downstream services."
                badge={`${keys.length} Keys`}
                action={
                    <Button
                        variant="primary"
                        icon={
                            <Plus style={{ width: "16px", height: "16px" }} />
                        }
                        onClick={() => setShowModal(true)}
                    >
                        Create API Key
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
                                <span>API Key Generated Successfully!</span>
                            </div>
                            <p
                                style={{
                                    fontSize: "0.8rem",
                                    color: "var(--muted-foreground)",
                                    marginTop: "0.3rem",
                                }}
                            >
                                Please save this secret key immediately. For
                                security reasons, you will not be able to view
                                it again.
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
                                    {copied ? "Copied!" : "Copy Key"}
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
                            Dismiss
                        </button>
                    </div>
                </Card>
            )}

            {/* Content Table / Empty State */}
            {loading ? (
                <LoadingSpinner label="Loading API Keys..." />
            ) : keys.length === 0 ? (
                <EmptyState
                    icon={
                        <KeyRound style={{ width: "32px", height: "32px" }} />
                    }
                    title="No API Keys Generated Yet"
                    description="Generate an API key to allow client applications, developers, or LLM SDKs to authenticate against BettaGate."
                    actionText="Generate API Key"
                    onAction={() => setShowModal(true)}
                />
            ) : (
                <Card style={{ padding: 0, overflow: "hidden" }}>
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
                                    borderBottom: "1px solid var(--border)",
                                    backgroundColor: "var(--surface-sunken)",
                                }}
                            >
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    Name
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    Key Hint
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    Monthly Budget
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    Status
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                    }}
                                >
                                    Created At
                                </th>
                                <th
                                    style={{
                                        padding: "0.85rem 1.25rem",
                                        color: "var(--muted-foreground)",
                                        fontWeight: 600,
                                        textAlign: "right",
                                    }}
                                >
                                    Actions
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {keys.map((k) => (
                                <tr
                                    key={k.id}
                                    style={{
                                        borderBottom: "1px solid var(--border)",
                                    }}
                                >
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            fontWeight: 600,
                                            color: "var(--foreground)",
                                        }}
                                    >
                                        <div
                                            style={{
                                                display: "flex",
                                                alignItems: "center",
                                                gap: "0.5rem",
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
                                    </td>
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            fontFamily: "var(--font-mono)",
                                            fontSize: "0.8rem",
                                            color: "var(--muted-foreground)",
                                        }}
                                    >
                                        {k.key_prefix}...
                                        {k.key_hash
                                            ? k.key_hash.slice(-4)
                                            : "****"}
                                    </td>
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            color: "var(--muted-foreground)",
                                        }}
                                    >
                                        {k.monthly_budget_usd
                                            ? `$${k.monthly_budget_usd.toFixed(2)}/mo`
                                            : "Unlimited"}
                                    </td>
                                    <td style={{ padding: "0.9rem 1.25rem" }}>
                                        <Badge
                                            variant={
                                                k.status === "active"
                                                    ? "active"
                                                    : "disabled"
                                            }
                                        >
                                            {k.status}
                                        </Badge>
                                    </td>
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            color: "var(--muted-foreground)",
                                            fontSize: "0.8rem",
                                        }}
                                    >
                                        {new Date(
                                            k.created_at,
                                        ).toLocaleDateString()}
                                    </td>
                                    <td
                                        style={{
                                            padding: "0.9rem 1.25rem",
                                            textAlign: "right",
                                        }}
                                    >
                                        {k.status === "active" && (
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
                                                Revoke
                                            </Button>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </Card>
            )}

            {/* Create Key Modal */}
            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title="Create New API Key"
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
                            Key Name / App Label
                        </label>
                        <input
                            type="text"
                            className="input"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            placeholder="e.g. Marketing Assistant / Developer Key"
                            required
                        />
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
                                Key Prefix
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
                                Monthly Budget ($ USD)
                            </label>
                            <input
                                type="number"
                                step="0.01"
                                className="input"
                                value={monthlyBudget}
                                onChange={(e) =>
                                    setMonthlyBudget(e.target.value)
                                }
                                placeholder="Optional e.g. 50.00"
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
                            Cancel
                        </Button>
                        <Button
                            type="submit"
                            variant="primary"
                            loading={submitting}
                        >
                            Generate API Key
                        </Button>
                    </div>
                </form>
            </Modal>
        </div>
    );
}
