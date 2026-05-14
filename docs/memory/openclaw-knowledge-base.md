# OpenClaw 官方知识库

> **来源**：https://docs.openclaw.ai/ + https://github.com/openclaw/openclaw + 官方源码
> **版本**：本文档随官方更新持续维护
> **用途**：所有 OpenClaw 开发必须先读此文档，确保 100% 兼容官方设计

---

## 📌 文档入口

| 资源 | URL |
|------|-----|
| 官方文档 | https://docs.openclaw.ai/ |
| GitHub 仓库 | https://github.com/openclaw/openclaw |
| Discord 社区 | https://discord.gg/clawd |
| 版本发布页 | https://github.com/openclaw/openclaw/releases |

---

## 🏗️ 核心架构

OpenClaw 是一个**个人 AI 助手运行时**，核心组件：

```
OpenClaw Gateway（控制平面）
  ├── HTTP Server（默认端口 18789）
  ├── Plugin System（插件系统）
  │     ├── 内置插件（browser, device-pair, memory-core, phone-control, talk-voice）
  │     └── Channel 插件（feishu, fs, whatsapp, etc.）
  ├── Agent System
  │     └── 1个主 Agent，可配置多个 Agent
  └── Session Manager
```

**Channel ≠ Plugin**：
- Channel 是 Plugin 的一种，专门负责消息收发
- 每个 Channel plugin 在 `openclaw.plugin.json` 中声明 `channels: ["feishu"]`
- Channel 通过 `channels.{channelId}` 配置节配置

---

## 🔌 Plugin System（插件系统）

### 关键文件：`openclaw.plugin.json`

每个插件根目录必须有此文件，OpenClaw 在加载插件代码**之前**先读取此文件做配置验证。

**核心功能**：
1. plugin identity（id, name, version）
2. config validation（configSchema）
3. auth/onboarding metadata
4. activation hints
5. capability snapshots（contracts）
6. **channel-specific config metadata**（channelConfigs）

**Minimal example**：
```json
{
  "id": "voice-call",
  "configSchema": {
    "type": "object",
    "additionalProperties": false,
    "properties": {}
  }
}
```

**Rich example**（含 channelConfigs）：
```json
{
  "id": "feishu",
  "name": "Feishu",
  "description": "Feishu/Lark channel plugin",
  "channels": ["feishu"],
  "configSchema": { ... },
  "channelConfigs": {
    "feishu": {
      "type": "object",
      "properties": {
        "connectionMode": { "type": "string", "enum": ["websocket", "webhook"] },
        "appId": { "type": "string" },
        "appSecret": { "type": "string" }
      }
    }
  }
}
```

### Plugin 加载机制

OpenClaw 使用 `plugins.allow` **白名单**控制加载哪些插件：
```json
{
  "plugins": {
    "allow": ["browser", "feishu", "fs", "memory-core", ...]
  }
}
```

**只有白名单中的插件才会被加载！**

### Plugin 的 entries 配置

```json
{
  "plugins": {
    "entries": {
      "feishu": { "enabled": true },
      "fs": { "enabled": true }
    }
  }
}
```

**两个条件都满足才能激活 plugin**：
1. `plugins.allow` 包含插件 ID
2. `plugins.entries.{id}.enabled !== false`（默认为 true，可以不写 entries）

### Channel Plugin vs Extension Plugin

OpenClaw 有两种插件类型：

| 类型 | 示例 | 说明 |
|------|------|------|
| **Channel Plugin** | `@openclaw/feishu` | 实现消息收发，有 `channels[]` 声明 |
| **Extension Plugin** | `fs`（自定义） | 自定义 channel，用 `@larksuiteoapi/node-sdk` 等 |

---

## 📱 Feishu Channel（飞书官方插件）

### 官方插件包

```
@openclaw/feishu（2026.5.7）
```

### 配置 schema（来源：源码 `channel-BegH3cJm.js`）

```json
{
  "channels": {
    "feishu": {
      "defaultAccount": "primary",
      "connectionMode": "websocket",        // "websocket" | "webhook"
      "enabled": true,
      "accounts": {
        "primary": {
          "enabled": true,
          "appId": "cli_xxx",
          "appSecret": "xxx"
        }
      }
    }
  }
}
```

### 有效配置字段（已验证）

| 字段 | 类型 | 有效值/说明 |
|------|------|------------|
| `connectionMode` | string | `"websocket"`（默认）\| `"webhook"` |
| `defaultAccount` | string | 账号 ID，如 `"primary"` |
| `accounts.{id}.appId` | string | 飞书 App ID（`cli_` 开头）|
| `accounts.{id}.appSecret` | string | 飞书 App Secret |
| `accounts.{id}.enabled` | boolean | true/false |
| `accounts.{id}.connectionMode` | string | 可选的账号级连接模式覆盖 |

### Webhook 模式额外必填字段

```json
{
  "connectionMode": "webhook",
  "verificationToken": "xxx",
  "encryptKey": "xxx",
  "webhookPath": "/feishu/events",
  "webhookHost": "your-domain.com",  // 可选
  "webhookPort": 8443                // 可选
}
```

### 无效/废弃字段（踩坑记录）

以下字段在 `@openclaw/feishu` 2026.5.7 中**不存在或无效**，会导致 `gateway.startup_failed`：
- ❌ `domain` — 不是配置字段（API 调用时才用 domain 参数）
- ❌ `dmPolicy: "allow"` — 有效值：`"open"` \| `"pairing"` \| `"allowlist"` \| `"off"`
- ❌ `reactionNotifications` — 有效值：`"off"` \| `"own"` \| `"all"`
- ❌ `groupPolicy: "mention_only"` — 有效值：`"open"` \| `"allowlist"` \| `"closed"`
- ❌ `typingIndicator` — 不是 channel 配置
- ❌ `streaming` — 不是 channel 配置
- ❌ `resolveSenderNames` — 不是 channel 配置

### 多账号支持

`@openclaw/feishu` 支持多账号：
```json
{
  "channels": {
    "feishu": {
      "defaultAccount": "primary",
      "accounts": {
        "primary": { "appId": "...", "appSecret": "...", "enabled": true },
        "backup": { "appId": "...", "appSecret": "...", "enabled": false }
      }
    }
  }
}
```

### Bot 激活状态

飞书 bot 需要在飞书开发者后台启用机器人功能，并开启**单点登录**（如果 DM policy 是 `pairing`）。

---

## 🔧 配置验证与错误诊断

### `openclaw doctor --fix`

自动修复配置文件中的已知问题：
```bash
openclaw doctor --fix
```

### `openclaw gateway status --deep`

深度诊断 Gateway 状态：
```bash
openclaw gateway status --deep
```

### `openclaw status`

查看完整状态（channels、sessions、plugins）：
```bash
openclaw status
```

### 常见错误

| 错误信息 | 原因 | 解决方案 |
|---------|------|---------|
| `channels.feishu.domain: invalid config` | `domain` 字段不能写在 channel 配置里 | 删除该字段 |
| `channels.feishu.dmPolicy: invalid config` | 值不在有效枚举中 | 改用 `"open"`/`"pairing"`/`"allowlist"` |
| `Channel not registered` | plugin 未在 `plugins.allow` 中声明 | 加入白名单 |
| `plugin fs: channel plugin manifest declares fs without channelConfigs metadata` | fs 插件 `openclaw.plugin.json` 缺少 `channelConfigs` 字段 | 添加 `channelConfigs` schema |

---

## 📦 官方 Channel 列表

从 README 确认支持的所有 channels：
- WhatsApp, Telegram, Slack, Discord, Google Chat, Signal, iMessage, IRC, Microsoft Teams, Matrix, **Feishu**, LINE, Mattermost, Nextcloud Talk, Nostr, Synology Chat, Tlon, Twitch, Zalo, Zalo Personal, WeChat, QQ, WebChat

---

## 🔄 安装与升级

### 推荐安装方式

```bash
# 全局安装
npm i -g openclaw@latest

# 或 pnpm
pnpm add -g openclaw@latest

# 或 bun
bun add -g openclaw@latest
```

### 更新

```bash
openclaw update
# 或
npm update -g openclaw
```

### Windows 安装注意

- 推荐使用 **WSL2**（强烈推荐）
- 原生 Windows 也可以运行，但部分功能受限
- `openclaw onboard` 是推荐的全自动引导安装流程

### Gateway 管理（Windows）

OpenClaw Gateway 应该通过 **scheduled task** 管理，不是手动进程：
```powershell
# 创建 scheduled task
schtasks /create /tn "OpenClaw Gateway" /tr "..." /sc onstart

# 启动/停止
schtasks /run /tn "OpenClaw Gateway"
schtasks /end /tn "OpenClaw Gateway"
```

---

## 🗂️ 配置目录结构

```
~/.openclaw/
├── openclaw.json          # 主配置文件
├── gateway.cmd            # Gateway 启动脚本（供 scheduled task 使用）
├── agents/                # Agent 配置
│   └── main/
│       ├── agent/         # Agent 定义
│       └── sessions/      # 会话数据
├── extensions/            # 第三方插件（如 fs）
│   └── fs/                # 自定义飞书插件
├── logs/                  # 日志
│   └── stability/         # 稳定性报告
└── node_modules/           # 插件 npm 包
```

---

## ⚙️ 关键配置参考

### 完整 `channels` 配置示例

```json
{
  "channels": {
    "feishu": {
      "defaultAccount": "primary",
      "connectionMode": "websocket",
      "enabled": true,
      "accounts": {
        "primary": {
          "enabled": true,
          "appId": "cli_xxx",
          "appSecret": "xxx"
        }
      }
    }
  }
}
```

### 完整 `plugins` 配置示例

```json
{
  "plugins": {
    "allow": [
      "browser",
      "device-pair",
      "feishu",
      "fs",
      "memory-core",
      "minimax",
      "phone-control",
      "talk-voice"
    ],
    "bundledDiscovery": "compat",
    "entries": {
      "browser": { "enabled": true },
      "feishu": { "enabled": true },
      "fs": { "enabled": true }
    },
    "installs": {
      "fs": {
        "installPath": "C:\\Users\\mumu\\.openclaw\\extensions\\fs",
        "installedAt": "2026-05-11T14:18:56Z",
        "source": "path",
        "version": "1.0.0"
      }
    }
  }
}
```

### Gateway 配置

```json
{
  "gateway": {
    "mode": "local",
    "port": 18789,
    "auth": {
      "mode": "token",
      "token": "your-token"
    },
    "controlUi": {
      "allowedOrigins": [
        "file://",
        "http://localhost:19527"
      ]
    }
  }
}
```

### Agent 配置

```json
{
  "agents": {
    "defaults": {
      "model": {
        "primary": "minimax-portal/MiniMax-M2.5-highspeed"
      }
    },
    "list": [
      {
        "id": "main",
        "name": "Main Agent",
        "default": true,
        "model": {
          "primary": "minimax-portal/MiniMax-M2.5-highspeed"
        },
        "agentDir": "~/.openclaw/agents/main/agent",
        "workspace": "~/.openclaw/workspace"
      }
    ]
  }
}
```

---

## 🐛 已知踩坑记录（个人经验）

### 1. `plugins.allow` 白名单遗漏 ✅ 已解决
- **现象**：Channel 插件完全不启动，日志无任何 channel 相关信息
- **原因**：`plugins.allow` 列表不包含 `feishu`
- **解决**：将插件 ID 加入 `plugins.allow`

### 2. `plugins.entries.{id}.enabled: false` 禁用插件 ✅ 已解决
- **现象**：Plugin 在白名单中但状态为 `disabled`
- **原因**：`plugins.entries.fs.enabled: false`
- **解决**：设为 `true` 或删除该 entries 项

### 3. 无效 channel 配置字段导致 startup_failed ✅ 已解决
- **现象**：Gateway 启动失败，`invalid config` 错误
- **原因**：`channels.feishu` 中写了不存在的字段（`domain`, `dmPolicy: "allow"`, `reactionNotifications`）
- **解决**：删除所有非官方支持字段，只保留 `connectionMode`, `accounts`, `defaultAccount`, `enabled`

### 4. `channel-connect-grace` 等待问题
- **现象**：重启 Gateway 后 health check 要等 120s 才认为 channel 连接超时
- **原因**：`channel-connect-grace: 120s` 的设计
- **解决**：耐心等待，或通过日志确认 channel 是否在 120s 内成功连接

### 5. `@openclaw/feishu` vs 自定义 `fs` 插件
- **官方 `@openclaw/feishu`**：完整 channel plugin，需要在 `plugins.allow` + `plugins.entries` 中声明
- **自定义 `fs` 插件**：用 `@larksuiteoapi/node-sdk` WSClient 作为 extension plugin
- **两者可并存**，但配置不要混淆

---

## 📋 开发检查清单（每次开发前必读）

- [ ] 读官方文档：https://docs.openclaw.ai/
- [ ] 确认相关功能的官方文档 URL
- [ ] 检查 `plugins.allow` 是否包含目标 plugin
- [ ] 检查 `plugins.entries.{id}.enabled` 是否正确
- [ ] 检查 `channels.{channelId}` 配置字段是否在官方 schema 中
- [ ] 运行 `openclaw doctor --fix` 验证配置
- [ ] 查看日志确认 plugin/channel 成功启动
- [ ] 用 `openclaw status` 确认 channel 状态

---

## 🔗 官方文档章节导航

```
https://docs.openclaw.ai/                          # 文档首页
https://docs.openclaw.ai/start/getting-started     # 快速开始
https://docs.openclaw.ai/start/wizard              # 向导安装
https://docs.openclaw.ai/install/updating         # 升级指南
https://docs.openclaw.ai/install/docker            # Docker 安装
https://docs.openclaw.ai/install/windows           # Windows 安装
https://docs.openclaw.ai/gateway/configuration     # 网关配置
https://docs.openclaw.ai/channels                  # Channel 概述
https://docs.openclaw.ai/channels/feishu           # 飞书配置
https://docs.openclaw.ai/plugins/overview          # 插件概述
https://docs.openclaw.ai/plugins/manifest          # openclaw.plugin.json
https://docs.openclaw.ai/cli                       # CLI 参考
https://docs.openclaw.ai/help/faq                  # FAQ
https://docs.openclaw.ai/troubleshooting           # 故障排查
```

---

## 📝 版本更新检查流程

每次 OpenClaw 版本更新时，执行以下步骤：

1. **读取 Release Notes**：https://github.com/openclaw/openclaw/releases
2. **检查 Changelog**：是否有配置 schema 变更、breaking changes
3. **检查 Plugin 兼容性**： `@openclaw/feishu` 是否有新版本
4. **运行 `openclaw doctor --fix`**
5. **测试关键功能**（gateway 启动、channel 连接）
6. **更新本文档的相关章节**
