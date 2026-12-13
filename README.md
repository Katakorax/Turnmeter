# usage-record

在终端里按会话查看 Codex 和 Kimi Code 的 Token 用量、缓存命中率和首 Token 延迟（TTFT）。程序只读本地会话日志，运行时无需代理或网络，也无需修改 gateway。

## 快速开始

使用 mise 安装 Go。首次构建需要下载依赖。

```sh
mise install
mise exec -- go build -o usage-record .
./usage-record -tui
```

菜单按输入 Token 从高到低排列。按 Tab 或左右键切换来源，上下键或 j/k 选择会话，Enter 查看详情，Esc 返回，q 退出。终端至少需要 48 列、12 行。72 列起显示输出和 TTFT 两列。缺失的 TTFT 显示为 —。

## 扫描和导出

默认扫描 `~/.codex/sessions` 下的 JSONL 和 `~/.kimi-code/sessions` 下的 `wire.jsonl`。两个路径参数都接受目录或单个文件，传空字符串可关闭对应来源。不存在的默认目录会自动跳过。

```sh
./usage-record                         # 整体汇总
./usage-record -by-session             # 每个会话一个对象，输出 JSON 数组
./usage-record -by-session -jsonl      # 每行一个会话
./usage-record -jsonl > usage.jsonl    # 每行一条用量记录
./usage-record -kimi ''                # 只读 Codex
./usage-record -codex ''               # 只读 Kimi
```

每次启动全量扫描，重新启动可刷新菜单。导出时请覆盖旧快照，输出文件放在扫描目录外。明细包含会话标识和事件时间，不输出消息正文。活动文件尾部的不完整 JSON 会计入 `invalid_lines`，下次扫描重读。单行上限为 128 MiB。

## 口径

终端菜单用 K、M、B 表示千、百万、十亿，最多保留两位小数。JSON 和 JSONL 保留原始 Token 数。会话平均 TTFT 按去重后有非负 TTFT 的模型步骤等权计算，包含 Kimi 子 Agent 的步骤。一次用户发言可能触发多步调用。

- Codex 读取 event_msg.token_count 的 last_token_usage，以会话 ID 和 total_token_usage 的各项计数去重。缺失任一组计数时跳过。仅有累计快照时无法还原期间所有请求。不同会话复制的历史可能重复计入。
- Kimi Code 读取 step.end，以会话、agent 和 messageId（缺失时用 uuid）去重。输入为 inputOther、inputCacheRead、inputCacheCreation 之和。
- input_tokens 包含缓存读取和写入。cache_hit_rate 为总读取量除以总输入量，范围 0 到 1，分母为零时为 null。reasoning_output_tokens 只累计明确提供的值，不重复加到 output_tokens。
- TTFT 取 Kimi 的 llmFirstTokenLatencyMs。Codex 缺少此项，明细返回 null，均值仅计入有值的样本。timestamp 是日志事件时间。
- records 表示去重后的用量记录数，无法覆盖没有 usage 的失败请求。结果仅代表本地日志，不可直接视作 gateway 账单。

分组时，Codex 使用 session_meta.id，缺失时使用文件名。Kimi 同一会话的主 Agent 和子 Agent 各自去重后合并。每组独立计算缓存命中率和 TTFT 均值。

## 开发检查

```sh
mise exec -- go test ./...
mise exec -- go vet ./...
```
