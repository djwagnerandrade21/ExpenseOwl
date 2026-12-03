@echo off
REM Para o ExpenseOwl e o bot de Telegram.
taskkill /im telegrambot.exe /f 2>nul
taskkill /im expenseowl.exe /f 2>nul
echo App e bot parados.
pause
