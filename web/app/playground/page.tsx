"use client";

import React, { useEffect, useState, useRef } from "react";
import {
    Sparkles,
    Send,
    Code2,
    Copy,
    Check,
    Shield,
    Activity,
    Sliders,
} from "lucide-react";
import { api, getErrorMessage, Model } from "../../lib/api";
import {
    useToast,
    PageHeader,
    Card,
    Button,
} from "../../components/ui";
import { StatusPill } from "../../components/gateway";
import { useI18n } from "../../lib/i18n";

export default function PlaygroundPage() {
    const { t } = useI18n();
    const toast = useToast();

    // Models & Configuration
    const [models, setModels] = useState<Model[]>([]);
    const [selectedModel, setSelectedModel] = useState("");
    const [runtimeApiKey, setRuntimeApiKey] = useState("");
    const [systemPrompt, setSystemPrompt] = useState("You are a helpful and secure AI assistant.");
    const [userPrompt, setUserPrompt] = useState("");
    const [temperature, setTemperature] = useState(0.7);
    const [stream, setStream] = useState(true);
    const [piiAction, setPiiAction] = useState<"none" | "anonymize" | "mask" | "redact" | "block">("anonymize");

    // Output State
    const [responseContent, setResponseContent] = useState("");
    const [loading, setLoading] = useState(false);
    const [copied, setCopied] = useState(false);
    const [activeTab, setActiveTab] = useState<"chat" | "code">("chat");
    const [selectedLang, setSelectedLang] = useState<"curl" | "python" | "node" | "go">("python");

    // Metrics State
    const [metrics, setMetrics] = useState<{
        latencyMs?: number;
        ttftMs?: number;
        promptTokens?: number;
        completionTokens?: number;
        totalTokens?: number;
        costEstimate?: number;
        status?: number;
    } | null>(null);

    // Detected PII in input
    const [detectedPII, setDetectedPII] = useState<string[]>([]);

    const abortControllerRef = useRef<AbortController | null>(null);

    useEffect(() => {
        if (typeof window !== "undefined") {
            const cachedKey = window.sessionStorage.getItem("bettagate_runtime_api_key");
            if (cachedKey) setRuntimeApiKey(cachedKey);
        }
        api.getModels()
            .then((res) => {
                setModels(res);
                if (res.length > 0) {
                    setSelectedModel(res[0].provider_model_id || res[0].display_name);
                }
            })
            .catch((err: unknown) => {
                toast.error(getErrorMessage(err, "Failed to load models"));
            });
    }, [toast]);

    // Quick preset sample prompts
    const handlePreset = (type: "pii" | "general" | "code") => {
        if (type === "pii") {
            setUserPrompt("请帮我核对客户信息：姓名张伟，身份证号为 110101199003072345，联系电话 13800138000，邮箱 zhangwei@example.com，银行卡号 6222021234567890123。");
        } else if (type === "general") {
            setUserPrompt("请简述分布式网关在处理高并发 AI 模型调用时的流式代理与熔断设计方案。");
        } else if (type === "code") {
            setUserPrompt("编写一个 Go 语言 HTTP 中间件，实现基于滑动窗口的 Token-per-minute (TPM) 限流。");
        }
    };

    // Client-side quick PII preview detector
    useEffect(() => {
        const found: string[] = [];
        if (/1[3-9]\d{9}/.test(userPrompt)) found.push("手机号 (PHONE)");
        if (/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/.test(userPrompt)) found.push("电子邮箱 (EMAIL)");
        if (/\b\d{17}[\dXx]\b/.test(userPrompt)) found.push("居民身份证 (IDCARD)");
        if (/\b\d{16,19}\b/.test(userPrompt)) found.push("银行卡号 (BANKCARD)");
        if (/sk-[a-zA-Z0-9]{20,}/.test(userPrompt)) found.push("API 密钥 (APIKEY)");
        setDetectedPII(found);
    }, [userPrompt]);

    const handleSend = async () => {
        if (!userPrompt.trim()) return;
        setLoading(true);
        setResponseContent("");
        setMetrics(null);

        const startTime = performance.now();
        let ttftRecorded = false;

        const controller = new AbortController();
        abortControllerRef.current = controller;

        const headers: Record<string, string> = {
            "Content-Type": "application/json",
        };
        if (runtimeApiKey.trim()) {
            headers["Authorization"] = `Bearer ${runtimeApiKey.trim()}`;
        }
        if (piiAction !== "none") {
            headers["X-Betta-PII-Action"] = piiAction;
        }

        const payload = {
            model: selectedModel || "gpt-5.2",
            messages: [
                ...(systemPrompt ? [{ role: "system", content: systemPrompt }] : []),
                { role: "user", content: userPrompt },
            ],
            temperature,
            stream,
        };

        try {
            const gatewayURL = process.env.NEXT_PUBLIC_GATEWAY_URL || "http://localhost:8080";
            const res = await fetch(`${gatewayURL}/v1/chat/completions`, {
                method: "POST",
                headers,
                body: JSON.stringify(payload),
                signal: controller.signal,
            });

            if (!res.ok) {
                const errJson = await res.json().catch(() => ({}));
                const errMsg = errJson?.error?.message || `HTTP ${res.status} ${res.statusText}`;
                setResponseContent(`[Error]: ${errMsg}`);
                setMetrics({
                    status: res.status,
                    latencyMs: Math.round(performance.now() - startTime),
                });
                return;
            }

            if (stream && res.body) {
                const reader = res.body.getReader();
                const decoder = new TextDecoder();
                let accumulated = "";

                while (true) {
                    const { done, value } = await reader.read();
                    if (done) break;

                    if (!ttftRecorded) {
                        ttftRecorded = true;
                        setMetrics((prev) => ({
                            ...prev,
                            ttftMs: Math.round(performance.now() - startTime),
                        }));
                    }

                    const chunk = decoder.decode(value, { stream: true });
                    const lines = chunk.split("\n");
                    for (const line of lines) {
                        const trimmed = line.trim();
                        if (!trimmed || !trimmed.startsWith("data:")) continue;
                        const dataStr = trimmed.replace(/^data:\s*/, "");
                        if (dataStr === "[DONE]") continue;

                        try {
                            const parsed = JSON.parse(dataStr);
                            const delta = parsed?.choices?.[0]?.delta?.content || "";
                            accumulated += delta;
                            setResponseContent(accumulated);

                            if (parsed?.usage) {
                                setMetrics((prev) => ({
                                    ...prev,
                                    promptTokens: parsed.usage.prompt_tokens,
                                    completionTokens: parsed.usage.completion_tokens,
                                    totalTokens: parsed.usage.total_tokens,
                                }));
                            }
                        } catch {
                            // ignore partial JSON
                        }
                    }
                }

                setMetrics((prev) => ({
                    ...prev,
                    status: 200,
                    latencyMs: Math.round(performance.now() - startTime),
                }));
            } else {
                const data = await res.json();
                const content = data?.choices?.[0]?.message?.content || JSON.stringify(data, null, 2);
                setResponseContent(content);
                setMetrics({
                    status: 200,
                    latencyMs: Math.round(performance.now() - startTime),
                    promptTokens: data?.usage?.prompt_tokens,
                    completionTokens: data?.usage?.completion_tokens,
                    totalTokens: data?.usage?.total_tokens,
                });
            }
        } catch (err: unknown) {
            if (err instanceof Error && err.name === "AbortError") {
                setResponseContent((prev) => prev + "\n[Stream stopped by user]");
            } else {
                setResponseContent(`[Network / Gateway Error]: ${getErrorMessage(err, "Could not connect to Gateway at :8080")}`);
            }
        } finally {
            setLoading(false);
            abortControllerRef.current = null;
        }
    };

    const handleStop = () => {
        if (abortControllerRef.current) {
            abortControllerRef.current.abort();
        }
    };

    const generateCode = () => {
        const gwURL = process.env.NEXT_PUBLIC_GATEWAY_URL || "http://localhost:8080";
        const m = selectedModel || "gpt-5.2";

        if (selectedLang === "curl") {
            return `curl -X POST "${gwURL}/v1/chat/completions" \\
  -H "Authorization: Bearer sk-betta-your-api-key" \\
  -H "Content-Type: application/json" \\
  -H "X-Betta-PII-Action: ${piiAction}" \\
  -d '{
    "model": "${m}",
    "messages": [
      {"role": "system", "content": ${JSON.stringify(systemPrompt)}},
      {"role": "user", "content": ${JSON.stringify(userPrompt || "Hello BettaGate")}}
    ],
    "temperature": ${temperature},
    "stream": ${stream}
  }'`;
        }

        if (selectedLang === "python") {
            return `from openai import OpenAI

client = OpenAI(
    base_url="${gwURL}/v1",
    api_key="sk-betta-your-api-key",
    default_headers={"X-Betta-PII-Action": "${piiAction}"}
)

response = client.chat.completions.create(
    model="${m}",
    messages=[
        {"role": "system", "content": "${systemPrompt}"},
        {"role": "user", "content": "${userPrompt.replace(/"/g, '\\"') || "Hello BettaGate"}"}
    ],
    temperature=${temperature},
    stream=${stream ? "True" : "False"}
)

${stream ? `for chunk in response:\n    if chunk.choices[0].delta.content:\n        print(chunk.choices[0].delta.content, end="", flush=True)` : `print(response.choices[0].message.content)`}`;
        }

        if (selectedLang === "node") {
            return `import OpenAI from "openai";

const openai = new OpenAI({
  baseURL: "${gwURL}/v1",
  apiKey: "sk-betta-your-api-key",
  defaultHeaders: { "X-Betta-PII-Action": "${piiAction}" }
});

async function main() {
  const stream = await openai.chat.completions.create({
    model: "${m}",
    messages: [
      { role: "system", content: "${systemPrompt}" },
      { role: "user", content: "${userPrompt.replace(/"/g, '\\"') || "Hello BettaGate"}" }
    ],
    temperature: ${temperature},
    stream: ${stream ? "true" : "false"},
  });

  ${stream ? `for await (const chunk of stream) {\n    process.stdout.write(chunk.choices[0]?.delta?.content || "");\n  }` : `console.log(stream.choices[0].message.content);`}
}

main();`;
        }

        return `package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	payload := map[string]any{
		"model": "${m}",
		"messages": []map[string]string{
			{"role": "system", "content": "${systemPrompt}"},
			{"role": "user", "content": "${userPrompt || "Hello BettaGate"}"},
		},
		"stream": ${stream},
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "${gwURL}/v1/chat/completions", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer sk-betta-your-api-key")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Betta-PII-Action", "${piiAction}")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	out, _ := io.ReadAll(resp.Body)
	fmt.Println(string(out))
}`;
    };

    const handleCopyCode = () => {
        navigator.clipboard.writeText(generateCode());
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    return (
        <div>
            <PageHeader
                title="调试游乐场 (Live Playground)"
                subtitle="在线测试模型路由、流式传输、PII 敏感信息脱敏与双向会话还原效果，一键生成多语言接入代码。"
            />

            <div
                style={{
                    display: "grid",
                    gridTemplateColumns: "320px 1fr",
                    gap: "1.25rem",
                    alignItems: "start",
                }}
            >
                {/* Left: Configuration Panel */}
                <div className="panel" style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <div style={{ display: "flex", alignItems: "center", gap: "0.5rem", borderBottom: "1px solid var(--border)", paddingBottom: "0.75rem" }}>
                        <Sliders style={{ width: "16px", height: "16px", color: "var(--accent)" }} />
                        <span style={{ fontWeight: 600, fontSize: "0.9rem" }}>调用参数配置</span>
                    </div>

                    <div className="form-group">
                        <label className="form-label">目标模型 (Model)</label>
                        <select
                            className="form-select"
                            value={selectedModel}
                            onChange={(e) => setSelectedModel(e.target.value)}
                        >
                            {models.length === 0 ? (
                                <option value="gpt-5.2">gpt-5.2</option>
                            ) : (
                                models.map((m) => (
                                    <option key={m.id} value={m.provider_model_id}>
                                        {m.display_name} ({m.provider_model_id})
                                    </option>
                                ))
                            )}
                        </select>
                    </div>

                    <div className="form-group">
                        <label className="form-label">{t("apikeys.runtimeKeyLabel")}</label>
                        <input
                            type="password"
                            className="form-input"
                            value={runtimeApiKey}
                            onChange={(e) => {
                                setRuntimeApiKey(e.target.value);
                                if (typeof window !== "undefined") {
                                    window.sessionStorage.setItem("bettagate_runtime_api_key", e.target.value);
                                }
                            }}
                            placeholder={t("apikeys.runtimeKeyPlaceholder")}
                        />
                    </div>

                    <div className="form-group">
                        <label className="form-label">
                            <Shield style={{ width: "14px", height: "14px", display: "inline", marginRight: "4px", color: "var(--accent)" }} />
                            PII 隐私防护策略
                        </label>
                        <select
                            className="form-select"
                            value={piiAction}
                            onChange={(e) => setPiiAction(e.target.value as "none" | "anonymize" | "mask" | "redact" | "block")}
                        >
                            <option value="anonymize">Anonymize (推荐: 双向会话自动还原)</option>
                            <option value="mask">Mask (部分掩码: 138****5678)</option>
                            <option value="redact">Redact (单向抹除: [REDACTED])</option>
                            <option value="block">Block (检测到敏感凭证直接拦截)</option>
                            <option value="none">None (不启用 PII 拦截)</option>
                        </select>
                    </div>

                    <div className="form-group">
                        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "0.25rem" }}>
                            <label className="form-label" style={{ marginBottom: 0 }}>Temperature ({temperature})</label>
                        </div>
                        <input
                            type="range"
                            min="0"
                            max="2"
                            step="0.1"
                            value={temperature}
                            onChange={(e) => setTemperature(parseFloat(e.target.value))}
                            style={{ width: "100%", accentColor: "var(--accent)" }}
                        />
                    </div>

                    <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: "0.5rem 0", borderTop: "1px solid var(--border)" }}>
                        <span style={{ fontSize: "0.85rem", fontWeight: 500 }}>SSE 流式传输 (Stream)</span>
                        <input
                            type="checkbox"
                            checked={stream}
                            onChange={(e) => setStream(e.target.checked)}
                            style={{ width: "16px", height: "16px", accentColor: "var(--accent)" }}
                        />
                    </div>

                    {/* Quick Presets */}
                    <div style={{ borderTop: "1px solid var(--border)", paddingTop: "0.75rem" }}>
                        <span style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", display: "block", marginBottom: "0.5rem" }}>
                            快捷测试预设 Prompt:
                        </span>
                        <div style={{ display: "flex", flexDirection: "column", gap: "0.35rem" }}>
                            <button
                                type="button"
                                className="btn btn-secondary"
                                style={{ fontSize: "0.75rem", justifyContent: "flex-start", padding: "4px 8px" }}
                                onClick={() => handlePreset("pii")}
                            >
                                🔒 隐私信息脱敏与还原测试
                            </button>
                            <button
                                type="button"
                                className="btn btn-secondary"
                                style={{ fontSize: "0.75rem", justifyContent: "flex-start", padding: "4px 8px" }}
                                onClick={() => handlePreset("general")}
                            >
                                ⚡ 分布式网关高并发问答
                            </button>
                            <button
                                type="button"
                                className="btn btn-secondary"
                                style={{ fontSize: "0.75rem", justifyContent: "flex-start", padding: "4px 8px" }}
                                onClick={() => handlePreset("code")}
                            >
                                💻 TPM 限流代码生成
                            </button>
                        </div>
                    </div>
                </div>

                {/* Right: Workspace & Output Area */}
                <div style={{ display: "flex", flexDirection: "column", gap: "1.25rem" }}>
                    {/* Mode Tabs */}
                    <div style={{ display: "flex", gap: "0.5rem", borderBottom: "1px solid var(--border)", paddingBottom: "0.5rem" }}>
                        <Button
                            variant={activeTab === "chat" ? "primary" : "secondary"}
                            onClick={() => setActiveTab("chat")}
                        >
                            <Sparkles style={{ width: "15px", height: "15px", marginRight: "0.4rem" }} />
                            交互式对话
                        </Button>
                        <Button
                            variant={activeTab === "code" ? "primary" : "secondary"}
                            onClick={() => setActiveTab("code")}
                        >
                            <Code2 style={{ width: "15px", height: "15px", marginRight: "0.4rem" }} />
                            SDK 代码生成
                        </Button>
                    </div>

                    {activeTab === "chat" ? (
                        <>
                            {/* Input Cards */}
                            <Card>
                                <div className="form-group">
                                    <label className="form-label" style={{ fontSize: "0.75rem" }}>System Prompt</label>
                                    <input
                                        className="form-input"
                                        value={systemPrompt}
                                        onChange={(e) => setSystemPrompt(e.target.value)}
                                        placeholder="System instructions..."
                                    />
                                </div>

                                <div className="form-group" style={{ marginBottom: "0.5rem" }}>
                                    <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "0.25rem" }}>
                                        <label className="form-label" style={{ marginBottom: 0, fontSize: "0.75rem" }}>User Prompt *</label>
                                        {detectedPII.length > 0 && (
                                            <span style={{ fontSize: "0.7rem", color: "var(--warning)", display: "flex", alignItems: "center", gap: "4px" }}>
                                                <Shield style={{ width: "12px", height: "12px" }} />
                                                检测到输入实体: {detectedPII.join(", ")}
                                            </span>
                                        )}
                                    </div>
                                    <textarea
                                        className="form-input"
                                        rows={4}
                                        value={userPrompt}
                                        onChange={(e) => setUserPrompt(e.target.value)}
                                        placeholder="输入提示词（可尝试包含手机号、身份证号、银行卡或 API Key 观察脱敏效果）..."
                                    />
                                </div>

                                <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.5rem" }}>
                                    {loading ? (
                                        <Button variant="danger" onClick={handleStop}>
                                            停止生成
                                        </Button>
                                    ) : (
                                        <Button variant="primary" onClick={handleSend} disabled={!userPrompt.trim()}>
                                            <Send style={{ width: "14px", height: "14px", marginRight: "0.4rem" }} />
                                            发送请求
                                        </Button>
                                    )}
                                </div>
                            </Card>

                            {/* Response & Telemetry Card */}
                            <Card>
                                <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "0.75rem", borderBottom: "1px solid var(--border)", paddingBottom: "0.5rem" }}>
                                    <div style={{ display: "flex", alignItems: "center", gap: "0.5rem" }}>
                                        <Activity style={{ width: "16px", height: "16px", color: "var(--accent)" }} />
                                        <span style={{ fontWeight: 600, fontSize: "0.9rem" }}>实时响应与观测指标</span>
                                    </div>

                                    {metrics && (
                                        <div style={{ display: "flex", alignItems: "center", gap: "0.5rem", fontSize: "0.75rem", fontFamily: "var(--font-mono)" }}>
                                            {metrics.status && (
                                                <StatusPill tone={metrics.status === 200 ? "success" : "danger"}>
                                                    {metrics.status} OK
                                                </StatusPill>
                                            )}
                                            {metrics.ttftMs && (
                                                <span style={{ color: "var(--accent)" }}>TTFT: {metrics.ttftMs}ms</span>
                                            )}
                                            {metrics.latencyMs && (
                                                <span style={{ color: "var(--muted-foreground)" }}>Total: {metrics.latencyMs}ms</span>
                                            )}
                                            {metrics.totalTokens && (
                                                <span style={{ color: "var(--success)" }}>Tokens: {metrics.totalTokens}</span>
                                            )}
                                        </div>
                                    )}
                                </div>

                                <div
                                    style={{
                                        minHeight: "180px",
                                        background: "var(--surface-raised)",
                                        border: "1px solid var(--border)",
                                        borderRadius: "6px",
                                        padding: "1rem",
                                        fontFamily: "var(--font-mono)",
                                        fontSize: "0.85rem",
                                        whiteSpace: "pre-wrap",
                                        lineHeight: "1.6",
                                        color: "var(--foreground)",
                                        overflowX: "auto",
                                    }}
                                >
                                    {responseContent || (
                                        <span style={{ color: "var(--muted-foreground)" }}>
                                            等待请求发送... 响应数据流将在此实时呈现。
                                        </span>
                                    )}
                                </div>
                            </Card>
                        </>
                    ) : (
                        /* Code Snippets Card */
                        <Card>
                            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "1rem" }}>
                                <div style={{ display: "flex", gap: "0.4rem" }}>
                                    {(["python", "node", "curl", "go"] as const).map((lang) => (
                                        <button
                                            key={lang}
                                            type="button"
                                            className={`btn ${selectedLang === lang ? "btn-primary" : "btn-secondary"}`}
                                            style={{ fontSize: "0.75rem", padding: "4px 10px", textTransform: "uppercase" }}
                                            onClick={() => setSelectedLang(lang)}
                                        >
                                            {lang}
                                        </button>
                                    ))}
                                </div>

                                <Button variant="secondary" onClick={handleCopyCode}>
                                    {copied ? <Check style={{ width: "14px", height: "14px", marginRight: "4px" }} /> : <Copy style={{ width: "14px", height: "14px", marginRight: "4px" }} />}
                                    {copied ? "已复制" : "复制代码"}
                                </Button>
                            </div>

                            <pre
                                style={{
                                    background: "var(--surface-raised)",
                                    border: "1px solid var(--border)",
                                    borderRadius: "6px",
                                    padding: "1rem",
                                    fontFamily: "var(--font-mono)",
                                    fontSize: "0.8rem",
                                    lineHeight: "1.5",
                                    overflowX: "auto",
                                    color: "var(--foreground)",
                                }}
                            >
                                <code>{generateCode()}</code>
                            </pre>
                        </Card>
                    )}
                </div>
            </div>
        </div>
    );
}
