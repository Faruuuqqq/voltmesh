@echo off
setlocal
cd /d "%~dp0"
docker compose version >nul 2>&1
if errorlevel 1 (
 echo Pasang dan buka Docker Desktop terlebih dahulu.
 pause
 exit /b 1
)
docker compose up --build -d
if errorlevel 1 (
 echo Periksa apakah Docker Desktop sudah aktif dan internet tersambung.
 pause
 exit /b 1
)
if not defined PORT set "PORT=8080"
if exist .env for /f "tokens=2 delims==" %%P in ('findstr /b "PORT=" .env') do set "PORT=%%P"
echo Menunggu VoltMesh ...
for /L %%i in (1,1,90) do (
 curl.exe -fsS http://127.0.0.1:%PORT%/healthz >nul 2>&1 && goto ready
 timeout /t 2 /nobreak >nul
)
docker compose logs --tail 30 api
pause
exit /b 1
:ready
start "" "http://127.0.0.1:%PORT%"
