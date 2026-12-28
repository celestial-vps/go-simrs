@echo off
REM Penggunaan: run-migrate.bat [create-db | up | down | down-all | version | force <n> | drop]
REM Tanpa argumen = membuat database (jika belum ada) lalu menjalankan seluruh migrasi.
setlocal
cd /d "%~dp0"
if "%~1"=="" (
    powershell -NoProfile -ExecutionPolicy Bypass -File "scripts\migrate.ps1" create-db
    if errorlevel 1 exit /b 1
    powershell -NoProfile -ExecutionPolicy Bypass -File "scripts\migrate.ps1" up
) else (
    powershell -NoProfile -ExecutionPolicy Bypass -File "scripts\migrate.ps1" %1 %2
)
exit /b %errorlevel%
