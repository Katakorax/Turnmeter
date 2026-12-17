# usage-record

在终端里按会话查看 Codex、Kimi Code、Grok Build 和 Claude Code 的 Token 用量、缓存命中率和首 Token 延迟（TTFT）。程序只读本地会话日志，运行时无需代理或网络，也无需修改 gateway。

## 快速开始

使用 mise 安装 Go。首次构建需要下载依赖。

```sh
mise install
mise exec -- go build -o usage-record .
./usage-record -tui
```

菜单默认按最近活跃时间从新到旧排列。时间使用本地时区。终端至少需要 48 列、12 行，宽度增加时会逐步显示更多指标。详情页可查看完整时间和统计。

| 按键 | 操作 |
| --- | --- |
| Tab 或 ← → | 切换全部、Codex、Kimi、Grok、Claude |
| ↑ ↓ 或 j/k | 选择会话或排序字段 |
| p | 切换周期汇总与会话列表 |
| c | 自定义显示列，默认选中“模型”这一项 |
| m | 查看当前会话的全部模型，Esc 返回 |
| [ / ] | 已选列超出终端宽度时，切换上一页 / 下一页 |
| s | 打开排序菜单，Enter 应用，Esc 取消 |
| r | 反转排序方向，缺失值始终排在最后 |
| Enter / Esc | 查看详情 / 返回列表 |
| q | 退出 |

可按最近活跃、开始时间、会话跨度、记录数、输入、输出、未缓存输入、缓存命中率和平均 TTFT 排序。排序只改变菜单显示。按记录数排序时，每条记录对应一次去重后的用量上报，一次用户提问可产生多条记录。

## 周期汇总

在列表按 `p` 并排比较 MTD（本月 1 日至今）、Week（含今天的近 7 个自然日）、Month（含今天的近 30 个自然日）。以启动时本地时区的午夜为起点，统计到本次扫描开始时间。三个周期有重叠，不能相加。按 Tab 切换来源，窗口较矮时按 ↑ ↓ 滚动，按 p 或 Esc 返回。

每条去重记录按事件时间归属，跨月会话仅计入周期内的用量。会话数按来源和会话 ID 去重，Kimi 子 Agent 并入主会话。总 Token 为输入加输出，命中率按总缓存读取除以总输入计算。TTFT 只平均有效样本。未归入的记录包括时间缺失、时间晚于扫描起点以及仅有会话总计的 Grok 快照。常规会话视图仍保留这些用量。

## 自定义列

在列表按 `c`，用 ↑ ↓ 或 j/k 选择列，空格切换显示或隐藏，Enter 保存，Esc 放弃。至少保留一列。按 `a` 再按 Enter 可恢复随终端宽度变化的自动布局。手动选择后，排序和窗口缩放不会改变选中的列。

自动布局在终端宽度达到 136 列时显示模型。手动勾选后，窄屏也能看到模型列。多模型会话按调用次数从高到低显示，未知模型排在最后。放不下时显示首个模型和其余数量，例如 `composer-2.5 +2`。列表和详情页都可按 `m` 查看模型列表。

偏好只包含列名，保存到系统用户配置目录下的 `usage-record/columns.json`。macOS 默认路径为 `~/Library/Application Support/usage-record/columns.json`。列设置不影响 JSON 或 JSONL 导出。

## 扫描和导出

默认扫描 `~/.codex/sessions` 下的 JSONL、`~/.kimi-code/sessions` 下的 `wire.jsonl`、`~/.grok/agent-host/sessions` 下的 `usage.json`，以及 `~/.claude/projects` 下的 JSONL。四个路径参数都接受目录或单个文件，传空字符串可关闭对应来源。不存在的默认目录会自动跳过。

```sh
./usage-record                         # 整体汇总
./usage-record -by-session             # 每个会话一个对象，输出 JSON 数组
./usage-record -by-session -jsonl      # 每行一个会话
./usage-record -jsonl > usage.jsonl    # 每行一条用量记录
./usage-record -kimi '' -grok '' -claude ''   # 只读 Codex
./usage-record -codex '' -grok '' -claude ''  # 只读 Kimi
./usage-record -codex '' -kimi '' -claude ''  # 只读 Grok Build
./usage-record -codex '' -kimi '' -grok ''   # 只读 Claude Code
```

每次启动全量扫描，重新启动可刷新菜单。导出时请覆盖旧快照，输出文件放在扫描目录外。明细包含会话标识和事件时间，不输出消息正文。活动文件尾部的不完整 JSON 会计入 `invalid_lines`，下次扫描重读。单行上限为 128 MiB。

## 模型采集

`-jsonl` 明细的 `model` 表示日志中可确认的模型，无法判断时省略。使用 `-by-session` 查看每个会话的 `model_usage`，包含各模型的输入、输出、缓存读写、推理 Token 和调用次数。多种归属以 `mixed` 表示，未识别的用量单独归入 `unknown`，以便与会话总量核对。

- Codex 使用当前轮次最近的 `turn_context.payload.model`。自动路由时，只能确认客户端记录的模型名。
- Kimi 使用同一步骤内唯一的 `usage.record`，要求 Agent 和四项 Token 数均与 `step.end` 一致。忽略会话级汇总。计量和 TTFT 仍取自 `step.end`。
- Codex、Kimi 和 Claude Code 的 `model_calls` 按去重后的用量记录数估算，Grok Build 使用客户端提供的调用次数。

## Grok Build

只读取本地 `usage.json` 和可选的 `meta.json`。按会话 ID 与轮次 ID 去重，缺少轮次 ID 时使用轮次编号。每轮一条记录。没有逐轮数据时只使用一条会话汇总记录，避免重复累加。开始时间和项目来自元数据，最后活动取轮次结束时间，汇总回退时取用量更新时间。

逐轮和按会话导出包含可用的模型名、`model_calls`、`turn_count` 和分模型用量 `model_usage`。一轮可能调用模型多次。历史用量文件没有 TTFT，显示为 —。不读取旧版 Cursor 数据，也不连接账户接口。

## Claude Code

`-claude` 默认读取 `~/.claude/projects`，也可指向单个 JSONL。递归扫描 `*.jsonl`，包括 `<session>/subagents/*.jsonl`。只采用 `type` 为 `assistant` 且带 `message.usage` 的行。同一 API 响应会按内容块重复写入，用量相同；以 `sessionId`、`message.id` 和 `requestId` 去重，缺少 `requestId` 时用 `uuid`，只计一次。跳过模型名 `<synthetic>` 和各项均为零的用量。不读取、不输出消息正文，也不写入 `~/.claude`。

映射：`cached_input_tokens` 取 `cache_read_input_tokens`，`cache_write_input_tokens` 取 `cache_creation_input_tokens`，`input_tokens` 为 `input_tokens`、`cache_creation_input_tokens` 与 `cache_read_input_tokens` 之和，`output_tokens` 取 `output_tokens`。`reasoning_output_tokens` 仅在存在 `usage.output_tokens_details.thinking_tokens` 时取值，且不加入输出。`model` 取 `message.model`，`timestamp` 取该行时间，TTFT 为 null。

会话 ID 用 `sessionId`，缺失时用文件名。子 Agent 与 `isSidechain` 行并入同一 `sessionId`。`project` 是 `cwd` 的最后一级。`started_at` 和 `last_activity_at` 取 `user` 与 `assistant` 事件的时间。`model_usage` 与 `model_calls` 与 Codex 相同，按去重后的记录累计。文件尾部不完整的一行计入 `invalid_lines`。

## 会话时间与项目

分组输出中，`started_at` 和 `last_activity_at` 是日志中识别出的最早和最晚有效事件时间，包括 Codex 会话初始化、对话、工具活动及去重后的用量记录。`duration_ms` 是首尾跨度，包含闲置时间。只有一个时间点时跨度为零，完全缺失时为 `null`。后台快照不会延长会话。

`project` 仅输出工作目录的最后一级名称。Codex 从会话元数据或轮次上下文读取工作目录，Kimi 优先读取同一会话的 `state.json` 中的 `cwd`，缺失时使用事件流中的工作区信息。Claude Code 使用 `user` 或 `assistant` 行上的 `cwd`。

## 口径

- `uncached_input_tokens` 等于输入减去缓存读取和缓存写入。
- 分组输出的 `p50_ttft_ms`、`p95_ttft_ms` 和 `max_ttft_ms` 使用与均值相同的样本。分位数取升序第 ⌈样本数 × 分位比例⌉ 项，缺失时为 `null`。

终端菜单用 K、M、B 表示千、百万、十亿，最多保留两位小数。JSON 和 JSONL 保留原始 Token 数。会话平均 TTFT 按去重后有非负 TTFT 的模型步骤等权计算，包含 Kimi 子 Agent 的步骤。一次用户发言可能触发多步调用。

- Codex 读取 event_msg.token_count 的 last_token_usage，以会话 ID 和 total_token_usage 的各项计数去重。缺失任一组计数时跳过。仅有累计快照时无法还原期间所有请求。不同会话复制的历史可能重复计入。
- Kimi Code 读取 step.end，以会话、agent 和 messageId（缺失时用 uuid）去重。输入为 inputOther、inputCacheRead、inputCacheCreation 之和。
- Claude Code 读取 assistant 行的 message.usage，以 sessionId、message.id 与 requestId（缺失时用 uuid）去重。输入为 input_tokens、cache_creation_input_tokens、cache_read_input_tokens 之和。推理 Token 只取 thinking_tokens。
- input_tokens 包含缓存读取和写入。cache_hit_rate 为总读取量除以总输入量，范围 0 到 1，分母为零时为 null。reasoning_output_tokens 只累计明确提供的值，不重复加到 output_tokens。
- TTFT 取 Kimi 的 llmFirstTokenLatencyMs。Codex、Grok Build 和 Claude Code 缺少此项，明细返回 null，均值仅计入有值的样本。timestamp 是日志事件时间。
- records 表示去重后的用量记录数，无法覆盖没有 usage 的失败请求。结果仅代表本地日志，不可直接视作 gateway 账单。

分组时，Codex 使用 session_meta.id，缺失时使用文件名。Kimi 同一会话的主 Agent 和子 Agent 各自去重后合并。Claude Code 的子 Agent 与 sidechain 并入 sessionId。每组独立计算缓存命中率和 TTFT 均值。

## 开发检查

```sh
mise exec -- go test ./...
mise exec -- go vet ./...
```
