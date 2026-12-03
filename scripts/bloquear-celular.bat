@echo off
REM Remove a liberacao do painel para outros aparelhos da rede (desfaz o liberar-celular.bat).
net session >nul 2>&1
if errorlevel 1 (
    powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
    exit /b
)
netsh advfirewall firewall delete rule name="ControleGastos 8080"
echo Liberacao removida. O painel continua funcionando neste PC em http://localhost:8080
pause
