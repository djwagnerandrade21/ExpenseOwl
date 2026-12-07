package telegrambot

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// ReceiptReader lê a imagem de um comprovante e devolve os dados extraídos.
// Com img == nil, interpreta só o texto em hint (ex.: a transcrição de um áudio).
type ReceiptReader interface {
	Name() string
	Read(img []byte, mime string, categories []string, hint string, today time.Time) (ReceiptData, error)
}

// spokenPrompt é usado quando não há imagem: o texto é uma fala do usuário.
func spokenPrompt(categories []string, transcript string, today time.Time) string {
	return fmt.Sprintf(`Você interpreta frases faladas por um usuário brasileiro para um app pessoal de controle de gastos.
Hoje é %s. A frase abaixo foi transcrita de um áudio e descreve um gasto ou um recebimento.
Categorias permitidas (use exatamente uma delas): %s.
Regras:
- Converta valores falados em número: "trinta e cinco e noventa" = 35.90; "mil e duzentos" = 1200.
- "ontem", "anteontem", "segunda passada", "dia 15" etc.: calcule a data a partir de hoje (formato AAAA-MM-DD). Sem data dita, use vazio.
- descricao: curta, em português, até 40 caracteres (ex.: "Almoço", "Uber para o trabalho").
- estabelecimento: o lugar ou pessoa, se for dito; senão vazio.
- Salário, Pix recebido, reembolso, "recebi", "ganhei" são "receita"; o resto é "gasto".
- eh_comprovante=true se a frase descreve um gasto ou recebimento com valor; false se não descreve.
- Se a frase tiver mais de um gasto, use só o primeiro e avise em observacao.
- Não invente valores: se não houver valor, use 0 e explique em observacao.
Responda somente com o JSON pedido.

Frase: "%s"`, today.Format("2006-01-02"), strings.Join(categories, ", "), transcript)
}

// ReceiptData é o JSON que pedimos para a IA devolver.
type ReceiptData struct {
	EhComprovante   bool    `json:"eh_comprovante"`
	Valor           float64 `json:"valor"`
	Data            string  `json:"data"` // AAAA-MM-DD ou ""
	Estabelecimento string  `json:"estabelecimento"`
	Descricao       string  `json:"descricao"`
	Categoria       string  `json:"categoria"`
	Tipo            string  `json:"tipo"` // "gasto" ou "receita"
	Observacao      string  `json:"observacao"`
}

var receiptSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"eh_comprovante":  map[string]any{"type": "boolean", "description": "true se a imagem mostra um gasto ou recebimento (cupom fiscal, NFC-e, comprovante de Pix/cartão/boleto, print de app de banco, fatura)"},
		"valor":           map[string]any{"type": "number", "description": "valor TOTAL pago, em reais, positivo. 0 se não achar"},
		"data":            map[string]any{"type": "string", "description": "data da transação no formato AAAA-MM-DD, ou vazio se não aparecer"},
		"estabelecimento": map[string]any{"type": "string", "description": "nome da loja, empresa ou pessoa que recebeu (ou que pagou, se for receita)"},
		"descricao":       map[string]any{"type": "string", "description": "descrição curta em português, até 40 caracteres, ex.: 'Mercado Extra' ou 'Pix para João'"},
		"categoria":       map[string]any{"type": "string", "description": "uma das categorias da lista, exatamente como escrita"},
		"tipo":            map[string]any{"type": "string", "enum": []string{"gasto", "receita"}},
		"observacao":      map[string]any{"type": "string", "description": "dúvidas sobre a leitura (ex.: valor parcialmente ilegível), ou vazio"},
	},
	"required":             []string{"eh_comprovante", "valor", "data", "estabelecimento", "descricao", "categoria", "tipo", "observacao"},
	"additionalProperties": false,
}

func receiptPrompt(categories []string, hint string, today time.Time) string {
	p := fmt.Sprintf(`Você lê comprovantes brasileiros para um app pessoal de controle de gastos.
Hoje é %s. Extraia da imagem o valor total, a data, o estabelecimento e escolha a categoria.
Categorias permitidas (use exatamente uma delas): %s.
Regras:
- Valores brasileiros usam vírgula decimal: "R$ 1.234,56" = 1234.56.
- Use o TOTAL pago (com descontos), não subtotais nem itens.
- Pix ou transferência recebida, salário e reembolso são "receita"; o resto é "gasto".
- Se a imagem não for um comprovante de gasto ou recebimento, devolva eh_comprovante=false.
- Não invente: se não conseguir ler algo, deixe vazio ou 0 e explique em observacao.
Responda somente com o JSON pedido.`, today.Format("2006-01-02"), strings.Join(categories, ", "))
	if hint = strings.TrimSpace(hint); hint != "" {
		p += "\nObservação do usuário sobre esta imagem: " + hint
	}
	return p
}

func parseReceiptJSON(text string) (ReceiptData, error) {
	var r ReceiptData
	orig := text
	text = strings.TrimSpace(text)
	if text == "" {
		log.Printf("IA devolveu resposta vazia")
		return r, fmt.Errorf("a IA devolveu uma resposta vazia. Tente de novo")
	}
	// 1) tenta o texto inteiro; 2) cada objeto {...} balanceado encontrado no texto
	// (tolera ```json ... ```, texto antes/depois e chaves soltas na explicação)
	candidates := append([]string{text}, jsonObjects(text)...)
	for _, c := range candidates {
		var tmp ReceiptData
		if err := json.Unmarshal([]byte(c), &tmp); err == nil {
			return tmp, nil
		}
		// conserta o erro mais comum: decimal com vírgula ("valor": 84,36)
		fixed := brDecimal.ReplaceAllString(c, `$1$2.$3`)
		if err := json.Unmarshal([]byte(fixed), &tmp); err == nil {
			return tmp, nil
		}
	}
	raw := orig
	if len(raw) > 1500 {
		raw = raw[:1500] + "…"
	}
	log.Printf("IA não devolveu JSON válido. Resposta crua: %q", raw)
	return r, fmt.Errorf("a IA não devolveu um JSON válido")
}

var brDecimal = regexp.MustCompile(`("valor"\s*:\s*)(\d+),(\d{1,2})\b`)

// jsonObjects devolve os trechos {...} com chaves balanceadas (ignorando chaves dentro de strings).
func jsonObjects(s string) []string {
	var out []string
	for start := 0; start < len(s); start++ {
		if s[start] != '{' {
			continue
		}
		depth, inStr, esc := 0, false, false
		for i := start; i < len(s); i++ {
			ch := s[i]
			if inStr {
				if esc {
					esc = false
				} else if ch == '\\' {
					esc = true
				} else if ch == '"' {
					inStr = false
				}
				continue
			}
			switch ch {
			case '"':
				inStr = true
			case '{':
				depth++
			case '}':
				depth--
			}
			if depth == 0 {
				out = append(out, s[start:i+1])
				start = i
				break
			}
		}
	}
	return out
}

var aiHTTP = &http.Client{Timeout: 90 * time.Second}

func postJSON(url string, headers map[string]string, payload any) ([]byte, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := aiHTTP.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("sem conexão com a IA")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return raw, resp.StatusCode, err
}

// apiError extrai a mensagem de erro sem vazar a chave.
func apiError(provider string, status int, raw []byte) error {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &e)
	msg := e.Error.Message
	if msg == "" {
		msg = strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200]
		}
	}
	switch status {
	case 401:
		msg = "chave de API inválida ou revogada (" + msg + ")"
	case 429:
		msg = "limite de uso ou falta de crédito na conta da API (" + msg + ")"
	}
	return fmt.Errorf("%s respondeu HTTP %d: %s", provider, status, msg)
}

// ---------------- OpenAI ----------------

type OpenAIReader struct {
	Key, Model, BaseURL string
}

func (o *OpenAIReader) Name() string { return "OpenAI (" + o.Model + ")" }

func (o *OpenAIReader) Read(img []byte, mime string, categories []string, hint string, today time.Time) (ReceiptData, error) {
	base := o.BaseURL
	if base == "" {
		base = "https://api.openai.com"
	}
	content := []any{map[string]any{"type": "text", "text": spokenPrompt(categories, hint, today)}}
	if img != nil {
		dataURL := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(img)
		content = []any{
			map[string]any{"type": "text", "text": receiptPrompt(categories, hint, today)},
			map[string]any{"type": "image_url", "image_url": map[string]any{"url": dataURL, "detail": "high"}},
		}
	}
	payload := map[string]any{
		"model": o.Model,
		"messages": []any{
			map[string]any{"role": "user", "content": content},
		},
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "comprovante", "strict": true, "schema": receiptSchema},
		},
	}
	raw, status, err := postJSON(base+"/v1/chat/completions", map[string]string{"Authorization": "Bearer " + o.Key}, payload)
	if err != nil {
		return ReceiptData{}, err
	}
	if status != 200 {
		return ReceiptData{}, apiError("OpenAI", status, raw)
	}
	var r struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &r); err != nil || len(r.Choices) == 0 {
		return ReceiptData{}, fmt.Errorf("resposta inesperada da OpenAI")
	}
	if r.Choices[0].Message.Refusal != "" {
		return ReceiptData{}, fmt.Errorf("a OpenAI recusou: %s", r.Choices[0].Message.Refusal)
	}
	if r.Choices[0].FinishReason == "length" {
		log.Printf("OpenAI cortou a resposta (limite de tokens)")
	}
	return parseReceiptJSON(r.Choices[0].Message.Content)
}

// ---------------- Claude (Anthropic) ----------------

type ClaudeReader struct {
	Key, Model, BaseURL string
}

func (c *ClaudeReader) Name() string { return "Claude (" + c.Model + ")" }

func (c *ClaudeReader) Read(img []byte, mime string, categories []string, hint string, today time.Time) (ReceiptData, error) {
	base := c.BaseURL
	if base == "" {
		base = "https://api.anthropic.com"
	}
	schema, _ := json.Marshal(receiptSchema)
	var content []any
	if img != nil {
		content = []any{
			map[string]any{"type": "image", "source": map[string]any{
				"type": "base64", "media_type": mime, "data": base64.StdEncoding.EncodeToString(img),
			}},
			map[string]any{"type": "text", "text": receiptPrompt(categories, hint, today) + "\nFormato (JSON Schema): " + string(schema)},
		}
	} else {
		content = []any{map[string]any{"type": "text", "text": spokenPrompt(categories, hint, today) + "\nFormato (JSON Schema): " + string(schema)}}
	}
	// Haiku 5.5 e os modelos novos pensam por padrão, e o raciocínio conta no
	// max_tokens: com 1024 a resposta podia ser cortada antes do JSON. Damos folga,
	// pedimos esforço baixo e forçamos a saída no formato do schema.
	payload := map[string]any{
		"model":      c.Model,
		"max_tokens": 8000,
		"messages":   []any{map[string]any{"role": "user", "content": content}},
		"output_config": map[string]any{
			"effort": "low",
			"format": map[string]any{"type": "json_schema", "schema": receiptSchema},
		},
	}
	raw, status, err := postJSON(base+"/v1/messages", map[string]string{
		"x-api-key":         c.Key,
		"anthropic-version": "2023-06-01",
	}, payload)
	if err != nil {
		return ReceiptData{}, err
	}
	if status != 200 {
		return ReceiptData{}, apiError("Claude", status, raw)
	}
	var r struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return ReceiptData{}, fmt.Errorf("resposta inesperada do Claude")
	}
	switch r.StopReason {
	case "refusal":
		return ReceiptData{}, fmt.Errorf("o Claude se recusou a ler esta imagem")
	case "max_tokens":
		log.Printf("Claude cortou a resposta (max_tokens)")
	}
	var sb strings.Builder
	for _, b := range r.Content {
		if b.Type == "text" {
			sb.WriteString(b.Text)
		}
	}
	return parseReceiptJSON(sb.String())
}

// ReceiptToDraft converte o que a IA leu num rascunho para confirmação.
func ReceiptToDraft(r ReceiptData, categories []string, now time.Time) (Draft, error) {
	if !r.EhComprovante {
		msg := "não encontrei um gasto ou recebimento aí"
		if r.Observacao != "" {
			msg += " (" + html.EscapeString(r.Observacao) + ")"
		}
		return Draft{}, fmt.Errorf("%s", msg)
	}
	if r.Valor <= 0 {
		return Draft{}, fmt.Errorf("não consegui ler o valor. Mande a foto mais nítida ou digite, ex.: <code>mercado 87,90</code>")
	}
	d := Draft{Amount: float64(int64(r.Valor*100+0.5)) / 100, Date: now, IsIncome: strings.EqualFold(r.Tipo, "receita")}
	if t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(r.Data), now.Location()); err == nil {
		// datas absurdas (futuro ou muito antigas) costumam ser erro de leitura
		if !t.After(now.AddDate(0, 0, 1)) && t.After(now.AddDate(-1, 0, 0)) {
			d.Date = time.Date(t.Year(), t.Month(), t.Day(), now.Hour(), now.Minute(), now.Second(), 0, now.Location())
		}
	}
	d.Category = matchCategory(r.Categoria, categories)
	if d.Category != "" && Normalize(d.Category) == "receita" {
		d.IsIncome = true
	}
	d.Name = strings.TrimSpace(r.Descricao)
	if d.Name == "" {
		d.Name = strings.TrimSpace(r.Estabelecimento)
	}
	if d.Name == "" {
		d.Name = "Comprovante"
	}
	if len([]rune(d.Name)) > 60 {
		d.Name = string([]rune(d.Name)[:60])
	}
	d.Note = strings.TrimSpace(r.Observacao)
	d.Source = "foto"
	return d, nil
}
