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

1. Crie uma pasta dentro do OneDrive, por exemplo `C:\Users\<você>\OneDrive\ControleGastos`.
2. Coloque nela os dois `.exe`, o `bot.env.exemplo` e os scripts da pasta `scripts` (`.bat` e `.vbs`).
3. Dê dois cliques no `iniciar-windows.bat` e abra http://localhost:8080.

Estrutura da pasta depois do primeiro uso:

```
ControleGastos\
├── expenseowl.exe        app (painel, tabela, configurações)
├── telegrambot.exe       bot de Telegram
├── iniciar-windows.bat   abre os dois e o navegador
├── instalar-inicializacao.bat, remover-inicializacao.bat, parar.bat, iniciar-oculto.vbs
├── liberar-celular.bat, bloquear-celular.bat, tailscale-ativar.bat
├── bot.env.exemplo       modelo de configuração do bot
├── bot.env               sua configuração (token), criada por você
├── data\                 seus lançamentos (criada sozinha na primeira vez)
└── logs\                 registros do app e do bot
```

#### Usando o OneDrive

Com a pasta no OneDrive, a pasta `data` (seus gastos) fica salva na nuvem automaticamente.
Cuidados:

- Rode o app em **um computador por vez**. Se dois PCs gravarem na mesma pasta ao mesmo
  tempo, o OneDrive cria cópias em conflito (`expenses-wagner-pc.json` etc.).
- Clique com o botão direito na pasta `ControleGastos` e escolha
  **Sempre manter neste dispositivo**, para os arquivos nunca ficarem só na nuvem.
- O `bot.env` (com o token do bot) também vai para a sua nuvem do OneDrive. Ela é privada,
  mas não compartilhe essa pasta com ninguém.
- O código-fonte continua no GitHub. Não coloque um clone do repositório (`.git`) dentro do OneDrive.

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
- No **Painel** e na **Tabela**, os botões **Mês / Semana / Dia** abaixo das setas escolhem o
  período mostrado; as setas andam um mês, uma semana ou um dia. Clicar no título volta para hoje.
  A escolha fica guardada no navegador.
- O valor que você digita é sempre positivo. Marque **É receita (entrada)** para salário, Pix recebido etc.

---

## Usar o painel no celular

O bot do Telegram já funciona de qualquer lugar. Para abrir o **painel** (gráfico, tabela)
no celular, há dois jeitos. Nos dois, o PC precisa estar ligado com o app rodando.

### Em casa, no mesmo Wi-Fi (mais simples)

1. Dê dois cliques em `liberar-celular.bat` e aceite o pedido de administrador.
   Ele libera a porta 8080 no Firewall **só para redes privadas** e mostra o endereço,
   algo como `http://192.168.0.15:8080`.
2. Se ele avisar que a rede está como **Pública**, mude para **Privada** em
   Configurações > Rede e Internet > (sua rede) > Perfil de rede.
3. No celular, conectado no mesmo Wi-Fi, abra esse endereço no Chrome.
4. Para ter um ícone: menu ⋮ > **Adicionar à tela inicial**. Nesse modo (sem HTTPS) ele abre
   como atalho do navegador, não como app instalado.

Atenção: o app não tem senha. Qualquer aparelho no seu Wi-Fi que souber o endereço consegue
abrir o painel. Em casa, com Wi-Fi com senha, costuma ser aceitável. Para desfazer:
`bloquear-celular.bat`. Se o IP do PC mudar, rode o `liberar-celular.bat` de novo para ver o novo.

### De qualquer lugar, com Tailscale (recomendado)

O [Tailscale](https://tailscale.com) cria uma rede privada só entre os **seus** aparelhos.
O painel não fica aberto na internet: só quem está logado na sua conta Tailscale acessa.
O plano gratuito pessoal atende.

1. No PC: instale em https://tailscale.com/download/windows e entre com uma conta
   (Google, Microsoft etc.).
2. No celular: instale o app **Tailscale** (Play Store) e entre com a **mesma conta**.
3. No PC, dê dois cliques em `tailscale-ativar.bat`. Na primeira vez pode abrir uma página
   pedindo para habilitar certificados HTTPS: aceite e rode o arquivo de novo.
4. Ele mostra um endereço `https://<nome-do-pc>.<sua-rede>.ts.net`. Abra no Chrome do celular
   (com o Tailscale ligado no celular).
5. Como é HTTPS, o Chrome oferece **Instalar app** (menu ⋮ > Instalar app / Adicionar à tela
   inicial): o painel abre em tela cheia, como um aplicativo.

Para desligar: `tailscale serve off` no PC. Com o Tailscale você não precisa do
`liberar-celular.bat` (pode usar o `bloquear-celular.bat`).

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

### Iniciar junto com o Windows

Dê dois cliques em `instalar-inicializacao.bat` uma vez. Ele cria um atalho na pasta de
inicialização do Windows e já liga o app e o bot. A partir daí, toda vez que o Windows
iniciar, os dois sobem sozinhos, **sem abrir janelas** (cerca de 20 segundos depois do login,
para dar tempo de a rede e o OneDrive ficarem prontos).

| Arquivo | Para que serve |
|---|---|
| `iniciar-windows.bat` | liga o app e o bot (se ainda não estiverem rodando) e abre o painel |
| `instalar-inicializacao.bat` | ativa o início automático com o Windows |
| `remover-inicializacao.bat` | desativa o início automático (não apaga dados) |
| `parar.bat` | desliga o app e o bot |
| `iniciar-oculto.vbs` | usado pelos outros; liga tudo sem janelas |

Como não há janelas, os registros (e erros) ficam em `logs\expenseowl.log` e
`logs\telegrambot.log`. Se o bot não responder, olhe primeiro esses arquivos.

**Não abra o `telegrambot.exe` direto** quando o início automático estiver ligado: o bot
já está rodando escondido. Se você abrir, a nova janela avisa que já existe uma cópia e
fecha sozinha (o Telegram não aceita duas cópias do mesmo bot ao mesmo tempo). Para
reiniciar o bot, use `parar.bat` e depois `iniciar-windows.bat`.

**E se o PC estiver desligado?** O Telegram guarda as mensagens enviadas ao bot por até
24 horas. Quando o PC ligar, o bot recebe e responde todas elas, pedindo a confirmação
normalmente. Mensagens com mais de 24 horas se perdem.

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
- `/resumo semana`: esta semana, de segunda a domingo (`/resumo semana passada` também funciona)
- `/resumo hoje` ou `/resumo ontem`: só um dia
- `/resumo anterior`: mês passado
- `/resumo 10/2026`: um mês específico
- `/ultimos`: os 10 lançamentos mais recentes
- `/categorias`: lista as categorias
- `/ajuda`: explicação rápida

Para editar ou excluir lançamentos, use a página **Tabela** do app.

### Áudio

Grave uma **mensagem de voz** no Telegram falando o gasto, por exemplo:
"gastei trinta e cinco reais no almoço", "mercado cento e oitenta e sete e noventa ontem"
ou "recebi quinhentos de freela". O bot mostra o que ouviu ("🎤 Ouvi: ..."), o que
entendeu, e só grava no **Salvar**. Lançamentos por áudio ganham as etiquetas `telegram` e `audio`.

- Um gasto por áudio, até 2 minutos.
- A transcrição sempre usa a OpenAI (`OPENAI_API_KEY`, modelo `gpt-transcribe`), mesmo com
  `IA_PROVEDOR=claude`, porque o Claude não transcreve áudio. A interpretação da frase usa
  o provedor de `IA_PROVEDOR`.
- Custo: frações de centavo por áudio curto.

### Foto ou print de comprovante (IA)

Mande uma **foto** ou **print** de cupom fiscal, NFC-e, comprovante de Pix ou cartão,
boleto pago ou fatura. A IA lê o valor total, a data e o estabelecimento e sugere a
categoria. Como no texto, o bot mostra o que leu (com "lido da foto") e só grava no **Salvar**.
Se quiser, escreva uma legenda na foto com uma dica (ex.: "jantar de aniversário").
Os lançamentos por foto ganham as etiquetas `telegram` e `foto`.
Quando a data lida no comprovante não é a de hoje, o bot avisa em destaque
("⚠️ não é hoje") e oferece o botão **Usar a data de hoje**.

Para ligar, acrescente no `bot.env` e reinicie o bot (`parar.bat` e depois `iniciar-windows.bat`):

```
IA_PROVEDOR=openai
OPENAI_API_KEY=sk-...
OPENAI_MODELO=gpt-6-luna
```

Como conseguir a chave da OpenAI:

1. Entre em https://platform.openai.com com a sua conta (a mesma do ChatGPT serve).
2. Em **Settings > Billing**, adicione crédito. **A API é cobrada à parte da assinatura do
   ChatGPT Plus**; o Plus não dá crédito de API. Cada foto custa frações de centavo de dólar.
   Dá para definir um limite mensal de gasto em **Limits**.
3. Em **API keys**, clique em **Create new secret key**, copie a chave (começa com `sk-`) e
   cole em `OPENAI_API_KEY`. Ela só aparece uma vez.

Para testar o **Claude** depois, troque para:

```
IA_PROVEDOR=claude
ANTHROPIC_API_KEY=sk-ant-...
CLAUDE_MODELO=claude-haiku-5-5
```

(chave em https://console.anthropic.com/settings/keys). As duas chaves podem ficar no
`bot.env` ao mesmo tempo; vale a que estiver em `IA_PROVEDOR`. Deixe `IA_PROVEDOR` vazio
para desligar a leitura de fotos.

A imagem é enviada para o provedor escolhido para ser lida. Não mande fotos com dados
que você não queira compartilhar com ele.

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
