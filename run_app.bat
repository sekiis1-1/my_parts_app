@echo off
chcp 65001 > nul

for /f "delims=" %%b in ('git rev-parse --abbrev-ref HEAD 2^>nul') do set "CURRENT_BRANCH=%%b"

set "TARGET_DIR=."
if /i "%CURRENT_BRANCH%"=="order_management_system_bild_sample" set "TARGET_DIR=..\order_management_system_bild_sample"
if /i "%CURRENT_BRANCH%"=="internal_test_bild_sample" set "TARGET_DIR=..\internal_test_bild_sample"

for %%I in ("%TARGET_DIR%") do set "RESOLVED_DIR=%%~fI"
set "TARGET_EXE=%RESOLVED_DIR%\my_parts_app.exe"

if not exist "%TARGET_EXE%" (
    echo 対象の exe が見つかりません: %TARGET_EXE%
    echo 先にビルドを実行してください。
    pause
    exit /b 1
)

echo 現在のブランチ: %CURRENT_BRANCH%
echo 起動先: %TARGET_EXE%
cd /d "%RESOLVED_DIR%"
"%TARGET_EXE%"