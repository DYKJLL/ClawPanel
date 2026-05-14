@echo off
title Close OpenClaw
echo [Close] 停止 OpenClaw Gateway...
schtasks /End /TN "OpenClaw Gateway" 2>nul
echo [Close] 清理残留进程...
for /f "tokens=5" %%a in ('netstat -ano ^| findstr :18789 ^| findstr LISTENING') do (
    taskkill /F /PID %%a 2>nul
)
echo [Close] 完成
timeout /t 1 /nobreak >nul
