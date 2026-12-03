@echo off
REM Inicia o ExpenseOwl e o bot de Telegram (sem janelas) e abre o painel no navegador.
REM Se ja estiverem rodando, so abre o navegador.
cd /d "%~dp0"
if not exist bot.env (
    echo Arquivo bot.env nao encontrado: so o app vai iniciar, o bot nao.
    echo Copie bot.env.exemplo para bot.env e preencha o token.
    timeout /t 5
)
wscript.exe "%~dp0iniciar-oculto.vbs"
timeout /t 2 /nobreak >nul
start "" http://localhost:8080
