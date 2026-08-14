# BettaGate 设计系统 · "Paper & Ink"

面向运维/平台工程用户的密度优先控制台设计规范。

## 1. 原则

1. **纸与墨**：纸白底、墨黑字，唯一强调色 ink-blue，仅用于链接、焦点环、激活导航。
2. **颜色只做语义**：success / warning / danger / info 表示状态，不做装饰、不做品牌氛围。
3. **平面化**：hairline 边框 + 6px 圆角，禁止渐变、发光、多层阴影、卡片堆叠。
4. **密度优先**：表格 13px、行高紧凑；信息密度高于留白美感。
5. **数字可比**：所有指标使用 `font-variant-numeric: tabular-nums`（`table` 与 `[data-numeric]` 已自动应用）。
6. **中文界面 + 英文术语**：正文中文，ID/Key/URL/模型名用等宽英文。

## 2. Tokens

只使用语义 token，**禁止**写 `text-white`、`bg-black`、`bg-[#...]`。

| 类别 | Token | 用途 |
| --- | --- | --- |
| 表面 | `background` / `card` / `surface-sunken` / `surface-raised` | 页面底、面板、下沉井、浮层 |
| 文本 | `foreground` / `muted-foreground` | 正文、次要说明 |
| 交互 | `primary`（墨色按钮）/ `accent`（链接·焦点·激活）/ `ring` | 主操作与可交互反馈 |
| 边框 | `border` / `border-strong` / `input` | 分隔线、强分隔、输入框 |
| 状态 | `success` `warning` `danger` `info` + 对应 `-surface` | 状态徽标、告警条 |
| 侧栏 | `sidebar*` | 左侧导航专用 |
| 图表 | `chart-1..5` | 图表序列（蓝/绿/琥珀/红/灰） |

排版：`font-display` = Sora（标题与指标数字），`font-sans` = Manrope（正文），
`font-mono` = IBM Plex Mono（ID/Key/URL）。半径基准 `--radius: 6px`。

## 3. 工具类（utilities）

| 名称 | 说明 |
| --- | --- |
| `eyebrow` | 11px 大写微标签，用于分组标题、表头、指标标签 |
| `panel` | 唯一容器原语：card 底 + hairline 边框 + 圆角，无阴影 |
| `well` | 下沉块：代码、只读详情、终端输出 |
| `mono-value` | 行内等宽值（ID、Key、base URL） |
| `metric` | 28px 指标数字 |
| `row-divide` | 密集列表的行间分隔（首行不画线） |

## 4. 使用规则（Do / Don't）

**Do**
- 一个页面一个 `PageHeader`，主区块用 `Panel` 平铺。
- 指标横向排布，分栏显示，用 tabular-nums。
- 破坏性操作用 `btn-danger`，确认后才执行。
- 表格中时间、ID、模型名用 `mono-value`；数值右对齐。

**Don't**
- 不用渐变、glow、彩色大色块、emoji 图标。
- 不在 `panel` 内再加阴影或第二层边框。
- 不用强调色渲染大面积背景（仅激活项左侧 2px 边线 + 浅底）。
- 不为装饰引入 `chart-*` 之外的新颜色。

## 5. 落地状态

- **组件层**：`components/gateway/`（Panel / Metric / StatusPill / Mono +
  DataTable / Toolbar / FieldRow / EmptyState / CodeBlock / Note）为设计系统
  规范组件；全部页面已使用 `DataTable` + `StatusPill`，页头统一 `PageHeader`。
- **兼容层**：`components/ui/` 保留 PageHeader / Card / Button / Modal /
  EmptyState / LoadingSpinner / Toast；Panel / Metric / Mono 已收敛为
  gateway 的再导出（新代码一律从 `components/gateway` 导入）。
