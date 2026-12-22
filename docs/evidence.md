# Offline evidence · 离线验收

## 中文

两个命令随核心版和扩展版提供，无需安装。它们不运行检查、不写文件、不保存会话。由调用者提供可信的执行结果，OMV 无法鉴定记录真伪。下例用简写指纹演示数据格式。

1. 从同一工作目录运行 `omv stamp src/main.go src/main_test.go go.mod`，按实际项目列全影响行为的文件，包括测试、依赖清单和配置。只传相对路径的普通文件。指纹包含工作目录、去重排序后的路径和内容。遗漏文件、环境或远端变化需要另行核实。
2. 分别在检查前后计算指纹，只有输入稳定时才把它记为 `stamp`。提交验收时再算一次作为 `current`。按时间从早到晚排列 `runs`，一个编号只对应一个可观察的要求。用 `check` 标明命令、范围和环境。
3. 将下方数组传给 `omv evidence` 的标准输入，最多 1 MiB。进程成功表示记录解析成功。逐项查看 `verdict`，在 CI 中另行核对所有预期编号是否齐全且通过。不要提交密钥和原始日志。

```json
[
  {"id":"A1","current":"v2","runs":[
    {"check":"unit/login/local","stamp":"v2","status":"completed","exit":0,"cases":1,"match":true}
  ]},
  {"id":"A2","current":"v2","runs":[
    {"check":"lint/src/local","stamp":"v1","status":"completed","exit":1,
     "diagnostics":[{"path":"src/main.go","rule":"unused","cause":"x","line":8}]},
    {"check":"lint/src/local","stamp":"v2","status":"completed","exit":1,
     "diagnostics":[{"path":"src/main.go","rule":"unused","cause":"x","line":11}]}
  ]},
  {"id":"A3","pending":true}
]
```

A1 已验证，保留证据。A2 退出码非零，检查失败。行号移动的同一问题计入 `delta.existing`。A3 的操作结果未知，先查状态。即使输入改变也不能自动重放。

| 判定依据 | 输出 |
| --- | --- |
| 最新记录完成、输入指纹匹配、退出码为 0、命中用例数大于 0、行为符合预期且关键结果完整 | `verified` |
| 当前检查非零退出或明确 `match:false` | `failed` |
| 输入已更改、仅审阅、证据不足 | 分别为 `stale`、`inspected`、`unverified`。输出被截断时必须传 `truncated:true` |
| 同一编号和指纹下重复同类失败，`cause` 相同且非空 | `stop_approach`，切换工具不清零。先查明原因或改变假设 |
| 有未决副作用时传 `pending:true`，或状态为 `running`、`unknown`、`timeout`、`interrupted` | `confirm_status` |
| `denied`、`quota` 或 `limited` | 前两者暂停，限流时降低并发 |

只有首尾两次检查的 `check` 相同、有指纹、执行完成且诊断完整时，才比较 `diagnostics`。按路径、规则、原因和出现次数区分 `added`、`existing`、`resolved`。空数组表示确认没有问题，省略字段表示未收集。没有可比基线时不生成差异。

## English

Both editions include these optional commands. They work without installation, execute no supplied command and save no history. They assess trusted records and cannot authenticate a run.

1. From the same directory, run `omv stamp src/main.go src/main_test.go go.mod` with the relevant relative regular files, including tests, configuration and dependency manifests. The digest binds the working directory, sorted unique paths and contents. Check unlisted dependencies and environment separately.
2. Take a fingerprint before and after each check. Record a stable result as `stamp`. Recompute `current` when assessing the item. Use one ID per observable requirement. Order runs from oldest to newest. Include command, scope and environment in `check`.
3. Pass the JSON array above to `omv evidence` on stdin, up to 1 MiB. The example uses short placeholder digests. Use lowercase keys once each. A successful process exit means parsing succeeded. CI must compare the returned IDs with its expected list and check each verdict.

A1 is verified. The latest completed run must have a matching stamp, exit zero, at least one matching case, `match:true` and complete output. Mark partial output with `truncated:true`. A nonzero exit or explicit mismatch fails. Changed inputs are stale. Inspection alone yields `inspected`. Missing evidence stays unverified.

A2 fails with an existing finding. The first and last runs must share a check identity and supply stamps, exit codes and complete diagnostic arrays. A moved line retains its identity. Counts by path, rule and cause determine added, existing and resolved findings. Use an empty array for a known clean check. Omit the field if unavailable.

A3 requires status confirmation. Keep `pending:true` until uncertain effects are resolved. Running, unknown, interrupted and timed-out actions also require confirmation. Denial and exhausted quota pause work. Rate limits call for reduced concurrency. Repeated failures with the same ID, stamp and nonempty cause can suggest `stop_approach` across tools. No decision automatically retries or authorizes an action.
