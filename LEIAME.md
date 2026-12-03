# Controle de Gastos (ExpenseOwl em português + bot de Telegram)

Versão em português do [ExpenseOwl](https://github.com/tanq16/ExpenseOwl) (licença MIT),
com valores em reais e um bot de Telegram para lançar gastos pelo celular.
O plano do projeto está em [PLANO.md](PLANO.md).

São dois programas que rodam no seu computador:

- **expenseowl.exe**: o app com painel, tabela e configurações, em http://localhost:8080
- **telegrambot.exe**: o bot que recebe suas mensagens no Telegram e grava no app

Os dados ficam na pasta `data` (arquivos JSON), ao lado do `expenseowl.exe`.
Faça backup dessa pasta de vez em quando (ou use Configurações > Exportar para CSV).

---

## 1. Rodar o app no Windows

### Opção A: usar os .exe prontos

1. Crie uma pasta, por exemplo `C:\ControleGastos`.
2. Coloque nela: `expenseowl.exe`, `telegrambot.exe`, `bot.env.exemplo` e `iniciar-windows.bat`.
3. Dê dois cliques em `expenseowl.exe` (ou no `iniciar-windows.bat`) e abra http://localhost:8080.

Na primeira vez o Windows pode mostrar "O Windows protegeu o computador" porque o
programa não é assinado: clique em **Mais informações > Executar assim mesmo**.
Se o Firewall perguntar, pode permitir só em **redes privadas**.

### Opção B: compilar você mesmo (precisa do Go)

```powershell
winget install GoLang.Go          # ou baixe em https://go.dev/dl/
git clone https://github.com/djwagnerandrade21/ExpenseOwl.git
cd ExpenseOwl
go build -o expenseowl.exe ./cmd/expenseowl
go build -o telegrambot.exe ./cmd/telegrambot
```

### Primeiro uso do app

- Abra **Configurações** (ícone de engrenagem) e confira as categorias e a moeda (R$).
  As categorias padrão são: Alimentação, Mercado, Transporte, Moradia, Contas, Lazer,
  Saúde, Educação, Compras, Outros e Receita. Pode criar, apagar e reordenar.
- O valor que você digita é sempre positivo. Marque **É receita (entrada)** para salário, Pix recebido etc.

---

## 2. Criar o bot no Telegram (BotFather)

1. No Telegram, procure **@BotFather** (tem o selo azul de verificado) e abra a conversa.
2. Mande `/newbot`.
3. Escolha um nome de exibição, por exemplo `Meus Gastos`.
4. Escolha um usuário que termine em `bot`, por exemplo `wagner_gastos_bot`.
5. O BotFather responde com um **token** parecido com `123456789:AAH...`.
   Guarde com cuidado: quem tiver esse token controla o bot.
6. (Opcional) Mande `/setcommands`, escolha o seu bot e cole:

```
resumo - totais do mês por categoria
ultimos - últimos lançamentos
categorias - lista as categorias
ajuda - como usar
```

## 3. Configurar e ligar o bot

1. Na pasta do app, copie `bot.env.exemplo` para `bot.env` e abra no Bloco de Notas.
2. Cole o token em `TELEGRAM_TOKEN=`.
3. Deixe `TELEGRAM_ALLOWED_IDS=` vazio por enquanto.
4. Com o `expenseowl.exe` rodando, dê dois cliques em `telegrambot.exe`.
5. No Telegram, abra o seu bot e mande qualquer mensagem. Ele responde com o **seu ID**.
6. Coloque esse número em `TELEGRAM_ALLOWED_IDS=`, salve, feche a janela do bot e abra de novo.

Pronto. Só os IDs dessa lista conseguem usar o bot; qualquer outra pessoa que achar o bot é recusada.

Dica: o `iniciar-windows.bat` abre os dois programas e o navegador de uma vez.
Para iniciar junto com o Windows, coloque um atalho dele em `shell:startup`
(Win+R, digite `shell:startup`).

## 4. Usando o bot

Mande uma mensagem com descrição, valor e, se quiser, a categoria:

| Mensagem | O que o bot entende |
|---|---|
| `almoço 35 alimentação` | Almoço, R$ 35,00, Alimentação, hoje |
| `uber 22,50` | Uber, R$ 22,50, categoria sugerida: Transporte |
| `mercado 187,90 ontem` | Mercado, R$ 187,90, data de ontem |
| `farmácia 40 15/11` | Farmácia, R$ 40,00, Saúde, 15/11 |
| `+3000 salário` | receita de R$ 3.000,00 |
| `presente 80` | categoria sugerida: Compras |
| `coisa 10` | não sabe a categoria: mostra botões para você escolher |

O bot sempre mostra o que entendeu, com os botões **Salvar**, **Trocar categoria**,
**Gasto/Receita** e **Cancelar**. Nada é gravado sem você tocar em **Salvar**.
Os lançamentos feitos pelo bot ganham a etiqueta `telegram`.

Comandos:

- `/resumo`: totais do mês atual por categoria, com gastos, receitas e saldo
- `/resumo anterior`: mês passado
- `/resumo 10/2026`: um mês específico
- `/ultimos`: os 10 lançamentos mais recentes
- `/categorias`: lista as categorias
- `/ajuda`: explicação rápida

Para editar ou excluir lançamentos, use a página **Tabela** do app.

---

## Segurança

- O bot **não** precisa de porta aberta nem de publicar nada na internet: ele mesmo
  busca as mensagens no Telegram.
- O app **não tem login**. Enquanto estiver só em `localhost`, tudo bem. Se um dia for
  publicar na internet, coloque autenticação na frente (Authelia, Cloudflare Access etc.).
- Não compartilhe o `bot.env`. Ele já está no `.gitignore` para não ir parar no GitHub.
- Se o token vazar, mande `/revoke` para o BotFather e gere outro.

## Atualizações do projeto original

Este repositório é um fork. Para trazer novidades do original:

```powershell
git remote add original https://github.com/tanq16/ExpenseOwl.git
git fetch original
git merge original/main
```

Pode dar conflito nos textos traduzidos; aí é resolver arquivo por arquivo.
