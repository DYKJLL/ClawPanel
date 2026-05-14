$f = Get-Content 'D:\AI\ClawPanel\web\src\pages\Dashboard.tsx'
$lines = New-Object System.Collections.ArrayList

for($i=0; $i -lt 355; $i++) { 
    $lines.Add($f[$i]) | Out-Null
}

# Add log card
$lines.Add('            {/* 日志监控卡片 */}') | Out-Null
$lines.Add('            <div') | Out-Null
$lines.Add('              onClick={() => setIsLogExpanded(!isLogExpanded)}') | Out-Null
$lines.Add('              className={`${modern ? ''relative overflow-hidden rounded-3xl p-5 border border-white/60 dark:border-slate-700/50 bg-[linear-gradient(145deg,rgba(255,255,255,0.82),rgba(239,246,255,0.66))] dark:bg-[linear-gradient(145deg,rgba(15,23,42,0.86),rgba(51,65,85,0.22))] backdrop-blur-xl shadow-[0_18px_40px_rgba(15,23,42,0.06)] cursor-pointer hover:shadow-md transition-shadow' : ''bg-white dark:bg-gray-800 rounded-xl p-4 shadow-sm border border-gray-100 dark:border-gray-700/50 cursor-pointer'} hover:shadow-md transition-shadow`}') | Out-Null
$lines.Add('            >') | Out-Null
$lines.Add('              {modern && <div className="pointer-events-none absolute inset-x-5 top-0 h-px bg-gradient-to-r from-transparent via-white/90 to-transparent dark:via-slate-200/20" />}') | Out-Null
$lines.Add('              <div className="flex items-center justify-between mb-3">') | Out-Null
$lines.Add('                <div className="flex items-center gap-2">') | Out-Null
$lines.Add('                  <div className={`${logErrorCount > 0 ? ''bg-red-50/80 border-red-100 text-red-600 dark:bg-red-900/20 dark:border-red-800/40' : ''bg-amber-50/80 border-amber-100 text-amber-600 dark:bg-amber-900/20 dark:border-amber-800/40''}`}>') | Out-Null
$lines.Add('                    {logErrorCount > 0 ? <AlertTriangle size={16} /> : <Activity size={16} />}') | Out-Null
$lines.Add('                  </div>') | Out-Null
$lines.Add('                  <span className="font-semibold text-sm text-gray-900 dark:text-gray-100 tracking-tight">日志监控</span>') | Out-Null
$lines.Add('                </div>') | Out-Null
$lines.Add('                <ChevronDown size={14} className={`${isLogExpanded ? ''rotate-180'' : ''}` text-gray-400 transition-transform`} />') | Out-Null
$lines.Add('              </div>') | Out-Null
$lines.Add('              <div className="grid grid-cols-2 gap-y-2 gap-x-4">') | Out-Null
$lines.Add('                <div className="flex flex-col">') | Out-Null
$lines.Add('                  <span className="text-[10px] text-gray-400 font-medium uppercase tracking-wider">错误</span>') | Out-Null
$lines.Add('                  <span className="text-xs font-bold text-red-500">${logErrorCount > 0 ? logErrorCount : ''0''}</span>') | Out-Null
$lines.Add('                </div>') | Out-Null
$lines.Add('                <div className="flex flex-col">') | Out-Null
$lines.Add('                  <span className="text-[10px] text-gray-400 font-medium uppercase tracking-wider">警告</span>') | Out-Null
$lines.Add('                  <span className="text-xs font-bold text-amber-500">${logWarnCount > 0 ? logWarnCount : ''0''}</span>') | Out-Null
$lines.Add('                </div>') | Out-Null
$lines.Add('                <div className="flex flex-col col-span-2">') | Out-Null
$lines.Add('                  <span className="text-[10px] text-gray-400 font-medium uppercase tracking-wider">最后更新</span>') | Out-Null
$lines.Add('                  <span className="text-xs font-medium text-gray-600 dark:text-gray-400 truncate">${lastLogTime || ''—''}</span>') | Out-Null
$lines.Add('                </div>') | Out-Null
$lines.Add('              </div>') | Out-Null
$lines.Add('            </div>') | Out-Null

# Close original structure
$lines.Add('          </div>') | Out-Null
$lines.Add('        </div>') | Out-Null
$lines.Add('      )}') | Out-Null
$lines.Add('') | Out-Null
$lines.Add('      {/* Recent activity */}') | Out-Null

for($i=360; $i -lt $f.Length; $i++) { 
    $lines.Add($f[$i]) | Out-Null
}

[System.IO.File]::WriteAllLines('D:\AI\ClawPanel\web\src\pages\Dashboard.tsx', $lines.ToArray(), [System.Text.UTF8Encoding]::new($true))
Write-Host "Done, total lines: $($lines.Count)"
