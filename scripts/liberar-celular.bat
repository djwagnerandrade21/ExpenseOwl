@echo off
REM Libera o painel (porta 8080) para o celular na MESMA rede Wi-Fi de casa.
REM Precisa de permissao de administrador (o Windows vai perguntar).
net session >nul 2>&1
if errorlevel 1 (
    powershell -NoProfile -Command "Start-Process -FilePath '%~f0' -Verb RunAs"
    exit /b
)
echo Criando regra no Firewall do Windows (somente redes PRIVADAS)...
netsh advfirewall firewall delete rule name="ControleGastos 8080" >nul 2>&1
netsh advfirewall firewall add rule name="ControleGastos 8080" dir=in action=allow protocol=TCP localport=8080 profile=private
echo.
powershell -NoProfile -ExecutionPolicy Bypass -Command ^
 "$p = Get-NetConnectionProfile | Where-Object { $_.IPv4Connectivity -ne 'Disconnected' };" ^
 "foreach ($c in $p) { if ($c.NetworkCategory -eq 'Public') { Write-Host ('ATENCAO: a rede ' + $c.Name + ' esta como PUBLICA. Mude para PRIVADA em Configuracoes > Rede e Internet > Wi-Fi/Ethernet > (sua rede) > Perfil de rede: Privado.') -ForegroundColor Yellow } };" ^
 "$ips = Get-NetIPAddress -AddressFamily IPv4 | Where-Object { $_.IPAddress -notlike '127.*' -and $_.IPAddress -notlike '169.254.*' -and $_.IPAddress -notlike '100.*' -and $_.PrefixOrigin -ne 'WellKnown' };" ^
 "Write-Host ''; Write-Host 'No celular (conectado no mesmo Wi-Fi), abra no navegador:' -ForegroundColor Green;" ^
 "foreach ($i in $ips) { Write-Host ('   http://' + $i.IPAddress + ':8080   (' + $i.InterfaceAlias + ')') }"
echo.
echo Para desfazer: bloquear-celular.bat
pause
