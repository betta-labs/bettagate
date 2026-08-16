# Failover Drill — 同模型跨 Provider 故障转移实弹记录

## 目的

证明单一上游故障不会导致服务全停：两个 Provider 挂在同一个逻辑模型（路由规则）
下，停掉主上游后，请求仍由备上游正常承接。

## 自动演练（验收脚本）

`make verify-attribution` 会运行 `TestSameModelFailover`，它：

1. 起两个 OpenAI 兼容 mock 上游（A、B），各自注册为一个 Provider；
2. 创建一条 `failover` 路由：`failover-model` → A（priority 1）+ B（priority 2）；
3. 双活时发 1 条请求 → 200；
4. **关闭主上游 A**；
5. 再连发 5 条请求 → 全部 200（由 B 承接）；
6. 断言账本中最近 5 条成功记录 `provider_id` 均为备上游 B。

运行方式（需先 `docker compose up -d --build`）：

```bash
make verify-attribution
# 或只跑 failover：
go test ./tests/verify/... -run TestSameModelFailover -count=1 -v
```

## 手动复现（真实 Provider）

1. 在控制台添加两个同模型 Provider，例如 `deepseek-v4-flash` 分别在 A 账号与
   B 账号（或 OpenAI 与兼容网关各一）。
2. 路由规则：`match_model = deepseek-v4-flash`，策略 `failover`，
   targets = [Provider A (priority 1), Provider B (priority 2)]。
3. 用绑定应用的 Key 发请求 → 正常。
4. 停掉 Provider A（禁用账号 / 吊销 key / 断网）。
5. 再次请求 → 仍返回 200，账本 `provider_id` 指向 Provider B，且
   `status=success`、`error_code` 为空；Provider A 会在熔断器冷却后进入
   half-open 探测，恢复后自动回到主路径。

## 验收口径

- 主上游故障期间请求成功率 100%（备上游可用时）；
- 账本可审计：每笔请求的 `provider_id` 指向实际承接的 Provider；
- 不允许静默跨模型降级（Capability Sacred）——failover 只在同模型目标之间发生。
