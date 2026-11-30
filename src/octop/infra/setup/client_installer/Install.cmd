@echo off
setlocal DisableDelayedExpansion
pushd "%~dp0" || exit /b 1
if not exist "payload\mosswork.exe" goto failed
set "origin="
set /p "origin="<"payload\server-url.txt"
if not defined origin goto install
powershell.exe -NoProfile -NonInteractive -Command ^
  "$ErrorActionPreference = 'Stop';" ^
  "$dir = if ($env:MOSSWORK_HOME) { $env:MOSSWORK_HOME } else { Join-Path $env:USERPROFILE '.mosswork' };" ^
  "$null = [IO.Directory]::CreateDirectory($dir); $path = Join-Path $dir 'desktop-settings.json';" ^
  "$staged = Join-Path $dir ([Guid]::NewGuid().ToString());" ^
  "$url = [IO.File]::ReadAllText((Resolve-Path 'payload/server-url.txt')).Trim();" ^
  "$prefs = if ([IO.File]::Exists($path)) { Get-Content -LiteralPath $path -Raw -Encoding UTF8 | ConvertFrom-Json } else { [pscustomobject]@{} };" ^
  "if ($prefs.companyUrl -cne $url) { $prefs | Add-Member -Force -NotePropertyName companyRemember -NotePropertyValue $false; $prefs | Add-Member -Force -NotePropertyName companyAccountLogin -NotePropertyValue $false };" ^
  "$prefs | Add-Member -Force -NotePropertyName companyUrl -NotePropertyValue $url; $prefs | Add-Member -Force -NotePropertyName connectionMode -NotePropertyValue 'company';" ^
  "try { [IO.File]::WriteAllText($staged, ($prefs | ConvertTo-Json -Depth 32)); if ([IO.File]::Exists($path)) { [IO.File]::Replace($staged, $path, [NullString]::Value) } else { [IO.File]::Move($staged, $path) } } finally { [IO.File]::Delete($staged) }"
if errorlevel 1 goto failed
:install
start "" "payload\mosswork.exe"
popd
exit /b 0
:failed
echo Could not configure mosswork. Extract the entire ZIP and run Install.cmd again.
pause
exit /b 1
