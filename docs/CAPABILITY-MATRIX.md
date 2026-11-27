# BettaGate 能力矩阵 (Capability Matrix)

本文件定义了 BettaGate 支持的各模型 Provider 的功能支持情况与协议兼容性标准。

## 一、 核心功能支持矩阵

| Provider | Chat | Stream | Tools | Vision | JSON Mode | Reasoning | Embeddings | Audio | Images |
|---|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| **OpenAI** | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| **Anthropic** | ✅ | ✅ | ✅ | ✅ | ⚠️ | - | - | - | - |
| **Gemini** | ✅ | ✅ | ✅ | ✅ | ✅ | - | ✅ | - | - |
| **DeepSeek** | ✅ | ✅ | ✅ | - | ✅ | ✅ | - | - | - |
| **Azure OpenAI**| ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| **AWS Bedrock** | ✅ | ✅ | ✅ | ✅ | ✅ | - | ✅ | - | - |
| **Ollama** | ✅ | ✅ | ✅ | ✅ | ✅ | - | ✅ | - | - |

> ✅: 完整支持并经过 contract test 验证  
> ⚠️: 部分支持或存在协议限制  
> -: 尚未支持或该 Provider 不具备此能力

## 二、 协议转换标准

### 1. 工具调用 (Tool Calls)
*   **OpenAI**: 原生格式。
*   **Anthropic**: 将 `tool_use` 块转换为 OpenAI `tool_calls`；将 OpenAI `tool` 角色转换为 Anthropic `tool_result`。
*   **Gemini**: 将 `functionCall` 转换为 OpenAI `tool_calls`；将 OpenAI `tool` 角色转换为 Gemini `functionResponse`。

### 2. 视觉能力 (Vision)
*   **OpenAI**: 支持 `image_url` (base64 或 URL)。
*   **Anthropic**: 支持 `image` (仅限 base64，自动转换)。
*   **Gemini**: 支持 `inlineData` (base64)。

### 3. 推理能力 (Reasoning / CoT)
*   **DeepSeek-R1**: 支持提取 `reasoning_content` 并以 OpenAI 兼容的非正式字段透传。
*   **OpenAI o1/o3**: 支持推理 Token 统计。

## 三、 能力验证准则

1.  **显式声明**：每个 Provider 适配器必须通过 `Capabilities()` 方法显式声明其支持的功能。
2.  **路由检查**：网关在路由阶段应检查请求所需能力（如 `tools: true`）是否被目标 Provider 支持。
3.  **优雅降级（禁止）**：如果目标 Provider 不支持请求所需能力，网关应返回 `400 Bad Request` 或 `501 Not Implemented`，**禁止**在不通知客户端的情况下剥离能力（如剥离 tools）发送请求。
4.  **契约测试**：新增 Provider 或功能时，必须补充对应的 `contract_test.go`。

---
**版本：** 1.0  
**更新日期：** 2026年8月28日
