@echo off
REM Publica o painel SOMENTE para os seus aparelhos do Tailscale, com HTTPS.
REM Antes: instale o Tailscale neste PC e no celular e entre com a mesma conta.
where tailscale >nul 2>&1
if errorlevel 1 (
    if exist "%ProgramFiles%\Tailscale\tailscale.exe" (
        set "TS=%ProgramFiles%\Tailscale\tailscale.exe"
    ) else (
        echo Tailscale nao encontrado. Instale em https://tailscale.com/download/windows e entre na sua conta.
        pause
        exit /b 1
    )
) else (
    set "TS=tailscale"
)
echo Ativando o Tailscale Serve na porta 8080 (somente dentro da sua rede Tailscale)...
echo Se abrir uma pagina pedindo para habilitar certificados HTTPS, aceite e rode este arquivo de novo.
"%TS%" serve --bg 8080
echo.
"%TS%" serve status
echo.
echo Use o endereco https://....ts.net acima no celular (com o Tailscale ligado no celular).
echo Para desligar: "%TS%" serve off
pause
