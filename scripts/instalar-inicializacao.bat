@echo off
REM Faz o ExpenseOwl e o bot de Telegram iniciarem junto com o Windows (sem janelas).
REM Rode uma vez, com dois cliques. Para desfazer: remover-inicializacao.bat
cd /d "%~dp0"
powershell -NoProfile -ExecutionPolicy Bypass -Command "$p=[Environment]::GetFolderPath('Startup')+'\ControleGastos.lnk'; $s=(New-Object -ComObject WScript.Shell).CreateShortcut($p); $s.TargetPath='C:\Windows\System32\wscript.exe'; $s.Arguments='\"%~dp0iniciar-oculto.vbs\" 20'; $s.WorkingDirectory='%~dp0'; $s.Description='Controle de Gastos (ExpenseOwl + bot Telegram)'; $s.Save(); Write-Host ('Atalho criado em: ' + $p)"
if errorlevel 1 (
    echo Nao consegui criar o atalho de inicializacao.
    pause
    exit /b 1
)
echo.
echo Iniciando agora...
wscript.exe "%~dp0iniciar-oculto.vbs"
echo Pronto. A partir de agora o app e o bot sobem sozinhos quando o Windows iniciar.
echo Painel: http://localhost:8080
pause
