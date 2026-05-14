# Hermes Agent + Hermes Web UI 部署文档

> **最后更新**：2026-05-10
> **架构**：WSL2 原生运行 + Windows 端口转发（无 Docker Desktop）

### 关键教训：systemd SIGTERM 问题
**现象**：hermes-gateway 启动后 3-20 秒必被 SIGTERM 杀死，循环重启。
**根因**：WSL2 内 systemd 的 `hermes-gateway.service`（有 `Restart=on-failure`）对进程发出 SIGTERM。
**解法**：
1. `systemctl --user stop hermes-gateway`
2. `systemctl --user disable hermes-gateway`（移除 symlink）
3. 使用 Python 双 fork 守护进程 (`/root/run_hermes.py`) 启动 hermes，与 systemd 完全解耦

---

## 一、组件架构

```
浏览器 → localhost:8648 (Hermes Web UI BFF Server，Node.js)
              ↓
         localhost:8642 (Hermes Gateway API，WSL2 Ubuntu-22.04)
              ↓
         D:\AI\hermes-agent (Agent 核心引擎，Python 3.14 + hermes v0.13.0)
              ↓
         C:\Users\mumu\.hermes\ (配置/会话/记忆)
```

**三个独立进程**（均通过快捷方式一键启动）：
1. **Hermes-Gateway** 窗口 → WSL2 hermes-gateway（端口 8642）
2. **Hermes-Vite** 窗口 → Vite 热重载开发服务器（端口 5173）
3. **Hermes-BFF** 窗口 → BFF Server API（端口 8648）

---

## 二、文件位置速查

| 用途 | 路径 |
|------|------|
| **快捷方式和脚本** | **`D:\AI\hermes-web-ui\`** |
| 启动快捷方式 | `D:\AI\hermes-web-ui\启动Hermes.lnk` |
| 关闭快捷方式 | `D:\AI\hermes-web-ui\关闭Hermes.lnk` |
| 启动脚本 | `D:\AI\hermes-web-ui\启动Hermes.bat` |
| 关闭脚本 | `D:\AI\hermes-web-ui\关闭Hermes.bat` |
| 健康检查脚本 | `D:\AI\hermes-web-ui\test_http.py` |
| Hermes Web UI | `D:\AI\hermes-web-ui` |
| Hermes Agent | `D:\AI\hermes-agent` |
| Hermes 配置 | `C:\Users\mumu\.hermes\config.yaml` |
| Hermes 环境变量 | `C:\Users\mumu\.hermes\.env` |
| 守护进程脚本 | `/root/run_hermes.py`（WSL2 内） |

---

## 三、一键启动 / 关闭

### 启动（一键全部启动）
```
双击 → D:\AI\hermes-web-ui\启动Hermes.lnk
```
会打开三个 CMD 窗口（Hermes-Gateway / Hermes-Vite / Hermes-BFF），等待约 12 秒自检完成，然后弹出浏览器。

### 关闭（一键全部停止）
```
双击 → D:\AI\hermes-web-ui\关闭Hermes.lnk
```

### 启动脚本做了什么
1. 启动/重启 IP Helper 服务（端口转发依赖）
2. 配置 `netsh interface portproxy`（127.0.0.1:8642 → WSL2 IP:8642）
3. 在 WSL2 启动 hermes-gateway（直接调用，不通过 systemd）
4. 启动 Vite Dev Server（端口 5173）
5. 启动 BFF Server（端口 8648）
6. 自检 Gateway 健康状态
7. 打开浏览器访问 http://localhost:8648

### 关闭脚本做了什么
1. 停止 WSL2 hermes-gateway 进程（pkill）
2. 关闭 Windows 端口 8648 和 5173 的 node 进程
3. 清理端口转发规则

---

## 四、WSL2 原生网络说明

**无需 Docker Desktop**：WSL2 自动将监听 `0.0.0.0:PORT` 的服务暴露给 Windows `localhost:PORT`。

但为了兼容性，脚本额外配置了 `netsh interface portproxy`：
```
netsh interface portproxy add v4tov4 listenport=8642 listenaddress=127.0.0.1 connectport=8642 connectaddress=<WSL2_IP>
```

**依赖**：IP Helper 服务（iphlpsvc）必须运行，每次启动脚本会自动启动它。

---

## 五、访问地址

| 服务 | 地址 | 说明 |
|------|------|------|
| Web UI | http://localhost:8648 | 完整管理面板 |
| Gateway API | http://localhost:8642 | API Server |
| Vite 热重载 | http://localhost:5173 | 开发用，前端热更新 |

**API Key**：`hermes-secret-key-2026`

---

## 六、关键配置

### config.yaml（`C:\Users\mumu\.hermes\config.yaml`）
```yaml
api_server:
  enabled: true
  port: 8642
  host: 0.0.0.0
platforms:
  api_server:
    enabled: true
    extra:
      host: 0.0.0.0
      port: 8642
      key: hermes-secret-key-2026
```

### .env（`C:\Users\mumu\.hermes\.env`）
```
API_SERVER_HOST=0.0.0.0
API_SERVER_KEY=hermes-secret-key-2026
```

---

## 七、WSL2 环境

| 项目 | 值 |
|------|---|
| 分发版 | Ubuntu-22.04 |
| hermes-agent 路径 | `/mnt/d/AI/hermes-agent` |
| venv 路径 | `/mnt/d/AI/hermes-agent/.venv` |
| hermes 入口 | `/mnt/d/AI/hermes-agent/.venv/bin/hermes` |
| `.hermes` 软链接 | `/root/.hermes` → `/mnt/c/Users/mumu/.hermes` |
| Python 版本 | 3.14.4 |
| hermes 版本 | v0.13.0 |

---

## 八、开发指南

### 修改 Web UI 后重启 BFF Server
双击 `关闭Hermes.lnk`，再双击 `启动Hermes.lnk`

### 修改 Hermes Agent
直接在 Hermes-Gateway CMD 窗口内 Ctrl+C 停止，再手动运行：
```bash
cd /root/.hermes
/mnt/d/AI/hermes-agent/.venv/bin/python /mnt/d/AI/hermes-agent/.venv/bin/hermes gateway run --replace
```

---

## 九、已知问题

### Q: 快捷方式打不开？
A: 检查 `C:\Users\mumu\启动Hermes.bat` 是否存在，用记事本打开查看路径是否正确。

### Q: Gateway 自检失败？
A: 在 Hermes-Gateway 窗口查看错误信息，常见原因：端口被占用、配置错误。

### Q: BFF Server 未就绪？显示 ENOENT index.html？
A: BFF Server 找的是 `packages/server/client/index.html`，但构建产物在 `workspace/dist/client`。**启动脚本已自动修复**（创建 Junction 软链接）。

### Q: 快捷方式变成乱码？
A: Windows 控制台编码问题，文件名本身是中文 NTFS Unicode，实际正常显示请用 Chrome 访问 `file://C:\Users\mumu\` 查看。

---

## 十、版本信息

| 组件 | 版本 |
|------|------|
| Hermes Agent | v0.13.0 |
| Hermes Web UI | v0.5.16 |
| Python | 3.14.4（uv 管理） |
| Node.js | v24.15.0 |
| WSL2 | Ubuntu-22.04 |
