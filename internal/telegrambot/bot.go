package telegrambot

import (
	"fmt"
	"html"
	"log"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Settings struct {
	TelegramToken string
	OwlURL        string
	AllowedIDs    map[int64]bool
	Location      *time.Location
	Reader        ReceiptReader // nil = leitura de fotos desligada
	Transcriber   Transcriber   // nil = áudio desligado
}

type Bot struct {
	tg      *TelegramClient
	owl     *OwlClient
	cfg     Settings
	mu      sync.Mutex
	pending map[string]*Draft
	nextID  int
}

func New(cfg Settings) *Bot {
	return &Bot{
		tg:      NewTelegramClient(cfg.TelegramToken),
		owl:     NewOwlClient(cfg.OwlURL),
		cfg:     cfg,
		pending: map[string]*Draft{},
	}
}

func (b *Bot) Run() error {
	me, err := b.tg.GetMe()
	if err != nil {
		return fmt.Errorf("token do Telegram inválido ou sem internet: %w", err)
	}
	log.Printf("Bot @%s conectado. ExpenseOwl em %s", me.Username, b.cfg.OwlURL)
	if b.cfg.Reader != nil {
		log.Printf("Leitura de fotos ligada: %s", b.cfg.Reader.Name())
	} else {
		log.Printf("Leitura de fotos desligada (IA_PROVEDOR vazio)")
	}
	if b.cfg.Transcriber != nil && b.cfg.Reader != nil {
		log.Printf("Áudio ligado: transcrição por %s", b.cfg.Transcriber.Name())
	} else {
		log.Printf("Áudio desligado (precisa de IA_PROVEDOR e OPENAI_API_KEY)")
	}
	if len(b.cfg.AllowedIDs) == 0 {
		log.Printf("ATENÇÃO: TELEGRAM_ALLOWED_IDS está vazio. O bot vai só responder o seu ID; nada será gravado até você configurar.")
	}
	var offset int64
	for {
		ups, err := b.tg.GetUpdates(offset)
		if err != nil {
			if strings.Contains(err.Error(), "Conflict") {
				log.Printf("outra cópia deste bot está buscando mensagens (em outro computador ou outra pasta). Deixe só uma rodando. Tentando de novo em 5s")
			} else {
				log.Printf("erro ao buscar mensagens: %v (tentando de novo em 5s)", err)
			}
			time.Sleep(5 * time.Second)
			continue
		}
		for _, u := range ups {
			offset = u.UpdateID + 1
			b.handle(u)
		}
	}
}

func (b *Bot) allowed(userID int64) bool {
	return b.cfg.AllowedIDs[userID]
}

func (b *Bot) handle(u Update) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("erro inesperado: %v", r)
		}
	}()
	if u.CallbackQuery != nil {
		b.handleCallback(u.CallbackQuery)
		return
	}
	m := u.Message
	if m == nil || m.From == nil {
		return
	}
	isImage := len(m.Photo) > 0 || (m.Document != nil && strings.HasPrefix(m.Document.MimeType, "image/"))
	isAudio := m.Voice != nil || m.Audio != nil
	if m.Text == "" && !isImage && !isAudio {
		if m.Document != nil {
			b.send(m.Chat.ID, "Por enquanto só leio imagens (foto ou print). PDF ainda não.", nil)
		}
		return
	}
	if !b.allowed(m.From.ID) {
		b.send(m.Chat.ID, fmt.Sprintf("Este bot é privado. Seu ID do Telegram é <code>%d</code>.\nPara liberar, coloque esse número em TELEGRAM_ALLOWED_IDS no arquivo bot.env e reinicie o bot.", m.From.ID), nil)
		log.Printf("mensagem recusada de ID %d (não autorizado)", m.From.ID)
		return
	}
	if isImage {
		b.handleImage(m)
		return
	}
	if isAudio {
		b.handleAudio(m)
		return
	}
	text := strings.TrimSpace(m.Text)
	if strings.HasPrefix(text, "/") {
		cmd, arg, _ := strings.Cut(text, " ")
		cmd, _, _ = strings.Cut(cmd, "@")
		b.handleCommand(m.Chat.ID, strings.ToLower(cmd), strings.TrimSpace(arg))
		return
	}
	b.handleExpenseText(m.Chat.ID, text)
}

func (b *Bot) send(chatID int64, text string, kb *InlineKeyboard) {
	if _, err := b.tg.SendMessage(chatID, text, kb); err != nil {
		log.Printf("erro ao enviar mensagem: %v", err)
	}
}

const helpText = `<b>Como lançar um gasto</b>
Mande uma mensagem com descrição, valor e (se quiser) a categoria:
• <code>almoço 35 alimentação</code>
• <code>uber 22,50</code> (a categoria é sugerida)
• <code>mercado 187,90 ontem</code>
• <code>farmácia 40 15/11</code>
• <code>+3000 salário</code> ou <code>recebi 500 freela</code> (receita)

Ou mande um <b>áudio</b> falando o gasto, ex.: "gastei trinta e cinco reais no almoço".
Ou mande uma <b>foto ou print</b> do comprovante (cupom, Pix, cartão, fatura): a IA lê o valor, a data e o estabelecimento. Dá para escrever uma legenda com uma dica, ex.: "jantar com a família".

Eu mostro o que entendi e só gravo depois que você tocar em <b>Salvar</b>.

<b>Comandos</b>
/resumo – totais do mês atual por categoria
/resumo semana – esta semana (segunda a domingo)
/resumo hoje – só hoje (ou /resumo ontem)
/resumo anterior – mês passado
/resumo 10/2026 – um mês específico
/ultimos – os últimos 10 lançamentos
/categorias – lista as categorias
/ajuda – esta mensagem`

func (b *Bot) handleCommand(chatID int64, cmd, arg string) {
	switch cmd {
	case "/start", "/ajuda", "/help":
		b.send(chatID, helpText, nil)
	case "/categorias":
		cfg, err := b.owl.Config()
		if err != nil {
			b.send(chatID, "⚠️ "+html.EscapeString(err.Error()), nil)
			return
		}
		b.send(chatID, "<b>Categorias:</b>\n• "+html.EscapeString(strings.Join(cfg.Categories, "\n• "))+"\n\nPara mudar, use a página Configurações do app.", nil)
	case "/resumo":
		b.send(chatID, b.summary(arg), nil)
	case "/ultimos", "/últimos":
		b.send(chatID, b.latest(10), nil)
	default:
		b.send(chatID, "Não conheço esse comando. Mande /ajuda.", nil)
	}
}

func (b *Bot) newPending(d *Draft) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextID++
	id := strconv.Itoa(b.nextID)
	b.pending[id] = d
	return id
}

func (b *Bot) getPending(id string) *Draft {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.pending[id]
}

func (b *Bot) dropPending(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pending, id)
}

func (b *Bot) handleExpenseText(chatID int64, text string) {
	cfg, err := b.owl.Config()
	if err != nil {
		b.send(chatID, "⚠️ "+html.EscapeString(err.Error()), nil)
		return
	}
	d, err := ParseText(text, cfg.Categories, time.Now().In(b.cfg.Location))
	if err != nil {
		b.send(chatID, "Não entendi: "+html.EscapeString(err.Error())+".\nExemplo: <code>almoço 35 alimentação</code>. Mande /ajuda para ver mais.", nil)
		return
	}
	id := b.newPending(&d)
	if d.Category == "" {
		b.send(chatID, draftText(&d)+"\n\nEm qual categoria?", categoryKeyboard(id, cfg.Categories))
		return
	}
	b.send(chatID, draftText(&d)+"\n\nPosso salvar?", confirmKeyboard(id, &d))
}

func draftText(d *Draft) string {
	tipo := "💸 Gasto"
	if d.IsIncome {
		tipo = "💰 Receita"
	}
	cat := d.Category
	if cat == "" {
		cat = "(escolher)"
	}
	switch d.Source {
	case "foto":
		tipo += " (lido da foto)"
	case "audio":
		tipo += " (do áudio)"
	}
	data := d.Date.Format("02/01/2006")
	if dias := daysBeforeToday(d.Date); dias != 0 {
		quando := fmt.Sprintf("há %d dias", dias)
		switch {
		case dias == 1:
			quando = "ontem"
		case dias < 0:
			quando = "no futuro"
		}
		data = fmt.Sprintf("<b>%s</b> ⚠️ não é hoje (%s)", data, quando)
	}
	s := fmt.Sprintf("%s\n<b>%s</b>\nValor: <b>%s</b>\nCategoria: %s\nData: %s",
		tipo, html.EscapeString(d.Name), FormatBRL(d.Amount), html.EscapeString(cat), data)
	if d.Note != "" {
		s += "\n⚠️ " + html.EscapeString(d.Note)
	}
	return s
}

// daysBeforeToday: 0 = hoje, 1 = ontem, negativo = futuro (no fuso da própria data).
func daysBeforeToday(t time.Time) int {
	now := time.Now().In(t.Location())
	a := time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, time.UTC)
	b := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}

func confirmKeyboard(id string, d *Draft) *InlineKeyboard {
	kb := &InlineKeyboard{InlineKeyboard: [][]InlineButton{
		{{Text: "✅ Salvar", CallbackData: "ok:" + id}},
		{{Text: "🏷️ Trocar categoria", CallbackData: "chg:" + id}, {Text: "🔁 Gasto/Receita", CallbackData: "inv:" + id}},
	}}
	if d != nil && daysBeforeToday(d.Date) != 0 {
		kb.InlineKeyboard = append(kb.InlineKeyboard, []InlineButton{{Text: "📅 Usar a data de hoje", CallbackData: "hoje:" + id}})
	}
	kb.InlineKeyboard = append(kb.InlineKeyboard, []InlineButton{{Text: "❌ Cancelar", CallbackData: "x:" + id}})
	return kb
}

func categoryKeyboard(id string, categories []string) *InlineKeyboard {
	kb := &InlineKeyboard{}
	var row []InlineButton
	for i, c := range categories {
		row = append(row, InlineButton{Text: c, CallbackData: fmt.Sprintf("cat:%s:%d", id, i)})
		if len(row) == 3 {
			kb.InlineKeyboard = append(kb.InlineKeyboard, row)
			row = nil
		}
	}
	if len(row) > 0 {
		kb.InlineKeyboard = append(kb.InlineKeyboard, row)
	}
	kb.InlineKeyboard = append(kb.InlineKeyboard, []InlineButton{{Text: "❌ Cancelar", CallbackData: "x:" + id}})
	return kb
}

func (b *Bot) handleCallback(q *CallbackQuery) {
	if !b.allowed(q.From.ID) || q.Message == nil {
		b.tg.AnswerCallback(q.ID, "Não autorizado")
		return
	}
	chatID, msgID := q.Message.Chat.ID, q.Message.MessageID
	parts := strings.Split(q.Data, ":")
	if len(parts) < 2 {
		b.tg.AnswerCallback(q.ID, "")
		return
	}
	action, id := parts[0], parts[1]
	d := b.getPending(id)
	if d == nil {
		b.tg.AnswerCallback(q.ID, "Esse lançamento expirou. Mande de novo.")
		b.tg.EditMessage(chatID, msgID, "⌛ Lançamento expirado (o bot foi reiniciado ou já foi tratado).", nil)
		return
	}
	switch action {
	case "x":
		b.dropPending(id)
		b.tg.AnswerCallback(q.ID, "Cancelado")
		b.tg.EditMessage(chatID, msgID, "❌ Cancelado. Nada foi gravado.", nil)
	case "hoje":
		now := time.Now().In(b.cfg.Location)
		d.Date = now
		b.tg.AnswerCallback(q.ID, "Data trocada para hoje")
		b.tg.EditMessage(chatID, msgID, draftText(d)+"\n\nPosso salvar?", confirmKeyboard(id, d))
	case "inv":
		d.IsIncome = !d.IsIncome
		b.tg.AnswerCallback(q.ID, "")
		b.tg.EditMessage(chatID, msgID, draftText(d)+"\n\nPosso salvar?", confirmKeyboard(id, d))
	case "chg":
		cfg, err := b.owl.Config()
		if err != nil {
			b.tg.AnswerCallback(q.ID, "ExpenseOwl fora do ar")
			return
		}
		b.tg.AnswerCallback(q.ID, "")
		b.tg.EditMessage(chatID, msgID, draftText(d)+"\n\nEm qual categoria?", categoryKeyboard(id, cfg.Categories))
	case "cat":
		cfg, err := b.owl.Config()
		if err != nil || len(parts) < 3 {
			b.tg.AnswerCallback(q.ID, "ExpenseOwl fora do ar")
			return
		}
		i, err := strconv.Atoi(parts[2])
		if err != nil || i < 0 || i >= len(cfg.Categories) {
			b.tg.AnswerCallback(q.ID, "Categoria inválida")
			return
		}
		d.Category = cfg.Categories[i]
		if Normalize(d.Category) == "receita" {
			d.IsIncome = true
		}
		b.tg.AnswerCallback(q.ID, "")
		b.tg.EditMessage(chatID, msgID, draftText(d)+"\n\nPosso salvar?", confirmKeyboard(id, d))
	case "ok":
		if d.Category == "" {
			b.tg.AnswerCallback(q.ID, "Escolha a categoria antes")
			return
		}
		amount := -d.Amount // ExpenseOwl: gasto é negativo, receita é positiva
		if d.IsIncome {
			amount = d.Amount
		}
		err := b.owl.AddExpense(OwlExpense{
			Name: d.Name, Category: d.Category, Amount: amount, Date: d.Date.UTC(),
			Tags: tagsFor(d),
		})
		if err != nil {
			b.tg.AnswerCallback(q.ID, "Erro ao salvar")
			b.tg.EditMessage(chatID, msgID, draftText(d)+"\n\n⚠️ Não salvei: "+html.EscapeString(err.Error()), confirmKeyboard(id, d))
			return
		}
		b.dropPending(id)
		b.tg.AnswerCallback(q.ID, "Salvo!")
		b.tg.EditMessage(chatID, msgID, draftText(d)+"\n\n✅ <b>Salvo.</b>", nil)
	default:
		b.tg.AnswerCallback(q.ID, "")
	}
}

// periodBounds devolve o período do "mês" respeitando o dia de início configurado no app.
func periodBounds(ref time.Time, startDay int, loc *time.Location) (time.Time, time.Time) {
	if startDay < 1 || startDay > 28 {
		startDay = 1
	}
	y, m, d := ref.Date()
	start := time.Date(y, m, startDay, 0, 0, 0, 0, loc)
	if d < startDay {
		start = start.AddDate(0, -1, 0)
	}
	return start, start.AddDate(0, 1, 0)
}

var mesesPT = []string{"", "janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}

func (b *Bot) summary(arg string) string {
	cfg, err := b.owl.Config()
	if err != nil {
		return "⚠️ " + html.EscapeString(err.Error())
	}
	list, err := b.owl.Expenses()
	if err != nil {
		return "⚠️ " + html.EscapeString(err.Error())
	}
	loc := b.cfg.Location
	ref := time.Now().In(loc)
	arg = Normalize(arg)
	var start, end time.Time
	titulo := ""
	today := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, loc)
	switch {
	case arg == "hoje" || arg == "dia":
		start, end = today, today.AddDate(0, 0, 1)
		titulo = "hoje (" + start.Format("02/01") + ")"
	case arg == "ontem":
		start, end = today.AddDate(0, 0, -1), today
		titulo = "ontem (" + start.Format("02/01") + ")"
	case arg == "semana" || arg == "semana anterior" || arg == "semana passada":
		start = today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7)) // segunda-feira
		if arg != "semana" {
			start = start.AddDate(0, 0, -7)
		}
		end = start.AddDate(0, 0, 7)
		titulo = fmt.Sprintf("%s a %s", start.Format("02/01"), end.AddDate(0, 0, -1).Format("02/01/2006"))
	case arg == "" || arg == "mes" || arg == "atual":
	case arg == "anterior" || arg == "passado" || arg == "mes anterior" || arg == "mes passado":
		ref = time.Date(ref.Year(), ref.Month()-1, min(ref.Day(), 28), 12, 0, 0, 0, loc)
	default:
		var mm, yy int
		if _, err := fmt.Sscanf(arg, "%d/%d", &mm, &yy); err != nil || mm < 1 || mm > 12 {
			return "Formatos: /resumo (mês), /resumo semana, /resumo hoje, /resumo ontem, /resumo anterior, /resumo 10/2026"
		}
		if yy < 100 {
			yy += 2000
		}
		ref = time.Date(yy, time.Month(mm), 15, 12, 0, 0, 0, loc)
		if cfg.StartDate > 15 {
			ref = ref.AddDate(0, 0, cfg.StartDate-15)
		}
	}
	if titulo == "" {
		start, end = periodBounds(ref, cfg.StartDate, loc)
	}

	totals := map[string]float64{}
	var gastos, receitas float64
	count := 0
	for _, e := range list {
		t := e.Date.In(loc)
		if t.Before(start) || !t.Before(end) {
			continue
		}
		count++
		if e.Amount < 0 {
			totals[e.Category] += -e.Amount
			gastos += -e.Amount
		} else {
			receitas += e.Amount
		}
	}
	if titulo == "" { // mês
		titulo = fmt.Sprintf("%s de %d", mesesPT[start.Month()], start.Year())
		if cfg.StartDate > 1 {
			titulo = fmt.Sprintf("%s a %s", start.Format("02/01"), end.AddDate(0, 0, -1).Format("02/01/2006"))
		}
	}
	if count == 0 {
		return fmt.Sprintf("📊 <b>Resumo de %s</b>\nNenhum lançamento nesse período.", titulo)
	}
	type kv struct {
		k string
		v float64
	}
	var cats []kv
	for k, v := range totals {
		cats = append(cats, kv{k, v})
	}
	sort.Slice(cats, func(i, j int) bool { return cats[i].v > cats[j].v })
	var sb strings.Builder
	fmt.Fprintf(&sb, "📊 <b>Resumo de %s</b>\n\n", titulo)
	if len(cats) > 0 {
		sb.WriteString("<b>Gastos por categoria</b>\n")
		for _, c := range cats {
			pct := c.v / gastos * 100
			fmt.Fprintf(&sb, "• %s: %s (%.0f%%)\n", html.EscapeString(c.k), FormatBRL(c.v), pct)
		}
		sb.WriteString("\n")
	}
	fmt.Fprintf(&sb, "💸 Gastos: <b>%s</b>\n", FormatBRL(gastos))
	fmt.Fprintf(&sb, "💰 Receitas: <b>%s</b>\n", FormatBRL(receitas))
	saldo := receitas - gastos
	icon := "🟢"
	if saldo < 0 {
		icon = "🔴"
	}
	fmt.Fprintf(&sb, "%s Saldo: <b>%s</b>\n", icon, FormatBRL(saldo))
	fmt.Fprintf(&sb, "\n%d lançamentos", count)
	return sb.String()
}

func (b *Bot) latest(n int) string {
	list, err := b.owl.Expenses()
	if err != nil {
		return "⚠️ " + html.EscapeString(err.Error())
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Date.After(list[j].Date) })
	if len(list) == 0 {
		return "Nenhum lançamento ainda."
	}
	if len(list) > n {
		list = list[:n]
	}
	var sb strings.Builder
	sb.WriteString("🧾 <b>Últimos lançamentos</b>\n")
	for _, e := range list {
		fmt.Fprintf(&sb, "• %s  %s  <i>%s</i>  %s\n", e.Date.In(b.cfg.Location).Format("02/01"),
			html.EscapeString(e.Name), html.EscapeString(e.Category), FormatBRL(e.Amount))
	}
	sb.WriteString("\nPara editar ou excluir, use a página Tabela do app.")
	return sb.String()
}

func tagsFor(d *Draft) []string {
	if d.Source == "foto" || d.Source == "audio" {
		return []string{"telegram", d.Source}
	}
	return []string{"telegram"}
}

func (b *Bot) handleImage(m *Message) {
	chatID := m.Chat.ID
	if b.cfg.Reader == nil {
		b.send(chatID, "A leitura de fotos está desligada. Para ligar, preencha IA_PROVEDOR e a chave de API no bot.env e reinicie o bot.", nil)
		return
	}
	fileID, mime := "", "image/jpeg"
	if len(m.Photo) > 0 {
		fileID = m.Photo[len(m.Photo)-1].FileID // a última é a maior resolução
	} else {
		fileID, mime = m.Document.FileID, m.Document.MimeType
		if m.Document.FileSize > 20<<20 {
			b.send(chatID, "Imagem grande demais (limite de 20 MB do Telegram).", nil)
			return
		}
	}
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		b.send(chatID, "Formato de imagem não suportado ("+html.EscapeString(mime)+"). Mande como foto normal.", nil)
		return
	}
	cfg, err := b.owl.Config()
	if err != nil {
		b.send(chatID, "⚠️ "+html.EscapeString(err.Error()), nil)
		return
	}
	b.tg.SendChatAction(chatID, "typing")
	img, err := b.tg.DownloadFile(fileID)
	if err != nil {
		b.send(chatID, "⚠️ "+html.EscapeString(err.Error()), nil)
		return
	}
	now := time.Now().In(b.cfg.Location)
	start := time.Now()
	r, err := b.cfg.Reader.Read(img, mime, cfg.Categories, m.Caption, now)
	if err != nil {
		log.Printf("erro na leitura da foto: %v", err)
		b.send(chatID, "⚠️ Não consegui ler a foto: "+html.EscapeString(err.Error()), nil)
		return
	}
	log.Printf("foto lida por %s em %s", b.cfg.Reader.Name(), time.Since(start).Round(time.Millisecond))
	d, err := ReceiptToDraft(r, cfg.Categories, now)
	if err != nil {
		b.send(chatID, "🤔 "+err.Error()+".", nil) // mensagens já seguras/HTML controlado
		return
	}
	id := b.newPending(&d)
	if d.Category == "" {
		b.send(chatID, draftText(&d)+"\n\nEm qual categoria?", categoryKeyboard(id, cfg.Categories))
		return
	}
	b.send(chatID, draftText(&d)+"\n\nConfira e salve:", confirmKeyboard(id, &d))
}

const maxAudioSeconds = 120

func (b *Bot) handleAudio(m *Message) {
	chatID := m.Chat.ID
	if b.cfg.Transcriber == nil || b.cfg.Reader == nil {
		b.send(chatID, "O áudio está desligado. Ele precisa de IA_PROVEDOR e de OPENAI_API_KEY no bot.env (a transcrição usa a OpenAI). Depois reinicie o bot.", nil)
		return
	}
	media := m.Voice
	filename := "audio.ogg"
	if media == nil {
		media = m.Audio
		if media.FileName != "" {
			filename = media.FileName
		} else if strings.Contains(media.MimeType, "mpeg") {
			filename = "audio.mp3"
		} else if strings.Contains(media.MimeType, "mp4") || strings.Contains(media.MimeType, "m4a") {
			filename = "audio.m4a"
		}
	}
	if media.Duration > maxAudioSeconds {
		b.send(chatID, fmt.Sprintf("Áudio longo demais (%ds). Mande até %d segundos, um gasto por áudio.", media.Duration, maxAudioSeconds), nil)
		return
	}
	if media.FileSize > 20<<20 {
		b.send(chatID, "Áudio grande demais (limite de 20 MB do Telegram).", nil)
		return
	}
	cfg, err := b.owl.Config()
	if err != nil {
		b.send(chatID, "⚠️ "+html.EscapeString(err.Error()), nil)
		return
	}
	b.tg.SendChatAction(chatID, "typing")
	audio, err := b.tg.DownloadFile(media.FileID)
	if err != nil {
		b.send(chatID, "⚠️ "+html.EscapeString(err.Error()), nil)
		return
	}
	start := time.Now()
	text, err := b.cfg.Transcriber.Transcribe(audio, filename)
	if err != nil {
		log.Printf("erro na transcrição: %v", err)
		b.send(chatID, "⚠️ Não consegui transcrever o áudio: "+html.EscapeString(err.Error()), nil)
		return
	}
	if text == "" {
		b.send(chatID, "Não ouvi nada no áudio. Tente de novo, falando mais perto do microfone.", nil)
		return
	}
	now := time.Now().In(b.cfg.Location)
	r, err := b.cfg.Reader.Read(nil, "", cfg.Categories, text, now)
	if err != nil {
		log.Printf("erro ao interpretar o áudio: %v", err)
		b.send(chatID, "🎤 Ouvi: <i>"+html.EscapeString(text)+"</i>\n\n⚠️ Não consegui interpretar: "+html.EscapeString(err.Error()), nil)
		return
	}
	log.Printf("áudio de %ds transcrito e interpretado em %s", media.Duration, time.Since(start).Round(time.Millisecond))
	ouvi := "🎤 Ouvi: <i>" + html.EscapeString(text) + "</i>\n\n"
	d, err := ReceiptToDraft(r, cfg.Categories, now)
	if err != nil {
		b.send(chatID, ouvi+"🤔 "+err.Error()+".\nVocê também pode digitar, ex.: <code>almoço 35</code>.", nil)
		return
	}
	d.Source = "audio"
	id := b.newPending(&d)
	if d.Category == "" {
		b.send(chatID, ouvi+draftText(&d)+"\n\nEm qual categoria?", categoryKeyboard(id, cfg.Categories))
		return
	}
	b.send(chatID, ouvi+draftText(&d)+"\n\nConfira e salve:", confirmKeyboard(id, &d))
}
