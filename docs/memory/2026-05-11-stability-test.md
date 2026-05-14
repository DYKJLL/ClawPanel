# OpenClaw Beta 稳定性压力测试 - 2026-05-11

## 基线状态快照（T0）

**时间**：2026-05-11 21:10:00 (Gateway 启动后约 1h08m)

### Gateway 进程
| 指标 | 值 |
|------|-----|
| PID | 3788 |
| 进程名 | node |
| 内存 | 451.9 MB |
| CPU时间 | 28.86s |
| 启动时间 | 13:02:26 (≈ 1h08m 前) |
| Handles | 311 |
| Threads | 25 |
| 端口状态 | LISTENING (0.0.0.0:18789) + loopback (127.0.0.1) |

### OpenClaw 版本
- **版本**：`2026.5.10-beta.3` (6d7dcd9)
- **Channel**：beta
- **Node**：node 24.15.0 / Windows 10.0.28000 (x64)
- **Dashboard**：http://127.0.0.1:18789/
- **Gateway**：local · ws://127.0.0.1:18789

### 插件状态
- 6 plugins loaded: browser, device-pair, **fs**, memory-core, phone-control, talk-voice
- **FS channel**: WS 连接已建立 ✅ (`[fs gateway] [fs] Feishu WS 连接已建立`)
- **Sessions**: 2 active (main + fs)
- **Cron**: 0 jobs, enabled

### 启动关键日志时间线
| 时间 | 事件 |
|------|------|
| T+0s | gateway loading configuration |
| T+2.5s | resolving authentication |
| T+5.0s | starting... |
| T+6.5s | http server listening (6 plugins) |
| T+6.8s | FS register() called |
| T+7.3s | Feishu WS 连接已建立 ✅ |
| T+7.4s | gateway ready |
| T+8.1s | cron started |
| T+7.3s 启动耗时 | 正常（比之前略快）|

### 遗留警告（不影响功能）
1. `plugins.entries.fs: channelConfigs metadata` 警告 — 误报，FS 完全正常
2. `browser.ssrfPolicy.dangerouslyAllowPrivateNetwork=true` — 内网可接受
3. `exec security=full` — 对 main agent 完全信任

### Plugin SDK API 数量（beta 新增）
- **总 API keys**: 88 个（之前版本约 80+）
- **新增 API**：registerSessionSchedulerJob, registerSessionAction, sendSessionAttachment, scheduleSessionTurn, registerDetachedTaskRuntime, registerMemoryCapability, registerMemoryPromptSection, registerMemoryPromptSupplement, registerMemoryCorpusSupplement, registerMemoryFlushPlan, registerMemoryRuntime, registerMemoryEmbeddingProvider 等 memory 相关

---
## 测试计划
- T0: 21:10 基线记录 ✅
- T+30min: 21:40 第一次采样（无人工干预）
- 消息并发测试：10条并发飞书消息
- WS 重连测试：kill 端口连接
- 端到端消息流测试
- Emoji Reaction 测试
