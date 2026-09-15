@echo off
chcp 65001 > nul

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
go build -o my_parts_app.exe ./cmd/server/main.go
if %ERRORLEVEL% neq 0 (
    echo Go のビルドに失敗しました。
    pause
    exit /b %ERRORLEVEL%
)

echo [3/3] ビルドが正常に完了しました: my_parts_app.exe
pause