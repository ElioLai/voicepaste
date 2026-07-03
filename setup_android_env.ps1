# setup_android_env.ps1
# 这是一个自动配置 Android 最小化开发环境的脚本（无需安装庞大的 Android Studio）
# 请在 PowerShell 中右键选择 "使用 PowerShell 运行" 或直接在终端执行

$ErrorActionPreference = "Stop"
Write-Host "========================================="
Write-Host "开始配置 VoicePaste 最小化 Android 开发环境"
Write-Host "========================================="

# 1. 检查并安装 JDK 17
Write-Host "`n[1/4] 检查 JDK 17..."
$javaVersion = ""
try {
    $javaVersion = & java -version 2>&1
} catch {}

if ($javaVersion -match "17\.") {
    Write-Host "JDK 17 已安装，跳过。"
} else {
    Write-Host "未检测到 JDK 17，正在使用 winget 安装 Microsoft OpenJDK 17..."
    winget install Microsoft.OpenJDK.17 --silent --accept-package-agreements --accept-source-agreements
    Write-Host "JDK 17 安装完成。如果稍后报错，请重启电脑以刷新环境变量。"
}

# 2. 配置 Android SDK 目录
$AndroidHome = "$env:LOCALAPPDATA\Android\Sdk"
Write-Host "`n[2/4] 配置 Android SDK 目录: $AndroidHome"
if (!(Test-Path $AndroidHome)) {
    New-Item -ItemType Directory -Force -Path $AndroidHome | Out-Null
}
[Environment]::SetEnvironmentVariable("ANDROID_HOME", $AndroidHome, "User")
$env:ANDROID_HOME = $AndroidHome

# 3. 下载并配置 Command Line Tools
$ExtractPath = "$AndroidHome\cmdline-tools"
$LatestDir = "$ExtractPath\latest"
$SdkManager = "$LatestDir\bin\sdkmanager.bat"

if (!(Test-Path $SdkManager)) {
    Write-Host "`n[3/4] 下载 Android Command Line Tools..."
    # 官方的 Windows CLI 工具下载链接
    $CmdLineToolsUrl = "https://dl.google.com/android/repository/commandlinetools-win-11076708_latest.zip"
    $ZipPath = "$env:TEMP\cmdline-tools.zip"
    
    Invoke-WebRequest -Uri $CmdLineToolsUrl -OutFile $ZipPath
    
    Write-Host "下载完成，正在解压..."
    if (!(Test-Path $ExtractPath)) {
        New-Item -ItemType Directory -Force -Path $ExtractPath | Out-Null
    }
    Expand-Archive -Path $ZipPath -DestinationPath $ExtractPath -Force
    
    # 按照 Android SDK 规范，必须放在 cmdline-tools/latest 下
    $TempCmdLine = "$ExtractPath\cmdline-tools"
    if (Test-Path $TempCmdLine) {
        Rename-Item -Path $TempCmdLine -NewName "latest"
    }
    Remove-Item $ZipPath -Force
    Write-Host "Command Line Tools 配置完成。"
} else {
    Write-Host "`n[3/4] Command Line Tools 已存在，跳过下载。"
}

# 4. 接受许可协议并安装必要的 Platform 和 Build-Tools
Write-Host "`n[4/4] 自动接受 SDK 许可并安装必要组件 (Platform 34, Build-Tools)..."
# 自动输入 'y' 以接受许可
Start-Process -FilePath cmd.exe -ArgumentList "/c echo y | `"$SdkManager`" --licenses" -Wait -NoNewWindow
# 安装基础组件
Start-Process -FilePath cmd.exe -ArgumentList "/c `"$SdkManager`" `"platforms;android-34`" `"build-tools;34.0.0`"" -Wait -NoNewWindow

Write-Host "`n========================================="
Write-Host "环境配置已完成！"
Write-Host "========================================="
Write-Host "提示：现在你可以进入 d:\EMC工作流系统\VoicePaste\android-app 目录运行打包命令了："
Write-Host ".\gradlew.bat assembleDebug"
Write-Host "如果刚刚新装了 JDK，请确保关闭当前终端并重新打开一个新终端再试。"
Write-Host "========================================="
pause
