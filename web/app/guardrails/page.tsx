"use client";

import React, { useEffect, useState } from "react";
import {
    ShieldAlert,
    Plus,
    Trash2,
    AlertTriangle,
    ShieldCheck,
    Lock,
    KeyRound,
    CreditCard,
    FileText,
    Fingerprint,
} from "lucide-react";
import { api, GuardrailRule } from "../../lib/api";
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

export default function GuardrailsPage() {
    const { t } = useI18n();
    const [rules, setRules] = useState<GuardrailRule[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [submitting, setSubmitting] = useState(false);
    const toast = useToast();

    // Form State
    const [name, setName] = useState("");
    const [category, setCategory] = useState<
        "prompt_injection" | "jailbreak" | "pii" | "keyword_blacklist"
    >("prompt_injection");
    const [action, setAction] = useState<"block" | "log" | "sanitize">("block");
    const [patternsInput, setPatternsInput] = useState("");

    const loadRules = () => {
        setLoading(true);
        api.getGuardrails()
            .then((res) => setRules(res))
            .catch((err: unknown) => {
                const msg = err instanceof Error ? err.message : t("common.error");
                toast.error(msg);
            })
            .finally(() => setLoading(false));
    };

    useEffect(() => {
        loadRules();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim() || !patternsInput.trim()) return;

        const patterns = patternsInput
            .split("\n")
            .map((p) => p.trim())
            .filter((p) => p.length > 0);

        setSubmitting(true);
        try {
            await api.createGuardrail({ name: name.trim(), category, action, patterns });
            toast.success(t("guardrails.created"));
            setName("");
            setPatternsInput("");
            setShowModal(false);
            loadRules();
        } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : t("common.error");
            toast.error(msg);
        } finally {
            setSubmitting(false);
        }
    };

    const handleDelete = async (id: string) => {
        if (!window.confirm(t("guardrails.deleteConfirm"))) return;
        try {
            await api.deleteGuardrail(id);
            toast.success(t("common.deleted"));
            loadRules();
        } catch (err: unknown) {
            const msg = err instanceof Error ? err.message : t("common.deleteFailed");
            toast.error(msg);
        }
    };

    const piiEntities = [
        { name: "中国居民身份证", type: "IDCARD", check: "ISO 7064:MOD 11-2 校验码", icon: Fingerprint },
        { name: "银行卡 / 信用卡", type: "BANKCARD", check: "Luhn 模 10 算法", icon: CreditCard },
        { name: "统一社会信用代码", type: "USCC", check: "GB 32100-2015 算法", icon: FileText },
        { name: "云凭证 / API 密钥", type: "APIKEY", check: "OpenAI/Anthropic/AWS/GitHub", icon: KeyRound },
        { name: "JWT 鉴权凭证", type: "JWT", check: "RFC 7519 规范结构", icon: Lock },
        { name: "手机与邮箱", type: "PHONE / EMAIL", check: "E.164 & RFC 5322", icon: ShieldCheck },
    ];

    return (
        <div>
            <PageHeader
                title={t("guardrails.title")}
                subtitle={t("guardrails.subtitle")}
                action={
                    <Button onClick={() => setShowModal(true)}>
                        <Plus style={{ width: "16px", height: "16px", marginRight: "0.4rem" }} />
                        {t("guardrails.create")}
                    </Button>
                }
            />

            {/* Overview Cards */}
            <div
                style={{
                    display: "grid",
                    gridTemplateColumns: "repeat(3, 1fr)",
                    gap: "1.25rem",
                    marginBottom: "1.5rem",
                    alignItems: "start",
                }}
            >
                <div className="panel">
                    <div
                        style={{
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                        }}
                    >
                        <span style={{ color: "var(--muted-foreground)", fontSize: "0.85rem" }}>
                            {t("guardrails.heuristicEngine")}
                        </span>
                        <ShieldCheck style={{ color: "var(--success)", width: "20px", height: "20px" }} />
                    </div>
                    <p style={{ fontSize: "1.25rem", fontWeight: 700, marginTop: "0.5rem", color: "var(--success)" }}>
                        {t("common.active")}
                    </p>
                    <p style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", marginTop: "0.25rem" }}>
                        {t("guardrails.heuristicDesc")}
                    </p>
                </div>

                <div className="panel">
                    <div
                        style={{
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                        }}
                    >
                        <span style={{ color: "var(--muted-foreground)", fontSize: "0.85rem" }}>
                            {t("guardrails.customRules")}
                        </span>
                        <ShieldAlert style={{ color: "var(--accent)", width: "20px", height: "20px" }} />
                    </div>
                    <p style={{ fontSize: "1.5rem", fontWeight: 700, marginTop: "0.5rem" }}>
                        {rules.length}
                    </p>
                    <p style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", marginTop: "0.25rem" }}>
                        已配置的自定义注入与关键词规则
                    </p>
                </div>

                <div className="panel">
                    <div
                        style={{
                            display: "flex",
                            alignItems: "center",
                            justifyContent: "space-between",
                        }}
                    >
                        <span style={{ color: "var(--muted-foreground)", fontSize: "0.85rem" }}>
                            {t("guardrails.pipelineLayer")}
                        </span>
                        <AlertTriangle style={{ color: "var(--warning)", width: "20px", height: "20px" }} />
                    </div>
                    <p style={{ fontSize: "1.25rem", fontWeight: 700, marginTop: "0.5rem", color: "var(--warning)" }}>
                        {t("guardrails.step2PreCall")}
                    </p>
                    <p style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", marginTop: "0.25rem" }}>
                        {t("guardrails.zeroCost")}
                    </p>
                </div>
            </div>

            {/* Built-in Enterprise PII Shield Status */}
            <div className="panel" style={{ marginBottom: "1.5rem", padding: "1.25rem" }}>
                <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: "1rem" }}>
                    <div>
                        <h3 style={{ fontSize: "1rem", fontWeight: 600, color: "var(--foreground)" }}>
                            企业级 PII 凭证与隐私防护引擎 (Built-in Plugin)
                        </h3>
                        <p style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", marginTop: "0.2rem" }}>
                            通过可插拔插件在请求到达大模型前自动完成敏感凭证脱敏与双向会话还原，支持 Mask、Redact、Block 等多种处置策略。
                        </p>
                    </div>
                    <StatusPill tone="success" dot>
                        ACTIVE
                    </StatusPill>
                </div>

                <div
                    style={{
                        display: "grid",
                        gridTemplateColumns: "repeat(auto-fill, minmax(220px, 1fr))",
                        gap: "0.75rem",
                    }}
                >
                    {piiEntities.map((ent) => {
                        const Icon = ent.icon;
                        return (
                            <div
                                key={ent.type}
                                style={{
                                    border: "1px solid var(--border)",
                                    borderRadius: "6px",
                                    padding: "0.75rem",
                                    background: "var(--card)",
                                    display: "flex",
                                    alignItems: "center",
                                    gap: "0.6rem",
                                }}
                            >
                                <Icon style={{ width: "18px", height: "18px", color: "var(--accent)" }} />
                                <div>
                                    <div style={{ fontSize: "0.8rem", fontWeight: 600 }}>{ent.name}</div>
                                    <div style={{ fontSize: "0.7rem", color: "var(--muted-foreground)", fontFamily: "var(--font-mono)" }}>
                                        {ent.check}
                                    </div>
                                </div>
                            </div>
                        );
                    })}
                </div>
            </div>

            {/* Custom Rules Table */}
            <Card>
                <div style={{ padding: "0.5rem 0", marginBottom: "0.5rem", display: "flex", justifyContent: "space-between", alignItems: "center" }}>
                    <h3 style={{ fontSize: "0.95rem", fontWeight: 600 }}>自定义安全护栏规则 ({rules.length})</h3>
                </div>

                {loading ? (
                    <LoadingSpinner />
                ) : rules.length === 0 ? (
                    <EmptyState
                        icon={<ShieldAlert style={{ width: "32px", height: "32px" }} />}
                        title={t("guardrails.empty") || "暂无自定义规则"}
                        description="添加特定业务黑名单或越狱拦截规则，在请求发送给 Provider 前执行零延迟本地匹配。"
                        actionText={t("guardrails.create")}
                        onAction={() => setShowModal(true)}
                    />
                ) : (
                    <DataTable
                        columns={[
                            {
                                key: "name",
                                header: t("guardrails.ruleName"),
                                render: (rule: GuardrailRule) => (
                                    <span style={{ fontWeight: 600 }}>{rule.name}</span>
                                ),
                            },
                            {
                                key: "category",
                                header: t("guardrails.category"),
                                render: (rule: GuardrailRule) => (
                                    <span
                                        style={{
                                            fontSize: "0.75rem",
                                            fontFamily: "var(--font-mono)",
                                            background: "var(--surface-raised)",
                                            padding: "2px 6px",
                                            borderRadius: "4px",
                                            border: "1px solid var(--border)",
                                        }}
                                    >
                                        {rule.category}
                                    </span>
                                ),
                            },
                            {
                                key: "action",
                                header: t("guardrails.action"),
                                render: (rule: GuardrailRule) => (
                                    <StatusPill tone={rule.action === "block" ? "danger" : "warning"}>
                                        {rule.action.toUpperCase()}
                                    </StatusPill>
                                ),
                            },
                            {
                                key: "patterns",
                                header: t("guardrails.patterns"),
                                render: (rule: GuardrailRule) => (
                                    <span style={{ fontFamily: "var(--font-mono)", fontSize: "0.75rem" }}>
                                        {rule.patterns.join(", ")}
                                    </span>
                                ),
                            },
                            {
                                key: "actions",
                                header: "",
                                align: "right" as const,
                                render: (rule: GuardrailRule) => (
                                    <button
                                        onClick={() => handleDelete(rule.id)}
                                        className="btn btn-danger"
                                        style={{ padding: "4px 8px", fontSize: "0.75rem", display: "inline-flex", alignItems: "center" }}
                                        title={t("common.delete")}
                                        aria-label={t("common.delete")}
                                    >
                                        <Trash2 style={{ width: "13px", height: "13px" }} />
                                    </button>
                                ),
                            },
                        ]}
                        data={rules}
                        rowKey={(rule: GuardrailRule) => rule.id}
                    />
                )}
            </Card>

            {/* Create Rule Modal */}
            <Modal
                isOpen={showModal}
                onClose={() => setShowModal(false)}
                title={t("guardrails.create")}
            >
                <form onSubmit={handleCreate}>
                    <div className="form-group">
                        <label className="form-label">{t("guardrails.ruleName")} *</label>
                        <input
                            className="form-input"
                            placeholder={t("guardrails.ruleNamePlaceholder")}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                    </div>

                    <div className="form-group">
                        <label className="form-label">{t("guardrails.category")}</label>
                        <select
                            className="form-select"
                            value={category}
                            onChange={(e: React.ChangeEvent<HTMLSelectElement>) => setCategory(e.target.value as "prompt_injection" | "jailbreak" | "pii" | "keyword_blacklist")}
                        >
                            <option value="prompt_injection">{t("guardrails.catPromptInjection")}</option>
                            <option value="jailbreak">{t("guardrails.catJailbreak")}</option>
                            <option value="pii">{t("guardrails.catPII")}</option>
                            <option value="keyword_blacklist">{t("guardrails.catKeyword")}</option>
                        </select>
                    </div>

                    <div className="form-group">
                        <label className="form-label">{t("guardrails.actionStrategy")}</label>
                        <select
                            className="form-select"
                            value={action}
                            onChange={(e: React.ChangeEvent<HTMLSelectElement>) => setAction(e.target.value as "block" | "log" | "sanitize")}
                        >
                            <option value="block">{t("guardrails.actionBlock")}</option>
                            <option value="log">{t("guardrails.actionLog")}</option>
                            <option value="sanitize">{t("guardrails.actionSanitize")}</option>
                        </select>
                    </div>

                    <div className="form-group">
                        <label className="form-label">{t("guardrails.patternsLabel")} (每行一个正则或关键词) *</label>
                        <textarea
                            className="form-input"
                            rows={4}
                            placeholder={t("guardrails.patternsPlaceholder")}
                            value={patternsInput}
                            onChange={(e) => setPatternsInput(e.target.value)}
                            required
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
                            disabled={submitting || !name.trim() || !patternsInput.trim()}
                        >
                            {submitting ? t("common.saving") : t("guardrails.save")}
                        </Button>
                    </div>
                </form>
            </Modal>
        </div>
    );
}
