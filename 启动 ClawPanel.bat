@echo off
chcp 65001 >nul
title ClawPanel 启动器

echo ========================================
echo       ClawPanel 控制面板启动器
echo ========================================
echo.

:: 启动 OpenClaw Gateway
echo 正在启动 OpenClaw Gateway...
start "" "C:\Program Files\nodejs\node.exe" "C:\Users\mumu\AppData\Roaming\npm\node_modules\openclaw\dist\index.js" gateway --port 18789

:: 等待 Gateway 启动
timeout /t 3 /nobreak >nul

:: 启动 ClawPanel
echo 正在启动 ClawPanel...
start "" "C:\ClawPanel\clawpanel.exe"

:: 等待启动
timeout /t 2 /nobreak >nul

:: 打开浏览器
echo 正在打开浏览器...
start http://127.0.0.1:19527

echo.
echo ========================================
echo  ClawPanel 和 OpenClaw Gateway 已启动！
echo ========================================
echo.
echo 控制面板: http://127.0.0.1:19527
echo Gateway:  http://127.0.0.1:18789
echo.
pause
