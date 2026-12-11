@echo off
chcp 65001 > nul

for /f "delims=" %%b in ('git rev-parse --abbrev-ref HEAD 2^>nul') do set "CURRENT_BRANCH=%%b"
if "%CURRENT_BRANCH%"=="" set "CURRENT_BRANCH=unknown"

set "OUT_DIR=."
if /i "%CURRENT_BRANCH%"=="order_management_system_bild_sample" set "OUT_DIR=..\order_management_system_bild_sample"
if /i "%CURRENT_BRANCH%"=="internal_test_bild_sample" set "OUT_DIR=..\internal_test_bild_sample"

if not exist "%OUT_DIR%" (
    echo 出力先ディレクトリが見つかりません: %OUT_DIR%
    pause
    exit /b 1
)

for %%I in ("%OUT_DIR%") do set "RESOLVED_OUT_DIR=%%~fI"
set "OUT_EXE=%RESOLVED_OUT_DIR%\my_parts_app.exe"

echo 現在のブランチ: %CURRENT_BRANCH%
echo 出力先 exe: %OUT_EXE%

echo [0/3] 古いビルド成果物 (dist) を削除しています...
if exist "frontend\dist" rmdir /s /q "frontend\dist"

echo [1/3] フロントエンドのビルドを開始します...
cd frontend
call npm run build
if %ERRORLEVEL% neq 0 (
    echo フロントエンドのビルドに失敗しました。
    pause
    exit /b %ERRORLEVEL%
)
cd ..

echo [2/3] Go シングルバイナリのビルドを開始します...
go build -o "%OUT_EXE%" ./cmd/server/main.go
if %ERRORLEVEL% neq 0 (
    echo Go のビルドに失敗しました。
    pause
    exit /b %ERRORLEVEL%
)

echo [3/3] ビルドが正常に完了しました: %OUT_EXE%
pause