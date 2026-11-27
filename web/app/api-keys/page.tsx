"use client";

import React, { useEffect, useState } from "react";
import { api, APIKey, Application, getErrorMessage, Project } from "../../lib/api";
import { Plus, KeyRound, Copy, Check, Trash2, Terminal, Pencil } from "lucide-react";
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
    const [projects, setProjects] = useState<Project[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [editingKey, setEditingKey] = useState<APIKey | null>(null);
    const [showConnectModal, setShowConnectModal] = useState(false);
    const [connectTab, setConnectTab] = useState<"claude" | "codex" | "sdk" | "curl">("claude");
    const [connectGatewayUrl, setConnectGatewayUrl] = useState("http://localhost:8080");
    const [connectModel, setConnectModel] = useState("claude-sonnet-5.5");
    const [connectKeyValue, setConnectKeyValue] = useState("");
    const [snippetCopied, setSnippetCopied] = useState(false);
    const [createdRawKey, setCreatedRawKey] = useState<string | null>(null);
    const [copied, setCopied] = useState(false);

    // Form
    const [name, setName] = useState("");
    const [prefix, setPrefix] = useState("sk-betta-live");
    const [monthlyBudget, setMonthlyBudget] = useState("");
    const [applicationId, setApplicationId] = useState("");
    const [projectId, setProjectId] = useState("");
    const [rpmLimit, setRpmLimit] = useState("");
    const [tpmLimit, setTpmLimit] = useState("");
    const [maxConcurrency, setMaxConcurrency] = useState("");
    const [allowedModels, setAllowedModels] = useState("");
    const [deniedModels, setDeniedModels] = useState("");
    const [submitting, setSubmitting] = useState(false);

    const fetchKeys = async () => {
        setLoading(true);
        try {
            const data = await api.getAPIKeys();
            setKeys(data);
        } catch (err: unknown) {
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
        api.getProjects()
            .then(setProjects)
            .catch(() => setProjects([]));
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim()) {
            toast.error(t("apikeys.nameRequired"));
            return;
        }

        setSubmitting(true);
        try {
            const parsedPayload = {
                name,
                ...(applicationId ? { application_id: applicationId } : {}),
                ...(projectId ? { project_id: projectId } : {}),
                ...(monthlyBudget ? { monthly_budget_usd: parseFloat(monthlyBudget) } : {}),
                ...(rpmLimit ? { rpm_limit: parseInt(rpmLimit, 10) } : {}),
                ...(tpmLimit ? { tpm_limit: parseInt(tpmLimit, 10) } : {}),
                ...(maxConcurrency ? { max_concurrency: parseInt(maxConcurrency, 10) } : {}),
                ...(allowedModels ? { allowed_models: allowedModels.split(",").map((s) => s.trim()).filter(Boolean) } : {}),
                ...(deniedModels ? { denied_models: deniedModels.split(",").map((s) => s.trim()).filter(Boolean) } : {}),
            };
            if (editingKey) {
                await api.updateAPIKey(editingKey.id, parsedPayload);
                setEditingKey(null);
            } else {
                const res = await api.createAPIKey({
                    ...parsedPayload,
                    key_prefix: prefix,
                });
                if (res.raw_key) {
                    setCreatedRawKey(res.raw_key);
                    if (typeof window !== "undefined") {
                        window.sessionStorage.setItem("bettagate_runtime_api_key", res.raw_key);
                    }
                }
            }
            setShowModal(false);
            setName("");
            setMonthlyBudget("");
            setApplicationId("");
            setProjectId("");
            setRpmLimit("");
            setTpmLimit("");
            setMaxConcurrency("");
            setAllowedModels("");
            setDeniedModels("");
            fetchKeys();
            toast.success(t("common.saved"));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("apikeys.generateFailed")));
        } finally {
            setSubmitting(false);
        }
    };

    const openCreateModal = () => {
        setEditingKey(null);
        setName("");
        setPrefix("sk-betta-live");
        setMonthlyBudget("");
        setApplicationId("");
        setProjectId("");
        setRpmLimit("");
        setTpmLimit("");
        setMaxConcurrency("");
        setAllowedModels("");
        setDeniedModels("");
        setShowModal(true);
    };

    const openEditModal = (k: APIKey) => {
        setEditingKey(k);
        setName(k.name);
        setPrefix(k.key_prefix);
        setMonthlyBudget(k.monthly_budget_usd !== undefined ? String(k.monthly_budget_usd) : "");
        setApplicationId(k.application_id || "");
        setProjectId(k.project_id || "");
        setRpmLimit(k.rpm_limit !== undefined ? String(k.rpm_limit) : "");
        setTpmLimit(k.tpm_limit !== undefined ? String(k.tpm_limit) : "");
        setMaxConcurrency(k.max_concurrency !== undefined ? String(k.max_concurrency) : "");
        setAllowedModels(k.allowed_models?.join(", ") || "");
        setDeniedModels(k.denied_models?.join(", ") || "");
        setShowModal(true);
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
            .catch((err: unknown) => {
                toast.error(getErrorMessage(err, t("common.deleteFailed")));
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

    const openConnectModal = (prefillKey?: string) => {
        const defaultGw =
            process.env.NEXT_PUBLIC_GATEWAY_URL ||
            (typeof window !== "undefined"
                ? `${window.location.protocol}//${window.location.hostname}:8080`
                : "http://localhost:8080");
        setConnectGatewayUrl(defaultGw.replace(/\/+$/, ""));
        setConnectKeyValue(prefillKey || createdRawKey || "sk-betta-live-your-key");
        setShowConnectModal(true);
    };

    const getAgentSnippet = () => {
        const gw = connectGatewayUrl.replace(/\/+$/, "");
        const key = connectKeyValue.trim() || "sk-betta-live-your-key";
        const model = connectModel.trim() || "claude-sonnet-5.5";
        switch (connectTab) {
            case "claude":
                return `# Terminal env (Claude Code speaking Anthropic Messages via BettaGate)\nexport ANTHROPIC_BASE_URL="${gw}"\nexport ANTHROPIC_AUTH_TOKEN="${key}"\nexport ANTHROPIC_MODEL="${model}"\nclaude\n\n# Or ~/.claude/settings.json\n{\n  "env": {\n    "ANTHROPIC_BASE_URL": "${gw}",\n    "ANTHROPIC_AUTH_TOKEN": "${key}",\n    "ANTHROPIC_MODEL": "${model}"\n  }\n}`;
            case "codex":
                return `# Terminal env (Codex CLI via BettaGate)\nexport OPENAI_BASE_URL="${gw}/v1"\nexport OPENAI_API_KEY="${key}"\ncodex -m "${model}"\n\n# Or ~/.codex/config.toml\nmodel = "${model}"\nmodel_provider = "bettagate"\n\n[model_providers.bettagate]\nname = "BettaGate"\nbase_url = "${gw}/v1"\nenv_key = "OPENAI_API_KEY"\nwire_api = "responses"`;
            case "sdk":
                return `# Python OpenAI SDK\nfrom openai import OpenAI\n\nclient = OpenAI(base_url="${gw}/v1", api_key="${key}")\nresp = client.chat.completions.create(\n    model="${model}",\n    messages=[{"role": "user", "content": "Hello BettaGate"}],\n)\n\n# TypeScript / Node.js\nimport OpenAI from "openai";\nconst openai = new OpenAI({ baseURL: "${gw}/v1", apiKey: "${key}" });`;
            case "curl":
                return `# OpenAI Chat Completions\ncurl -N ${gw}/v1/chat/completions \\\n  -H "Authorization: Bearer ${key}" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"${model}","stream":true,"messages":[{"role":"user","content":"Hello"}]}'\n\n# Anthropic Messages (supports native Anthropic OR cross-dialect translation)\ncurl -N ${gw}/v1/messages \\\n  -H "x-api-key: ${key}" \\\n  -H "anthropic-version: 2023-06-01" \\\n  -H "Content-Type: application/json" \\\n  -d '{"model":"${model}","max_tokens":1024,"stream":true,"messages":[{"role":"user","content":"Hello"}]}'`;
        }
    };

    const copySnippet = async () => {
        try {
            await navigator.clipboard.writeText(getAgentSnippet());
            setSnippetCopied(true);
            setTimeout(() => setSnippetCopied(false), 2000);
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
                    <div style={{ display: "flex", gap: "0.5rem" }}>
                        <Button
                            variant="secondary"
                            icon={
                                <Terminal style={{ width: "15px", height: "15px" }} />
                            }
                            onClick={() => openConnectModal()}
                        >
                            {t("apikeys.quickConnect")}
                        </Button>
                        <Button
                            variant="primary"
                            icon={
                                <Plus style={{ width: "16px", height: "16px" }} />
                            }
                            onClick={openCreateModal}
                        >
                            {t("apikeys.create")}
                        </Button>
                    </div>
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
                                <Button
                                    variant="secondary"
                                    icon={<Terminal style={{ width: "14px", height: "14px" }} />}
                                    onClick={() => openConnectModal(createdRawKey)}
                                >
                                    {t("apikeys.quickConnect")}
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
                                        <div style={{ display: "inline-flex", gap: "0.4rem" }}>
                                            <Button
                                                variant="ghost"
                                                icon={<Pencil style={{ width: "13px", height: "13px" }} />}
                                                onClick={() => openEditModal(k)}
                                            >
                                                {t("apikeys.edit")}
                                            </Button>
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
                                        </div>
                                    ) : null,
                            },
                        ]}
                        data={keys}
                        rowKey={(k) => k.id}
                    />
                </Card>
            )}

            {/* Create / Edit Key Modal */}
            <Modal
                isOpen={showModal}
                onClose={() => {
                    setShowModal(false);
                    setEditingKey(null);
                }}
                title={editingKey ? t("apikeys.editTitle") : t("apikeys.create")}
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
                                {t("apikeys.project")}
                            </label>
                            <select
                                className="input"
                                value={projectId}
                                onChange={(e) => setProjectId(e.target.value)}
                            >
                                <option value="">{t("common.optional")}</option>
                                {projects.map((p) => (
                                    <option key={p.id} value={p.id}>
                                        {p.name}
                                    </option>
                                ))}
                            </select>
                        </div>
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
                            marginTop: "1rem",
                            padding: "1rem",
                            background: "var(--secondary-surface)",
                            borderRadius: "var(--radius)",
                            border: "1px solid var(--border)",
                        }}
                    >
                        <h4 style={{ fontSize: "0.85rem", fontWeight: 600, marginBottom: "0.75rem" }}>
                            {t("apikeys.governance")}
                        </h4>
                        
                        <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: "1rem", marginBottom: "1rem" }}>
                            <div>
                                <label style={{ fontSize: "0.75rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.2rem" }}>
                                    {t("apikeys.rpmLimit")}
                                </label>
                                <input
                                    type="number"
                                    className="input"
                                    value={rpmLimit}
                                    onChange={(e) => setRpmLimit(e.target.value)}
                                    placeholder="RPM"
                                />
                            </div>
                            <div>
                                <label style={{ fontSize: "0.75rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.2rem" }}>
                                    {t("apikeys.tpmLimit")}
                                </label>
                                <input
                                    type="number"
                                    className="input"
                                    value={tpmLimit}
                                    onChange={(e) => setTpmLimit(e.target.value)}
                                    placeholder="TPM"
                                />
                            </div>
                            <div>
                                <label style={{ fontSize: "0.75rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.2rem" }}>
                                    Concurrency
                                </label>
                                <input
                                    type="number"
                                    className="input"
                                    value={maxConcurrency}
                                    onChange={(e) => setMaxConcurrency(e.target.value)}
                                    placeholder="Max"
                                />
                            </div>
                        </div>

                        <div style={{ marginBottom: "1rem" }}>
                            <label style={{ fontSize: "0.75rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.2rem" }}>
                                {t("apikeys.allowedModels")}
                            </label>
                            <input
                                type="text"
                                className="input"
                                value={allowedModels}
                                onChange={(e) => setAllowedModels(e.target.value)}
                                placeholder={t("apikeys.allowedModelsPlaceholder")}
                            />
                        </div>

                        <div>
                            <label style={{ fontSize: "0.75rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.2rem" }}>
                                {t("apikeys.deniedModels")}
                            </label>
                            <input
                                type="text"
                                className="input"
                                value={deniedModels}
                                onChange={(e) => setDeniedModels(e.target.value)}
                                placeholder={t("apikeys.deniedModelsPlaceholder")}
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
                            {editingKey ? t("common.save") : t("apikeys.generate")}
                        </Button>
                    </div>
                </form>
            </Modal>

            {/* Quick Connect Coding Agent / SDK Modal */}
            <Modal
                isOpen={showConnectModal}
                onClose={() => setShowConnectModal(false)}
                title={t("apikeys.quickConnectTitle")}
                maxWidth="660px"
            >
                <div style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <p style={{ fontSize: "0.84rem", color: "var(--muted-foreground)", margin: 0 }}>
                        {t("apikeys.quickConnectDesc")}
                    </p>

                    <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: "0.75rem" }}>
                        <div>
                            <label style={{ fontSize: "0.78rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.3rem" }}>
                                {t("apikeys.gatewayUrl")}
                            </label>
                            <input
                                type="text"
                                className="input"
                                value={connectGatewayUrl}
                                onChange={(e) => setConnectGatewayUrl(e.target.value)}
                            />
                        </div>
                        <div>
                            <label style={{ fontSize: "0.78rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.3rem" }}>
                                {t("apikeys.sampleModel")}
                            </label>
                            <input
                                type="text"
                                className="input"
                                value={connectModel}
                                onChange={(e) => setConnectModel(e.target.value)}
                                placeholder="claude-sonnet-4-6 / deepseek-reasoner / gpt-5.2"
                            />
                        </div>
                    </div>

                    <div>
                        <label style={{ fontSize: "0.78rem", fontWeight: 600, color: "var(--muted-foreground)", display: "block", marginBottom: "0.3rem" }}>
                            API Key
                        </label>
                        <input
                            type="text"
                            className="input"
                            value={connectKeyValue}
                            onChange={(e) => setConnectKeyValue(e.target.value)}
                            style={{ fontFamily: "var(--font-mono)", fontSize: "0.82rem" }}
                        />
                    </div>

                    <div style={{ display: "flex", gap: "0.4rem", borderBottom: "1px solid var(--border)", paddingBottom: "0.5rem" }}>
                        {(
                            [
                                { id: "claude", label: "Claude Code" },
                                { id: "codex", label: "Codex CLI" },
                                { id: "sdk", label: "OpenAI SDK" },
                                { id: "curl", label: "cURL" },
                            ] as const
                        ).map((tab) => (
                            <Button
                                key={tab.id}
                                type="button"
                                variant={connectTab === tab.id ? "primary" : "ghost"}
                                onClick={() => setConnectTab(tab.id)}
                            >
                                {tab.label}
                            </Button>
                        ))}
                    </div>

                    <pre
                        style={{
                            margin: 0,
                            padding: "0.9rem 1rem",
                            background: "var(--terminal)",
                            color: "var(--terminal-foreground)",
                            border: "1px solid var(--border-strong)",
                            borderRadius: "var(--radius)",
                            fontSize: "0.8rem",
                            fontFamily: "var(--font-mono)",
                            overflowX: "auto",
                            lineHeight: 1.5,
                        }}
                    >
                        {getAgentSnippet()}
                    </pre>

                    <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.6rem" }}>
                        <Button type="button" variant="ghost" onClick={() => setShowConnectModal(false)}>
                            {t("common.cancel")}
                        </Button>
                        <Button
                            type="button"
                            variant="primary"
                            icon={snippetCopied ? <Check style={{ width: "14px", height: "14px" }} /> : <Copy style={{ width: "14px", height: "14px" }} />}
                            onClick={copySnippet}
                        >
                            {snippetCopied ? t("apikeys.copied") : t("apikeys.copySnippet")}
                        </Button>
                    </div>
                </div>
            </Modal>
        </div>
    );
}
