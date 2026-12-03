@echo off
REM Remove o início automático com o Windows (não apaga nenhum dado).
del "%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup\ControleGastos.lnk" 2>nul
echo Inicio automatico removido. O app e o bot continuam rodando ate voce usar parar.bat ou reiniciar.
pause
