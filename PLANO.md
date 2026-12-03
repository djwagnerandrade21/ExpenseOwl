# Plano do projeto: controle de gastos pessoal

App de controle de gastos em português e em reais, baseado no
[ExpenseOwl](https://github.com/tanq16/ExpenseOwl) (Go + HTML/JS, licença MIT),
com lançamento de gastos por um bot de Telegram.

## Decisões tomadas

- **Base:** fork do ExpenseOwl na conta `djwagnerandrade21`, traduzido para PT-BR.
  Moeda padrão: real (R$ 1.234,56). Categorias padrão em português.
- **Entrada de gastos:** bot de Telegram. Sempre mostra o que entendeu e só grava
  depois da confirmação (botão **Salvar**).
- **Resumo:** comando `/resumo` com totais por categoria, gastos, receitas e saldo.
- **Onde roda:** por enquanto só localmente, no computador (Windows), na pasta `OneDrive\ControleGastos`, para os dados ficarem salvos na nuvem.
  O bot de Telegram funciona mesmo assim, porque é ele quem busca as mensagens
  no Telegram (não precisa abrir porta nem publicar nada).
- **Se publicar na internet depois:** o ExpenseOwl não tem login, então é
  obrigatório colocar autenticação na frente (ex.: Authelia, ou Cloudflare Tunnel
  com Cloudflare Access).

## Etapas

| # | Etapa | Situação |
|---|-------|----------|
| 1 | Fork + tradução PT-BR + reais | feito |
| 2 | Bot de Telegram: texto livre, confirmação, `/resumo`, `/ultimos`, `/categorias` | feito |
| 3 | Foto/print de comprovante lido por IA (Pix, cupom, fatura) | feito: OpenAI agora (`IA_PROVEDOR=openai`), Claude depois (`IA_PROVEDOR=claude`) |
| 4 | Leitura do QR Code da NFC-e (Sefaz) para pegar valor/estabelecimento/itens | adiado |
| 5 | Iniciar junto com o Windows, sem janelas | feito |
| 5b | Lançar gasto por mensagem de áudio (transcrição OpenAI + IA) | feito |
| 5c | Painel no celular no Wi-Fi de casa (firewall só em rede privada) | feito |
| 5d | Painel no celular fora de casa (Tailscale com HTTPS, instalável como app) | adiado |
| 6 | Melhorias de uso: desfazer último lançamento, editar pelo bot, lembrete diário | ideias |
| 7 | Publicar na internet com autenticação | só se/quando quiser |

## Etapa 3 (foto com IA)

- O bot recebe a foto, manda para um modelo com visão, que devolve JSON com
  valor, data, estabelecimento e categoria sugerida.
- Mesma confirmação do texto: o bot mostra o que leu e só grava no **Salvar**.
- Custo estimado: frações de centavo por imagem.
- Decisão: começar com a OpenAI (gpt-6-luna) e depois comparar com o Claude. O provedor
  é trocado só no `bot.env`, sem mexer no código.

## Ideias para a etapa 4 (NFC-e)

- O QR Code da NFC-e tem a URL de consulta da Sefaz do estado, com a chave de 44 dígitos.
- O bot decodifica o QR da foto, consulta a página da Sefaz e extrai valor total,
  data, CNPJ/nome do emitente (e, se der, os itens).
- Cada estado tem um layout de página diferente; começar pelo seu estado.

## Como testar

Veja o [LEIAME.md](LEIAME.md).
