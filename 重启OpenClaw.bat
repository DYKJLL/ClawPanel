@echo off
echo [Restart] 关闭 OpenClaw Gateway...
for /f "tokens=5" %%a in ('netstat -ano ^| findstr :18789 ^| findstr LISTENING') do taskkill /F /PID %%a 2>nul
timeout /t 2 /nobreak >nul
schtasks /Run /TN "OpenClaw Gateway" 2>nul
echo [Restart] 等待 Gateway 启动...
timeout /t 8 /nobreak >nul
netstat -ano | findstr :18789
echo 完成
pause
