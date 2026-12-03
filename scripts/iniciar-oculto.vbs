' Inicia o ExpenseOwl e o bot de Telegram sem abrir janelas.
' Usado na inicialização do Windows (veja instalar-inicializacao.bat).
' Os registros ficam na pasta "logs", ao lado deste arquivo.
Option Explicit
Dim sh, fso, pasta, wmi, atraso
Set sh = CreateObject("WScript.Shell")
Set fso = CreateObject("Scripting.FileSystemObject")
Set wmi = GetObject("winmgmts:\\.\root\cimv2")
pasta = fso.GetParentFolderName(WScript.ScriptFullName)
sh.CurrentDirectory = pasta
If Not fso.FolderExists(pasta & "\logs") Then fso.CreateFolder(pasta & "\logs")

' Na inicialização do Windows, espera um pouco a rede e o OneDrive.
atraso = 0
If WScript.Arguments.Count > 0 Then atraso = CLng(WScript.Arguments(0))
If atraso > 0 Then WScript.Sleep atraso * 1000

Function Rodando(exe)
    Rodando = (wmi.ExecQuery("SELECT * FROM Win32_Process WHERE Name='" & exe & "'").Count > 0)
End Function

If Not Rodando("expenseowl.exe") Then
    sh.Run "cmd /c expenseowl.exe -port 8080 >> logs\expenseowl.log 2>&1", 0, False
    WScript.Sleep 3000
End If

If fso.FileExists(pasta & "\bot.env") And Not Rodando("telegrambot.exe") Then
    sh.Run "cmd /c telegrambot.exe >> logs\telegrambot.log 2>&1", 0, False
End If
