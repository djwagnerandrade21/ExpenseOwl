@echo off
REM Inicia o ExpenseOwl e o bot de Telegram no Windows.
REM Coloque este arquivo na mesma pasta de expenseowl.exe, telegrambot.exe e bot.env.
cd /d "%~dp0"
start "ExpenseOwl" expenseowl.exe -port 8080
timeout /t 2 /nobreak >nul
if exist bot.env (
    start "Bot Telegram" telegrambot.exe
) else (
    echo Arquivo bot.env nao encontrado: o bot nao foi iniciado.
    echo Copie bot.env.exemplo para bot.env e preencha o token.
)
start "" http://localhost:8080
