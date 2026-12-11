@echo off
chcp 65001 > nul
set EXE_PATH=%~dp0my_parts_app.exe
set SHORTCUT_PATH=%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\MyPartsApp.lnk

echo スタートアップ登録を開始します...
powershell -Command "$s=(New-Object -COM WScript.Shell).CreateShortcut('%SHORTCUT_PATH%'); $s.TargetPath='%EXE_PATH%'; $s.WorkingDirectory='%~dp0'; $s.Save()"

if %ERRORLEVEL% equ 0 (
    echo スタートアップへの登録が完了しました。
) else (
    echo スタートアップ登録に失敗しました。
)
pause