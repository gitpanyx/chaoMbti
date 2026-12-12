<#
.SYNOPSIS
    潮汕 AI 小程序 —— 一键自动化部署脚本

.DESCRIPTION
    在项目根目录（output/）执行，一次性完成：

      1. 本地预检    gofmt / go build / 前端 build:h5 / 工具链
      2. 线上预检    服务状态 / MySQL 连通 / nginx 语法 / 磁盘 / 接口基线
      3. 打包        交叉编译 linux/amd64 二进制 + H5 产物 tar 包
      4. 上传        scp 到 /opt/deploy-backups/staging/<版本>/
      5. 部署        备份旧版 → 校验 sha256 → 原子替换 → 重启服务
      6. 冒烟测试    服务状态 / 数据库日志 / 接口 / 游客鉴权链路 / 版本号
      7. 更新版本号  成功后写回 VERSION 与 frontend/package.json

    任一环节失败立即中止；第 6 步失败会**自动回滚**到上一版本。

.PARAMETER ServerIp
    服务器公网 IP。默认从环境变量 DEPLOY_SERVER_IP 读取，不在脚本内硬编码。

.PARAMETER SshUser
    SSH 登录用户。默认从环境变量 DEPLOY_SSH_USER 读取，未设置时用 root（需已配置免密登录）。

.PARAMETER Version
    指定版本号（如 1.1.0）。不传则自动在 VERSION 基础上 patch +1。

.PARAMETER CheckOnly
    只做验证与打包，不执行上传和部署。

.PARAMETER SkipWeb
    只部署后端，跳过前端 H5 构建与发布。

.EXAMPLE
    .\deploy.ps1
    .\deploy.ps1 -CheckOnly
    .\deploy.ps1 -Version 1.2.0
    .\deploy.ps1 -SkipWeb
#>
[CmdletBinding()]
param(
    [string]$ServerIp = $env:DEPLOY_SERVER_IP,
    [string]$SshUser  = $(if ($env:DEPLOY_SSH_USER) { $env:DEPLOY_SSH_USER } else { 'root' }),
    [string]$Version  = '',
    [switch]$CheckOnly,
    [switch]$SkipWeb
)

$ErrorActionPreference = 'Stop'

# ---------------- 部署目标（不要把服务器信息硬编码进仓库） ----------------
# 服务器地址通过环境变量注入，避免把公网 IP / 登录用户提交到代码仓库。
#   PowerShell:  $env:DEPLOY_SERVER_IP = 'x.x.x.x'
#   也可用参数覆盖： .\deploy.ps1 -ServerIp x.x.x.x
if ([string]::IsNullOrWhiteSpace($ServerIp)) {
    throw '未指定服务器地址。请先设置环境变量 DEPLOY_SERVER_IP，或使用 -ServerIp <ip> 参数。'
}

# ---------------- 控制台 UTF-8（避免中文乱码） ----------------
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }
# 注意：必须用「不带 BOM」的 UTF8。Encoding.UTF8 会带 BOM，
# 经管道写入 ssh stdin 时会在 bash 第 1 行前插一个 BOM，导致 `set -u` 变成非法命令。
$OutputEncoding = New-Object System.Text.UTF8Encoding($false)

# ---------------- 路径配置 ----------------
$Root             = $PSScriptRoot
$BackendDir       = Join-Path $Root 'backend'
$FrontendDir      = Join-Path $Root 'frontend'
$VersionFile      = Join-Path $Root 'VERSION'
$PackageJson      = Join-Path $FrontendDir 'package.json'
$H5Dist           = Join-Path $FrontendDir 'dist\build\h5'
$StageDir         = Join-Path $env:TEMP 'mini-app-deploy-stage'
$LocalBin         = Join-Path $StageDir 'mini-app'
$LocalH5Tar       = Join-Path $StageDir 'h5.tar.gz'

$RemoteEnvDir     = '/opt/mini-app-backend'
$RemoteBin        = '/opt/mini-app-backend/mini-app'
$RemoteWebDir     = '/opt/mini-app-web'
$RemoteBackupDir  = '/opt/deploy-backups'
$ServiceName      = 'mini-app'

$SshOpts = @('-o', 'BatchMode=yes', '-o', 'StrictHostKeyChecking=accept-new', '-o', 'ConnectTimeout=15', '-o', 'LogLevel=ERROR')
$Target  = "$SshUser@$ServerIp"

# ---------------- 输出助手 ----------------
$script:StepNo = 0
function Write-Step([string]$msg) {
    $script:StepNo++
    Write-Host ''
    Write-Host ("[{0}] {1}" -f $script:StepNo, $msg) -ForegroundColor Cyan
    Write-Host ('-' * 60) -ForegroundColor DarkGray
}
function Write-Ok([string]$msg)   { Write-Host "  [ OK ] $msg" -ForegroundColor Green }
function Write-Bad([string]$msg)  { Write-Host "  [FAIL] $msg" -ForegroundColor Red }
function Write-Warn2([string]$msg){ Write-Host "  [WARN] $msg" -ForegroundColor Yellow }
function Write-Info([string]$msg) { Write-Host "  [INFO] $msg" -ForegroundColor Gray }

function Stop-Deploy([string]$msg) {
    Write-Host ''
    Write-Host "部署中止：$msg" -ForegroundColor Red
    Write-Host ''
    exit 1
}

# ---------------- 远端执行 ----------------
# 把 bash 脚本以 base64 形式随命令下发（远端解码后交给 bash），输出实时打印；返回远端退出码。
# 不用 stdin 管道的原因：PowerShell 会在管道末尾追加 \r\n，可能还会带 BOM，
# 导致 bash 首行 `set -u` 报错、末行 `exit $code` 变成 “numeric argument required”。
function Invoke-Remote([string]$Script, [string]$Label) {
    Write-Info "远端执行：$Label"
    $lf  = $Script -replace "`r`n", "`n"
    $b64 = [Convert]::ToBase64String([System.Text.Encoding]::UTF8.GetBytes($lf))
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $lines = & ssh @SshOpts $Target "printf %s $b64 | base64 -d | bash -s" 2>&1
        $code = $LASTEXITCODE
    } finally { $ErrorActionPreference = $eap }
    foreach ($l in $lines) {
        if ($l -is [System.Management.Automation.ErrorRecord]) {
            Write-Host "         $($l.ToString())" -ForegroundColor Red
        }
        elseif ($l -match '^\s*\[FAIL\]') { Write-Host "  $l" -ForegroundColor Red }
        elseif ($l -match '^\s*\[WARN\]') { Write-Host "  $l" -ForegroundColor Yellow }
        elseif ($l -match '^\s*\[OK\]')   { Write-Host "  $l" -ForegroundColor Green }
        else                              { Write-Host "         $l" -ForegroundColor DarkGray }
    }
    return $code
}

# Windows 上 `npm` 会被解析到 npm.ps1（shim 脚本），该脚本在 `&` 调用时
# 靠语句文本切片还原参数，会错位成 `pm run ...`。因此统一优先取 .exe/.cmd。
function Resolve-Exe([string]$Exe) {
    $app = Get-Command $Exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($app) { return $app.Source }
    return $Exe
}

function Invoke-Native([string]$Exe, [string[]]$ArgList, [string]$WorkDir, [string]$Label) {
    $bin = Resolve-Exe $Exe
    Write-Info "$Label"
    Push-Location $WorkDir
    # 原生命令写到 stderr 的内容（如 sass 弃用警告）会被 2>&1 包成 ErrorRecord，
    # 在 Stop 策略下会误判为致命错误，因此调用期间临时放宽。
    $eap = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $lines = & $bin @ArgList 2>&1
        $code = $LASTEXITCODE
    } finally {
        $ErrorActionPreference = $eap
        Pop-Location
    }
    if ($code -ne 0) {
        Write-Bad "$Label 失败（exit=$code），输出末尾："
        $lines | Select-Object -Last 20 | ForEach-Object { Write-Host "         $_" -ForegroundColor DarkGray }
    }
    return $code
}

# ---------------- 远端脚本：自动回滚（部署/冒烟失败时调用） ----------------
$rollbackScript = @'
set -u
BIN=/opt/mini-app-backend/mini-app
ENVDIR=/opt/mini-app-backend
WEB=/opt/mini-app-web
BK=/opt/deploy-backups
TS=$(cat "$BK/last_deploy_ts" 2>/dev/null || echo "")

echo "回滚目标时间戳：$TS"
if [ -z "$TS" ] || [ ! -f "$BK/mini-app.bak.$TS" ]; then
  echo "[FAIL] 找不到可用备份，无法自动回滚，请人工介入"
  exit 20
fi

cp -p "$BK/mini-app.bak.$TS" "$BIN.tmp.rb"
chmod 755 "$BIN.tmp.rb"
mv -f "$BIN.tmp.rb" "$BIN"
echo "[OK]   已恢复上一版后端二进制"

if [ -d "$WEB.prev" ]; then
  rm -rf "$WEB"; mv "$WEB.prev" "$WEB"
  echo "[OK]   已恢复上一版 H5 产物"
elif [ -f "$BK/web.$TS.tar.gz" ]; then
  rm -rf "$WEB"; mkdir -p "$WEB"
  tar -xzf "$BK/web.$TS.tar.gz" -C "$WEB"
  echo "[OK]   已从归档恢复上一版 H5 产物"
else
  echo "[WARN] 未找到 H5 备份，前端未回滚"
fi

if [ -f "$BK/VERSION.bak.$TS" ]; then
  cp -f "$BK/VERSION.bak.$TS" "$ENVDIR/VERSION"
else
  rm -f "$ENVDIR/VERSION"
fi

systemctl restart mini-app
sleep 3
c=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 http://127.0.0.1:8080/api/v1/quota || true)
if [ "$c" = "200" ]; then
  echo "[OK]   回滚完成，后端已恢复提供服务"
else
  echo "[WARN] 回滚后 /api/v1/quota 返回 $c，请执行 journalctl -u mini-app -n 50 排查"
fi
exit 0
'@

# ============================================================================
# 步骤 0：版本号
# ============================================================================
Write-Host ''
Write-Host '============================================================' -ForegroundColor White
Write-Host '  潮汕 AI 小程序 · 自动化部署' -ForegroundColor White
Write-Host ("  目标服务器：{0}@{1}" -f $SshUser, $ServerIp) -ForegroundColor White
Write-Host '============================================================' -ForegroundColor White

Write-Step '版本号计算'

if (-not (Test-Path $VersionFile)) {
    Set-Content -Path $VersionFile -Value '1.0.0' -Encoding ASCII
    Write-Warn2 "未找到 VERSION，已初始化为 1.0.0"
}
$CurrentVersion = (Get-Content $VersionFile -Raw).Trim()
if ($CurrentVersion -notmatch '^\d+\.\d+\.\d+$') {
    Stop-Deploy "VERSION 内容不合法：'$CurrentVersion'（应形如 1.0.0）"
}

if ($Version -ne '') {
    if ($Version -notmatch '^\d+\.\d+\.\d+$') {
        Stop-Deploy "-Version 参数不合法：'$Version'（应形如 1.1.0）"
    }
    $NewVersion = $Version
} else {
    $parts = $CurrentVersion.Split('.')
    $NewVersion = '{0}.{1}.{2}' -f $parts[0], $parts[1], ([int]$parts[2] + 1)
}

Write-Info "线上当前版本：$CurrentVersion"
Write-Info "本次发布版本：$NewVersion"

# ============================================================================
# 步骤 1：本地预检
# ============================================================================
Write-Step '本地预检：工具链 / 后端编译 / 前端构建'

foreach ($tool in @('go', 'gofmt', 'node', 'npm', 'ssh', 'scp', 'tar')) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        Stop-Deploy "本机缺少命令：$tool"
    }
}
Write-Ok "工具链齐全（go / gofmt / node / npm / ssh / scp / tar）"

foreach ($dir in @($BackendDir, $FrontendDir)) {
    if (-not (Test-Path $dir)) { Stop-Deploy "目录不存在：$dir" }
}

# 1.1 gofmt
Write-Info '后端格式检查：gofmt -l .'
Push-Location $BackendDir
try {
    $unformatted = & gofmt -l . 2>&1
} finally { Pop-Location }
if ($unformatted) {
    Write-Bad '以下文件未通过 gofmt，请先执行 gofmt -w 修复：'
    $unformatted | ForEach-Object { Write-Host "         $_" -ForegroundColor DarkGray }
    Stop-Deploy 'go 代码格式检查未通过'
}
Write-Ok 'gofmt 检查通过（无待格式化文件）'

# 1.2 go build ./...
if ((Invoke-Native 'go' @('build', './...') $BackendDir '后端编译检查：go build ./...') -ne 0) {
    Stop-Deploy '后端编译失败'
}
Write-Ok '后端编译通过'

# 1.3 前端构建
if ($SkipWeb) {
    Write-Warn2 '已指定 -SkipWeb，跳过前端构建'
} else {
    if (-not (Test-Path (Join-Path $FrontendDir 'node_modules'))) {
        if ((Invoke-Native 'npm' @('install') $FrontendDir '安装前端依赖：npm install') -ne 0) {
            Stop-Deploy 'npm install 失败'
        }
    } else {
        Write-Info 'node_modules 已存在，跳过 npm install'
    }

    if ((Invoke-Native 'npm' @('run', 'build:h5') $FrontendDir '构建 H5：npm run build:h5') -ne 0) {
        Stop-Deploy 'H5 构建失败'
    }
    if (-not (Test-Path (Join-Path $H5Dist 'index.html'))) {
        Stop-Deploy "H5 构建产物缺少 index.html（期望目录：$H5Dist）"
    }
    Write-Ok "H5 构建通过，产物：$H5Dist"
}

# ============================================================================
# 步骤 2：线上预检
# ============================================================================
Write-Step '线上预检：服务 / 数据库 / nginx / 磁盘 / 接口基线'

$preCheck = @'
set -u
ENVFILE=/opt/mini-app-backend/.env.production
WEB=/opt/mini-app-web
fail=0
ok()   { echo "[OK]   $1"; }
bad()  { echo "[FAIL] $1"; fail=1; }
getenv() { sed -n "s|^$1=||p" "$ENVFILE" | head -n1 | tr -d '\r'; }

[ -f "$ENVFILE" ] && ok "环境变量文件存在（$ENVFILE）" || bad "缺少 $ENVFILE"

if systemctl is-active --quiet mini-app; then ok "systemd 服务 mini-app 运行中"; else bad "systemd 服务 mini-app 未运行"; fi
if [ "$(systemctl is-enabled mini-app 2>/dev/null)" = "enabled" ]; then ok "mini-app 已设置开机自启"; else bad "mini-app 未设置开机自启"; fi

if nginx -t >/dev/null 2>&1; then ok "nginx 配置语法正确"; else bad "nginx 配置语法有误（nginx -t）"; fi

avail=$(df -Pm /opt | awk 'NR==2{print $4}')
if [ "$avail" -ge 300 ]; then ok "/opt 剩余空间 ${avail}MB"; else bad "/opt 剩余空间仅 ${avail}MB，低于 300MB 阈值"; fi

DBH=$(getenv DB_HOST); DBP=$(getenv DB_PORT); DBU=$(getenv DB_USER); DBW=$(getenv DB_PASSWORD); DBN=$(getenv DB_NAME)
if [ -z "$DBW" ]; then
  bad "无法从 $ENVFILE 读取 DB_PASSWORD"
elif MYSQL_PWD="$DBW" mysql -h"$DBH" -P"$DBP" -u"$DBU" -N -B -e "SELECT 1" "$DBN" >/dev/null 2>&1; then
  ok "MySQL 连接成功（$DBU@$DBH:$DBP/$DBN）"
else
  bad "MySQL 连接失败（$DBU@$DBH:$DBP/$DBN）"
fi

c=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 http://127.0.0.1:8080/api/v1/quota)
[ "$c" = "200" ] && ok "基线：后端 /api/v1/quota 返回 200" || bad "基线：后端 /api/v1/quota 返回 $c"

if [ "$__SKIP_WEB__" = "0" ]; then
  c=$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 http://127.0.0.1/)
  [ "$c" = "200" ] && ok "基线：H5 首页返回 200" || bad "基线：H5 首页返回 $c"
  [ -d "$WEB" ] && ok "H5 目录存在（$WEB）" || bad "缺少 H5 目录 $WEB"
fi

mkdir -p /opt/deploy-backups && ok "备份目录就绪（/opt/deploy-backups）"
exit $fail
'@
$skipWebFlag = if ($SkipWeb) { '1' } else { '0' }
$preCheck = $preCheck.Replace('__SKIP_WEB__', $skipWebFlag)

if ((Invoke-Remote $preCheck '线上预检') -ne 0) {
    Stop-Deploy '线上预检未通过，已阻止部署'
}
Write-Ok '线上预检全部通过'

# ============================================================================
# 步骤 3：打包
# ============================================================================
Write-Step '打包：交叉编译后端二进制 + 压缩 H5 产物'

if (Test-Path $StageDir) { Remove-Item $StageDir -Recurse -Force }
New-Item -ItemType Directory -Path $StageDir -Force | Out-Null

$oldGoos = $env:GOOS; $oldGoarch = $env:GOARCH; $oldCgo = $env:CGO_ENABLED
$env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
try {
    $rc = Invoke-Native 'go' @('build', '-trimpath', '-ldflags', '-s -w', '-o', $LocalBin, '.') $BackendDir '交叉编译：GOOS=linux GOARCH=amd64 go build'
} finally {
    $env:GOOS = $oldGoos; $env:GOARCH = $oldGoarch; $env:CGO_ENABLED = $oldCgo
}
if ($rc -ne 0) { Stop-Deploy '后端交叉编译失败' }

if (-not (Test-Path $LocalBin)) { Stop-Deploy "未生成二进制：$LocalBin" }
$binSize = [math]::Round((Get-Item $LocalBin).Length / 1MB, 2)
$binSha  = (Get-FileHash -Path $LocalBin -Algorithm SHA256).Hash.ToLower()
Write-Ok "后端二进制就绪：${binSize} MB，sha256=$($binSha.Substring(0,16))..."

if ($SkipWeb) {
    Write-Warn2 '已指定 -SkipWeb，不上传 H5 产物'
} else {
    & tar -czf $LocalH5Tar -C $H5Dist . 2>&1 | Out-Null
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path $LocalH5Tar)) {
        Stop-Deploy 'H5 产物打包失败（tar -czf）'
    }
    $tarSize = [math]::Round((Get-Item $LocalH5Tar).Length / 1MB, 2)
    Write-Ok "H5 产物就绪：${tarSize} MB"
}

if ($CheckOnly) {
    Write-Host ''
    Write-Host '已指定 -CheckOnly：验证与打包均通过，未执行部署。' -ForegroundColor Yellow
    Write-Host ''
    exit 0
}

# ============================================================================
# 步骤 4：上传
# ============================================================================
Write-Step "上传产物到 $RemoteBackupDir/staging/$NewVersion"

$stageRemote = "$RemoteBackupDir/staging/$NewVersion"
& ssh @SshOpts $Target "mkdir -p '$stageRemote'" 2>&1 | Out-Null
if ($LASTEXITCODE -ne 0) { Stop-Deploy '无法在服务器创建暂存目录（SSH 连接失败？）' }
Write-Ok "暂存目录已就绪：$stageRemote"

Write-Info "上传后端二进制（$binSize MB）"
& scp @SshOpts $LocalBin "${Target}:$stageRemote/mini-app" 2>&1 | Out-Null
if ($LASTEXITCODE -ne 0) { Stop-Deploy '后端二进制上传失败' }
Write-Ok '后端二进制上传完成'

if (-not $SkipWeb) {
    Write-Info '上传 H5 产物'
    & scp @SshOpts $LocalH5Tar "${Target}:$stageRemote/h5.tar.gz" 2>&1 | Out-Null
    if ($LASTEXITCODE -ne 0) { Stop-Deploy 'H5 产物上传失败' }
    Write-Ok 'H5 产物上传完成'
}

# ============================================================================
# 步骤 5：部署
# ============================================================================
Write-Step '部署：备份 → 校验 → 替换 → 重启'

$deployScript = @'
set -eu
BIN=/opt/mini-app-backend/mini-app
ENVDIR=/opt/mini-app-backend
WEB=/opt/mini-app-web
BK=/opt/deploy-backups
STAGE=$BK/staging/__VER__
NEWVER=__VER__
NEWSHA=__SHA__
SKIPWEB=__SKIP_WEB__
TS=$(date +%Y%m%d_%H%M%S)

echo "$TS" > "$BK/last_deploy_ts"
echo "备份时间戳：$TS"

cp -p "$BIN" "$BK/mini-app.bak.$TS"
[ -f "$ENVDIR/VERSION" ] && cp -p "$ENVDIR/VERSION" "$BK/VERSION.bak.$TS" || true
if [ "$SKIPWEB" = "0" ] && [ -d "$WEB" ]; then
  tar -czf "$BK/web.$TS.tar.gz" -C "$WEB" .
fi
echo "[OK]   已备份当前二进制与 H5 产物"

ACT=$(sha256sum "$STAGE/mini-app" | cut -d' ' -f1)
if [ "$ACT" != "$NEWSHA" ]; then
  echo "[FAIL] 上传的二进制校验不一致：期望 $NEWSHA，实际 $ACT"
  exit 10
fi
echo "[OK]   二进制 sha256 校验一致"

cp -p "$STAGE/mini-app" "$BIN.tmp.$TS"
chmod 755 "$BIN.tmp.$TS"
mv -f "$BIN.tmp.$TS" "$BIN"
echo "[OK]   后端二进制已替换"

if [ "$SKIPWEB" = "0" ]; then
  rm -rf "$WEB.new"; mkdir -p "$WEB.new"
  tar -xzf "$STAGE/h5.tar.gz" -C "$WEB.new"
  if [ ! -f "$WEB.new/index.html" ]; then echo "[FAIL] H5 产物缺少 index.html"; exit 11; fi
  rm -rf "$WEB.prev"
  mv "$WEB" "$WEB.prev"
  mv "$WEB.new" "$WEB"
  echo "[OK]   H5 产物已替换（上一版保留在 $WEB.prev）"
fi

echo "$NEWVER" > "$ENVDIR/VERSION"
chmod 644 "$ENVDIR/VERSION"
if [ "$SKIPWEB" = "0" ]; then echo "$NEWVER" > "$WEB/VERSION"; chmod 644 "$WEB/VERSION"; fi

systemctl restart mini-app
ready=0; spent=0
for i in $(seq 1 30); do
  c=$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 http://127.0.0.1:8080/api/v1/quota || true)
  if [ "$c" = "200" ]; then ready=1; spent=$i; break; fi
  sleep 1
done
if [ "$ready" != "1" ]; then
  echo "[FAIL] 后端重启后 30 秒内未就绪"
  exit 12
fi
echo "[OK]   后端已重启并就绪（约 ${spent}s）"

rm -rf "$STAGE"
exit 0
'@
$deployScript = $deployScript.Replace('__VER__', $NewVersion).Replace('__SHA__', $binSha).Replace('__SKIP_WEB__', $skipWebFlag)

if ((Invoke-Remote $deployScript "部署 $NewVersion") -ne 0) {
    Write-Bad '部署执行失败，开始自动回滚'
    $null = Invoke-Remote $rollbackScript '自动回滚'
    Stop-Deploy '部署失败，已回滚到上一版本'
}
Write-Ok '部署完成'

# ============================================================================
# 步骤 6：冒烟测试
# ============================================================================
Write-Step '冒烟测试：服务 / 数据库 / 接口 / 游客鉴权链路 / 版本号'

$smokeScript = @'
set -u
NEWVER=__VER__
BASE=http://127.0.0.1:8080
fail=0
chk() { if [ "$2" = "$3" ]; then echo "[OK]   $1（$3）"; else echo "[FAIL] $1（期望 $2，实际 $3）"; fail=1; fi }

chk "systemd 服务 active" "active" "$(systemctl is-active mini-app)"

if journalctl -u mini-app --since "-90s" --no-pager 2>/dev/null | grep -q "Database connected & migrated successfully"; then
  echo "[OK]   启动日志确认数据库连接与迁移成功"
else
  echo "[FAIL] 启动日志未见 Database connected & migrated successfully"; fail=1
fi

chk "GET  /api/v1/quota（存活）"        "200" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 $BASE/api/v1/quota)"
chk "GET  /api/v1/dashboard（读库）"    "200" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 $BASE/api/v1/dashboard)"
chk "GET  /api/v1/personality/labels"  "200" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 $BASE/api/v1/personality/labels)"

GID=$(head -c 16 /dev/urandom | od -An -tx1 | tr -d ' \n')
RESP=$(curl -s --max-time 15 -X POST "$BASE/api/v1/guest-login" -H 'Content-Type: application/json' -d "{\"guest_id\":\"$GID\"}")
TOKEN=$(printf '%s' "$RESP" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
if [ -n "$TOKEN" ]; then
  echo "[OK]   POST /api/v1/guest-login 已签发 token"
else
  echo "[FAIL] guest-login 未返回 token：$RESP"; fail=1
fi

if [ -n "$TOKEN" ]; then
  chk "GET  /api/v1/user/info（带 token）"        "200" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 -H "Authorization: Bearer $TOKEN" $BASE/api/v1/user/info)"
  chk "GET  /api/v1/admin/status（游客须被拒）"   "403" "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 -H "Authorization: Bearer $TOKEN" $BASE/api/v1/admin/status)"
fi

if [ "$__SKIP_WEB__" = "0" ]; then
  chk "GET  /（H5 首页）"   "200"     "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 http://127.0.0.1/)"
  chk "GET  /VERSION"       "$NEWVER" "$(curl -s --max-time 10 http://127.0.0.1/VERSION | tr -d '\r\n')"
fi

exit $fail
'@
$smokeScript = $smokeScript.Replace('__VER__', $NewVersion).Replace('__SKIP_WEB__', $skipWebFlag)

if ((Invoke-Remote $smokeScript '冒烟测试') -ne 0) {
    Write-Bad '冒烟测试未通过，开始自动回滚'
    Write-Host ''
    $null = Invoke-Remote $rollbackScript '自动回滚'
    Stop-Deploy '冒烟测试失败，已回滚到上一版本'
}
Write-Ok '冒烟测试全部通过'

# ============================================================================
# 步骤 7：更新版本号
# ============================================================================
Write-Step '更新整体版本号'

Set-Content -Path $VersionFile -Value $NewVersion -Encoding ASCII
Write-Ok "VERSION → $NewVersion"

if (Test-Path $PackageJson) {
    $pkgRaw = Get-Content $PackageJson -Raw
    $pkgNew = [regex]::Replace($pkgRaw, '"version"\s*:\s*"[^"]*"', ('"version": "{0}"' -f $NewVersion), 1)
    if ($pkgNew -ne $pkgRaw) {
        [System.IO.File]::WriteAllText($PackageJson, $pkgNew, (New-Object System.Text.UTF8Encoding($false)))
        Write-Ok "frontend/package.json → $NewVersion"
    } else {
        Write-Warn2 'frontend/package.json 未找到 version 字段，未修改'
    }
}

# ============================================================================
# 汇总
# ============================================================================
Write-Host ''
Write-Host '============================================================' -ForegroundColor Green
Write-Host ("  部署成功：{0} → {1}" -f $CurrentVersion, $NewVersion) -ForegroundColor Green
Write-Host '============================================================' -ForegroundColor Green
Write-Host ("  访问地址   http://{0}/" -f $ServerIp) -ForegroundColor White
Write-Host ("  版本号     {0}" -f $NewVersion) -ForegroundColor White
Write-Host ("  后端服务   systemctl status {0}" -f $ServiceName) -ForegroundColor White
Write-Host  "  实时日志   ssh $Target 'journalctl -u $ServiceName -f'" -ForegroundColor White
Write-Host  "  备份目录   $RemoteBackupDir" -ForegroundColor White
Write-Host ''
exit 0
