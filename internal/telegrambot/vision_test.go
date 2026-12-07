package telegrambot

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const leitura = `{"eh_comprovante":true,"valor":187.9,"data":"2026-12-01","estabelecimento":"SUPERMERCADO EXTRA LTDA","descricao":"Mercado Extra","categoria":"mercado","tipo":"gasto","observacao":""}`

func TestOpenAIReader(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer sk-teste" {
			t.Errorf("chamada errada: %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, &got)
		resp, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": leitura}}}})
		w.Write(resp)
	}))
	defer srv.Close()
	o := &OpenAIReader{Key: "sk-teste", Model: "gpt-6-luna", BaseURL: srv.URL}
	r, err := o.Read([]byte("img"), "image/jpeg", cats, "compras do mês", now)
	if err != nil {
		t.Fatal(err)
	}
	if r.Valor != 187.9 || r.Categoria != "mercado" {
		t.Errorf("leitura errada: %+v", r)
	}
	b, _ := json.Marshal(got)
	for _, want := range []string{`"model":"gpt-6-luna"`, `data:image/jpeg;base64,aW1n`, `"json_schema"`, "compras do mês", "Mercado"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("requisição sem %q", want)
		}
	}
}

func TestClaudeReader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" || r.Header.Get("x-api-key") != "sk-ant" || r.Header.Get("anthropic-version") == "" {
			t.Errorf("chamada errada")
		}
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"media_type":"image/png"`) {
			t.Errorf("imagem não enviada: %s", raw)
		}
		if !strings.Contains(string(raw), `"output_config":{"effort":"low","format":{"schema"`) || !strings.Contains(string(raw), `"type":"json_schema"`) {
			t.Errorf("saída estruturada não pedida: %s", raw)
		}
		resp, _ := json.Marshal(map[string]any{"content": []any{map[string]any{"type": "text", "text": "```json\n" + leitura + "\n```"}}})
		w.Write(resp)
	}))
	defer srv.Close()
	c := &ClaudeReader{Key: "sk-ant", Model: "claude-haiku-5-5", BaseURL: srv.URL}
	r, err := c.Read([]byte("img"), "image/png", cats, "", now)
	if err != nil || r.Valor != 187.9 {
		t.Fatalf("err=%v r=%+v", err, r)
	}
}

func TestAPIErrorSemVazarChave(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":{"message":"Incorrect API key provided"}}`))
	}))
	defer srv.Close()
	_, err := (&OpenAIReader{Key: "sk-segredo", Model: "x", BaseURL: srv.URL}).Read([]byte("i"), "image/jpeg", cats, "", now)
	if err == nil || !strings.Contains(err.Error(), "chave de API inválida") || strings.Contains(err.Error(), "sk-segredo") {
		t.Errorf("erro inesperado: %v", err)
	}
}

func TestReceiptToDraft(t *testing.T) {
	r, _ := parseReceiptJSON(leitura)
	d, err := ReceiptToDraft(r, cats, now)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "Mercado Extra" || d.Category != "Mercado" || d.Amount != 187.9 || d.IsIncome || d.Date.Day() != 1 || d.Source != "foto" {
		t.Errorf("rascunho errado: %+v", d)
	}
	// data no futuro é ignorada (usa hoje); receita via categoria
	d, _ = ReceiptToDraft(ReceiptData{EhComprovante: true, Valor: 500, Data: "2030-01-01", Categoria: "Receita", Estabelecimento: "Pix de João"}, cats, now)
	if d.Date.Day() != now.Day() || !d.IsIncome || d.Name != "Pix de João" {
		t.Errorf("rascunho 2 errado: %+v", d)
	}
	if _, err := ReceiptToDraft(ReceiptData{EhComprovante: false, Observacao: "<foto de gato>"}, cats, now); err == nil || strings.Contains(err.Error(), "<foto") {
		t.Errorf("esperava erro escapado: %v", err)
	}
	if _, err := ReceiptToDraft(ReceiptData{EhComprovante: true, Valor: 0}, cats, now); err == nil {
		t.Error("esperava erro sem valor")
	}
	_ = time.Now
}

func TestParseReceiptJSONTolerante(t *testing.T) {
	casos := map[string]string{
		"puro":            leitura,
		"markdown":        "```json\n" + leitura + "\n```",
		"texto em volta":  "Aqui está o resultado:\n" + leitura + "\nObs.: o total inclui taxa {serviço}.",
		"vírgula decimal": strings.Replace(leitura, `187.9`, `187,90`, 1),
	}
	for nome, txt := range casos {
		r, err := parseReceiptJSON(txt)
		if err != nil || r.Valor != 187.9 || r.Categoria != "mercado" {
			t.Errorf("%s: %+v %v", nome, r, err)
		}
	}
	if _, err := parseReceiptJSON("   "); err == nil {
		t.Error("vazio deveria falhar")
	}
	if _, err := parseReceiptJSON("não sei"); err == nil {
		t.Error("texto sem JSON deveria falhar")
	}
}
