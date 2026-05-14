# Agent 长期记忆

summary: "Agent 长期记忆 — 工具设置、项目状态与高价值经验"
read_when:
  - 手动引导工作区

---

## 🔴 OpenClaw 开发铁律（2026-05-13 制定）

**所有 OpenClaw 相关开发必须先读官方文档和知识库！**

### 开发前必读
1. 官方文档：https://docs.openclaw.ai/
2. 知识库：`memory/openclaw-knowledge-base.md`
3. 官方 feishu channel：https://docs.openclaw.ai/channels/feishu
4. Plugin manifest 规范：https://docs.openclaw.ai/plugins/manifest

### 版本更新检查（每次升级前必做）
1. 读 Release Notes：https://github.com/openclaw/openclaw/releases
2. 确认 `@openclaw/feishu` 是否有新版本
3. 确认 breaking changes
4. 更新 `memory/openclaw-knowledge-base.md`
5. 检查 `plugins.allow` 是否有变更

### 核心配置原则（已踩坑）
- `plugins.allow` 白名单必须包含 channel plugin ID
- `plugins.entries.{id}.enabled` 不能为 false
- `channels.{id}` 配置字段必须在官方 schema 中（无效字段会导致 startup_failed）
- 官方 `@openclaw/feishu` 有效字段：`connectionMode`, `defaultAccount`, `accounts`, `enabled`
- 废弃字段：`domain`, `dmPolicy: "allow"`, `reactionNotifications`, `typingIndicator`, `streaming`

---

## ⚡ 执行铁律（mumu 2026-05-11 制定）

### 核心规则
| 规则 | 触发条件 | 执行动作 |
|------|---------|---------|
| **强制复盘** | 用户反馈同一问题2次无果 | 停止盲干，强制查资料/学习/找类似案例，再动手 |
| **3次必解决** | 任何任务 | 最多3次尝试，必须交付结果，不许无限循环 |
| **最快方案** | 所有代码任务 | 直接用最快能跑通的方案，不过度设计 |
| **及时止损** | 代码越改越烂时 | 停止重写，复盘根因，找新思路，不继续堆垃圾 |

### 执行流程
1. 先理解问题，确认用户要什么
2. 想清楚再做（假设、方案、风险）
3. 快速实现，用最快能工作的代码
4. 验证，不行立刻换思路
5. **同一问题第2次失败 → 强制停手，复盘学习后再战**
6. **3次内必须交付，不拖**

---

## 工具设置

### SSH / 远程
- home-server → 192.168.1.100，用户：admin

### 图片理解方案
- 当前 session 模型不支持 multimodal
- **解决方案**：用 `mmx vision --file <path> "描述内容"` 分析图片（MiniMax CLI）

---

## MiniMax CLI (mmx) ✅ 已安装配置

### 安装信息
- **状态**：✅ v1.0.12 已全局安装 | ✅ API Key 已配置
- **安装命令**：`npm install -g mmx-cli`
- **配置文件**：`C:\Users\mumu\.mmx\config.json`

### 11 类能力（8 核心 + 3 辅助）
| 能力 | 命令 | 配额/周期 |
|------|------|----------|
| 文本对话 | `mmx text` | 4,500次（MiniMax-M*） |
| 图像生成 | `mmx image` | 200次（image-01） |
| 视频生成 | `mmx video` | 3次 + 21次/周（Hailuo-2.3） |
| 语音合成 | `mmx speech` | 19,000次（speech-hd） |
| 音乐创作 | `mmx music` | 7次 + 100次/周 |
| 翻唱 | `mmx music cover` | 100次/周 |
| 歌词生成 | `mmx lyrics` | 100次/周 |
| 视觉理解 | `mmx vision` | 同 MiniMax-M* 额度 |
| 网络搜索 | `mmx search` | 同 MiniMax-M* 额度 |
| 编程辅助 | `mmx code` | 同 MiniMax-M* 额度 |
| 文档解析 | `mmx doc` | 同 MiniMax-M* 额度 |

---

## ClawPanel 项目

### 项目信息
- 位置：`D:\AI\ClawPanel`
- 类型：Go + React 管理面板
- GitHub：https://github.com/zhaoxinyi02/ClawPanel
- 当前版本：v5.5.1 pro ✅
- **OpenClaw 版本：2026.5.10-beta.3** ✅

### 目录结构
```
D:\AI\ClawPanel\
├── web/src/                  # 前端 React 源码
├── cmd/clawpanel/            # Go 后端入口
│   ├── main.go               # 主程序 + embed 指令
│   └── frontend/dist/        # ⭐ 前端嵌入目录
├── internal/handler/         # API 处理函数
└── bin/                      # 编译输出
```

### 正确构建流程
1. **强制 TypeScript 重编译**：删除 `tsconfig.tsbuildinfo`
2. **前端构建**：`cd web && npm run build` → 生成 `web/dist/`
3. **复制到 embed**：`xcopy web\dist\* cmd\clawpanel\frontend\dist\ /s /e /y`
4. **Go 编译**：`go build -ldflags="-s -w" -trimpath -o bin/clawpanel.exe ./cmd/clawpanel/`
5. **部署**：`net stop ClawPanel` → `taskkill /F /IM clawpanel.exe` → `copy /y bin\clawpanel.exe C:\ClawPanel\` → `net start ClawPanel`

### 关键路径
- Go embed 目录：`D:\AI\ClawPanel\cmd\clawpanel\frontend\dist\`
- 面板配置：`C:\ClawPanel\data\clawpanel.json`
- OpenClaw 配置：`C:\Users\mumu\.openclaw\openclaw.json`
- 端口：面板 19527，OpenClaw 网关 18789（pro版）

### ⚠️ 已知问题
- **restart_gw.ps1 auth token 失效**：脚本硬编码 token "clawpanel" 返回 401，需更新为正确 token

---

## FS 飞书插件

### 当前状态
- **OpenClaw 版本**：2026.5.10-beta.3 ✅
- **FS channel**：`configured, running` ✅
- **飞书 WS 连接**：ESTABLISHED ✅

### ✅ 已修复 Bug（2026-05-14）
1. **【高】streamingEnabled: false → true**：channel.ts 改为 `streamingEnabled: true`，流式卡片实时更新生效
2. **【高】emoji reaction "OK" → ⌨️/✅**：两处 user message 用 `⌨️`，两处 ai message 用 `✅`
3. **【中】removeReaction 时序问题**：改为 `await addReaction` 同步等待，不再依赖 Promise.then 异步设置 keyboardReactionId

### ⚠️ 关键教训：channel.ts vs channel-minimal.ts
- **实际加载的文件**：`channel.ts` → `dist/src/channel.js`（不是 channel-minimal.ts！）
- `index.ts` 导入 `./src/channel.js`，所以 `channel-minimal.ts` 从未被加载
- 所有修改必须写在 `channel.ts` 里，用 `npx tsc` 编译

### 正确三步流程
1. `addReaction(msgId, "⌨️")` → 用户消息加 keyboard emoji
2. 流式 PATCH 同一条消息，逐字更新
3. 流式结束 → `removeReaction` + `addReaction(aiMsgId, "✅")`

### 关键文件
- 源码：`C:\Users\mumu\.openclaw\extensions\fs\src\channel.ts`
- 编译产物：`C:\Users\mumu\.openclaw\extensions\fs\dist\src\channel.js`
- 诊断脚本：`C:\Users\mumu\.copaw\workspaces\default\ws_ping.mjs`, `check_diag.mjs`, `ws_simple.mjs`

### 关键发现：sessions.send 不走 channel handler
- `sessions.send` RPC → Gateway agent（直接），**不触发** `handleIncomingMessage`
- 真实飞书消息 → `handleIncomingMessage` → `dispatchReplyWithBufferedBlockDispatcher`
- 验证：`sessions.list` 显示 FS session 存在，但 `sessions.send` 发消息不回写到 channel

### 两个飞书 App 当前状态
| 字段 | channels.feishu（官方插件） | channels.fs（自定义插件） |
|------|-----------------|-------------|
| appId | `cli_a97316abd8385cef` | `cli_aa8e01f14a78dcdd` |
| plugin | `@openclaw/feishu` | 自定义 `fs` extension |
| enabled | ✅ **true** | ✅ true |
| 连接状态 | ✅ WS 已连接 | ✅ WS 已连接 |
| 用途 | OpenClaw 内置飞书 channel | 自开发 fs 插件（流式卡片）|

### ⚠️ 消息不完整 Bug（2026-05-14 下午未解决）
**现象**：AI 回复了 3 句，用户只收到最后一句；卡片一直停在"思考中..."
**日志确认**：
```
★★ DELIVER #1 textLen=129 isFinal=true streamingId=null → FALLBACK sendText
★★ DELIVER #2 textLen=20  isFinal=true streamingId=null → FALLBACK sendText
```
每次 deliver 都是 `isFinal=true` + `streamingId=null`，每次都走 FALLBACK

**根因**：1. `sendCardMessage` 缺少 `update_multi: true` → 飞书拒绝创建可更新卡片 → `streamingId=null`
2. MiniMax thinking 模式 → AI 生成完整响应后才 deliver → `isFinal` 永远为 `true`
3. Reaction emoji 编码错误 → 400 错误

**已修复**：`client.ts` 的 `sendCardMessage` 添加 `params: { update_multi: true }`（用 `as any` 绕过 SDK 类型）

**待修复**：1. FALLBACK 模式下每次 `isFinal=true` 都发一条新文字消息 → 应该等最后一块再发
2. Reaction emoji 编码 → 要用 `U+1F4BB` 格式而非 emoji 字符串

---

## OpenClaw Gateway WS 流式协议 ✅

### 连接协议（非标准 JSON-RPC）
- Frame 格式：`{type: "req"|"res"|"event", id: "<uuid>", method?, params?, payload?, ok?, error?}`
- **不是** JSON-RPC 2.0
- ID 必须用 UUID（`crypto.randomUUID()`），不能用递增整数
- 连接后服务器发送 `connect.challenge` 事件

### Auth 握手（ECDSA P-256，非 Ed25519！）
- **设备私钥**：`~/.openclaw/identity/device.json` 的 `privateKeyPem`（PKCS#8 PEM）
- **签名算法**：ECDSA P-256 + SHA-256
- Node.js 签名：`crypto.sign(null, data, key)` → 输出 raw R||S（64 字节）
- Go 签名：必须用 `ecdsa.SignASN1` 然后 `derToRaw()` 转换
- Auth payload：`v3|{deviceId}|cli|cli|operator|{scopesCsv}|{signedAtMs}|{token}|{nonce}|win32|`
- **Public key**：从 device.json 的 SPKI DER 中提取 X 坐标（最后 32 字节）

### 核心 RPC 方法
| 方法 | 用途 |
|------|------|
| `sessions.create { agentId: "main" }` | 创建 session，返回 `{ key, sessionId }` |
| `sessions.subscribe { key }` | 订阅 session 生命周期事件 |
| `sessions.send { key, message, idempotencyKey }` | 发送消息，异步推送流式事件 |

### 流式事件序列
```
agent.lifecycle {stream:"lifecycle", data:{phase:"start"}}
sessions.changed {phase:"start", sessionKey:"..."}
session.message {role:"user", content:[{type:"text",text:"..."}]}
sessions.changed {phase:"message", sessionKey:"..."}
agent.event {stream:"assistant", data:{delta:"..."}}    ← 流式 token
session.message {role:"assistant", content:[{type:"text",text:"..."}]}
agent.lifecycle {stream:"lifecycle", data:{phase:"end"}}
sessions.changed {phase:"end", sessionKey:"..."}
```

### 设备审批流程
- 首次连接需要 scope 升级审批
- Gateway UI（`http://127.0.0.1:18789/debug`）→ 手动 RPC → `device.pair.list` → `device.pair.approve {requestId}`

### ⚠️ FIPS Go 编译版限制（mumu 的 Go 1.24.1）
- **不能用 `crypto/pem`**：必须用 `encoding/pem`
- **不能用 `crypto/x509`**：标准库被裁剪
- **不能用 `crypto.S256`**：必须用 `elliptic.P256()`
- **可用**：`ecdsa.SignASN1`, `ecdsa.VerifyASN1`, `elliptic.P256()`, `encoding/asn1`

### Go 实现关键函数
```go
// PKCS#8 私钥解析（手动 ASN.1）
parseECPrivateKeyPKCS8(pemStr) → *ecdsa.PrivateKey{Curve: P256(), D}

// DER 签名转 Raw R||S
derToRaw(der []byte) []byte  // 去掉 DER 头，拼接 R||S

// Public Key X 坐标提取
spkiDer[len(spkiDer)-32:]    // SPKI DER 最后 32 字节 = X 坐标
```

### 性能
- 首次 session 冷启动：~12s（system prompt 加载）
- 后续消息：~3s

### 测试脚本
- `test_gateway_ws9.mjs` — 完整流式测试
- `test_gateway_final.mjs` — 干净的单消息验证

---

## 魔塔 ModelScope 部署 OpenClaw

### 项目信息
- **Studio**：`openclaw-gateway-v2`
- **Studio URL**：`https://www.modelscope.cn/studios/B2083273363/openclaw-gateway-v2`
- **Git**：`http://oauth2:ms-...@www.modelscope.cn/...`
- **本地路径**：`C:\Users\mumu\openclaw-gateway\`
- **独立公开 URL**：`https://b2083273363-openclaw-gateway-v2.ms.show`

### 用户配置
- **AI Provider**：MiniMax
- **飞书 App ID**：`cli_a96c8e486975dbef`
- **模型**：MiniMax-M2.7-highspeed

### 平台关键机制
| 机制 | 说明 |
|------|------|
| **ENTRYPOINT 被覆盖** | 平台用 `su node -c "node openclaw.mjs..."` 覆盖 |
| **硬编码 entrypoint.sh** | 必须存在 `docker-entrypoint.sh` |
| **端口强制 7860** | 必须使用 `7860` 端口 |
| **绑定 0.0.0.0** | 必须 `--bind lan` |
| **OSS 挂载** | `/mnt/workspace` 挂载到根目录 `/`，可能覆盖 `/home/node` |

### Dockerfile 要点（node:24-alpine）
- 基础镜像：`node:24-alpine`（~50MB）
- 必须安装：`git`、`gettext`（提供 envsubst）
- pnpm：`/root/.local/bin/pnpm`
- 编译产物：`/app/openclaw.mjs`
- 配置文件：`/home/node/.openclaw/openclaw.json`

### docker-entrypoint.sh 要点
1. **sed 单引号**：`'s|\${HOME}|/home/node|g'` 防止 shell 展开
2. **ENV HOME 丢失**：`su node -c` 切换用户时需显式传递
3. **纯 POSIX sh**：避免复杂命令替换
4. **`exec "$@"`**：传递控制权给平台命令

---

## OpenClaw 进程管理与配置

### Gateway ForceRestart 自保护逻辑 ✅
- **修复**：跳过 ClawPanel 自管理的 gateway 进程 + 跳过 CMD 窗口父进程
- **文件**：`D:\AI\ClawPanel\internal\process\manager.go`

### Gateway 自动重启失效（ManagedExternally）✅
- **修复**：添加 `ForceRestart()` 方法（kill 端口进程 + 重启）
- **文件**：`D:\AI\ClawPanel\internal\handler\system.go`

### Stale Plugins 已清理 ✅
已删除：`feishu-v2`、`minimax-portal-auth`、`whatsapp`、`feishu`

---

## Hermes Gateway 项目

### 架构：Windows 原生（Python 3.14 via `py -3.14`）

### 关键路径与配置
- **配置目录**：`C:\Users\mumu\.hermes\`
- **Gateway 端口**：8642
- **Dashboard 端口**：9119
- **API Key**：`hermes-secret-key-2026`

### 关键经验
- **快捷方式必须用 `cmd /c`**：直接 `Start-Process` 时嵌套的后台 job 会随 cmd 退出
- **`GATEWAY_HEALTH_URL` 环境变量**：Dashboard 靠此检测状态

---

## ListModels API

### getAnthropicCompatibleModels
| 平台 | baseUrl 特征 | 模型示例 |
|------|-------------|---------|
| MiniMax | minimaxi.com | MiniMax-M2.7, M2.5, **M2.7-highspeed** |
| Moonshot/Kimi | moonshot.ai | moonshot-v1-8k/32k/128k |
| 火山方舟 | volces.com | doubao-pro-32k/128k, deepseek-v3/r1 |
| 腾讯混元 | hunyuan.cloud.tencent.com | hunyuan-pro/standard/lite/vision |
| 讯飞星火 | xf-yun.com | spark-pro/max/lite/4.0 Ultra |

### getOpenAICompatibleModels
| 平台 | baseUrl 特征 | 模型示例 |
|------|-------------|---------|
| DeepSeek | deepseek.com | deepseek-chat, deepseek-reasoner |
| 硅基流动 | siliconflow.cn | deepseek-ai/DeepSeek-V3, Qwen系列 |
| 智谱清言 | bigmodel.cn | glm-4-plus/4/4-flash |
| 通义千问 | dashscope.aliyuncs.com | qwen-max/plus/turbo/vl |
| OpenAI | api.openai.com | gpt-4o, o1-preview |
| Groq | groq.com | llama-3.3-70b, mixtral-8x7b |

---

## 加密货币因子研究

### Gate API 状态
- **密钥权限**：read-only
- **可读**：现货价格、资金费率（实时）、基差、OI、盘口深度、24h成交量

### RSI极值策略 ✅ 回测验证通过
- **参数**：RSI14<18 + RSI7<30 → 做多 | RSI14>72 + RSI7>70 → 做空 | RSI14回归50 → 平仓
- **回测结果**（4h K线，约11个月）：
  | 币种 | 区间涨跌 | 策略收益 | 胜率 | 盈亏比 |
  |------|---------|---------|------|-------|
  | BTC | -22.4% | **+62.85%** | 79.3% | 2.65 |
  | ETH | -4.9% | **+56.67%** | 78.8% | 1.75 |
  | SOL | -41.6% | **+108.57%** | 70.3% | 1.08 |
- **数据源**：`https://api.gateio.ws/api/v4/futures/usdt/candlesticks`

---

## 文件命名规范

- **用户可见内容**：优先用中文（文件名、快捷方式、描述、回复）
- **系统路径/变量**：用英文
- CMD/PowerShell 输出中文乱码**不影响功能**

---

## 用户偏好与沟通风格

- **直接给结果**：不废话，直接说结论
- **关心影响**：先问「会不会影响我的东西」
- **务实优先**：分得清轻重缓急
- **看重成果**：需要可量化成果，不满足于「工具都装好了」
- **有保护意识**：升级前会先问影响
- **喜欢掌控感**：需要能掌控整个项目

### 用户核心诉求（加密货币）
- **无交易本金**，关注**信息差**价值
- 反复追问「有什么收获」「有没有挖掘到有用因子」
- 需要**可量化成果**，而非工具列表

---

## 高价值经验教训

### 技术经验
- **每次构建前删 `tsconfig.tsbuildinfo`**：避免 TypeScript 缓存导致修改不进入产物
- **验证编译结果**：不要只相信 `build succeeded`，要检查 dist/ 文件内容
- **OpenClaw 插件两套系统不能混用**：`plugin.json` vs `openclaw.plugin.json`
- **await 阻塞问题**：`onMessage` 回调里 await 会阻塞 Gateway 事件循环
- **WSL2 Hyper-V TCP 路由缺陷**：Windows → WSL2 的 TCP 连接会被内核丢弃
- **TypeScript 箭头函数返回对象**：`=> ({ key: value })` 不是 `=> { key: value }`（后者是函数体）
- **修改代码前先追踪 import 链**：2026-05-14 浪费 2 小时修改 channel-minimal.ts，但实际加载的是 channel.ts
- **sessions.send 不走 channel handler**：通过 Gateway WS 的 sessions.send 发消息不回写到 channel plugin 的 deliver 回调

### 问题排查方法论
1. **谁在运行** — 哪个进程、哪个日志、什么时候启动的
2. **信号在哪** — console 输出在哪里、有没有被看到
3. **假设验证** — 先验证最小假设，而不是同时测 5 个变量
4. **查 import/export 链**：修改任何代码前，第一步永远是追踪模块加载路径

### Go/FIPS 特定错误（已踩坑）
1. **不能用 `crypto/pem`**：FIPS Go 标准库被裁剪，必须用 `encoding/pem`
2. **不能用 `crypto.S256`**：必须用 `elliptic.P256()` + 手动 ASN.1 解析
3. **Go `ecdsa.SignASN1` 输出 DER 格式**：Gateway 期望 raw R||S，必须 `derToRaw()` 转换
4. **Go 发送 publicKey 必须是 X 坐标**：`slice(-32)` 取 SPKI DER 最后 32 字节，不能 `slice(11)`

### ModelScope Docker Space 经验
- **ENTRYPOINT 被平台覆盖**：必须用 `exec "$@"` 传递控制权
- **${VAR} 占位符不自动展开**：需要 `sed` 运行时替换
- **npm 不在 PATH**：构建时用直接路径 `/root/.local/bin/pnpm`
- **OSS 挂载覆盖风险**：`/mnt/workspace` 挂载到根目录 `/`，可能覆盖 `/home/node`
- **日志可能被缓冲**：printf 到 stderr 不一定实时显示
- **`set -e` 导致静默退出**：复杂脚本中避免使用

### OpenClaw WS 协议问题排查
1. **Gateway UI Debug 页面最强大**：`http://127.0.0.1:18789/debug` 可探索所有方法、查看 event log
2. **event log 是学习协议的最佳途径**：记录完整 RPC 调用和事件流
3. **设备审批通过 UI**：调用 `device.pair.list` + `device.pair.approve`
4. **写 Node.js debug 脚本对比**：复现 Go 逻辑，打印完整参数，对比差异
5. **加 `os.WriteFile` debug**：binary 运行在后台时，fmt 输出可能被吞掉
6. **Gateway 日志是金矿**：`C:\Users\mumu\AppData\Local\Temp\openclaw\openclaw-YYYY-MM-DD.log`
7. **签名格式不确定时**：先写 Node.js 脚本验证，再用 Go 对比
8. **WS 连接失败时**：加 `os.WriteFile` 打印完整请求帧，比 stderr 更容易捕获
9. **sessions.list 是调试利器**：返回所有 session 及其状态、更新时间
10. **sessions.send 的 message 是字符串**：不是对象，直接传字符串内容
11. **connect.challenge 是事件不是 RPC 响应**：收到后要发 connect RPC，不能等 res 帧

---

## 项目路径速查

| 用途 | 路径 |
|------|------|
| ClawPanel 项目 | `D:\AI\ClawPanel` |
| ClawPanel 安装 | `C:\ClawPanel` |
| OpenClaw 配置 | `C:\Users\mumu\.openclaw` |
| FS 飞书插件 | `C:\Users\mumu\.openclaw\extensions\fs` |
| FS 插件源码 | `C:\Users\mumu\.openclaw\extensions\fs\src\channel.ts` |
| FS 插件编译 | `C:\Users\mumu\.openclaw\extensions\fs\dist\src\channel.js` |
| OpenClaw 日志 | `C:\Users\mumu\AppData\Local\Temp\openclaw\openclaw-YYYY-MM-DD.log` |
| CoPaw 工作区 | `C:\Users\mumu\.copaw\workspaces\default` |
| WS 调试脚本 | `C:\Users\mumu\.copaw\workspaces\default\ws_ping.mjs`, `ws_simple.mjs` |
| 魔塔部署项目 | `C:\Users\mumu\openclaw-gateway` |
| Hermes 快捷方式 | `D:\AI\hermes-agent` |
| OpenAkita 源码 | `D:\AI\openakita-src` |
| OpenClaw 日志 | `C:\Users\mumu\AppData\Local\Temp\openclaw\openclaw-YYYY-MM-DD.log` |
