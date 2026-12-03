package telegrambot

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAITranscriber(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" || r.Header.Get("Authorization") != "Bearer sk-x" {
			t.Errorf("chamada errada: %s", r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("model") != "gpt-transcribe" || !strings.Contains(r.FormValue("prompt"), "português") {
			t.Errorf("campos errados: %v", r.MultipartForm.Value)
		}
		f, h, err := r.FormFile("file")
		if err != nil || h.Filename != "audio.ogg" {
			t.Fatalf("arquivo errado: %v %v", err, h)
		}
		data, _ := io.ReadAll(f)
		if string(data) != "OggS..." {
			t.Errorf("conteúdo errado")
		}
		w.Write([]byte(`{"text":" Gastei trinta e cinco reais no almoço ontem. ","languages":[{"code":"pt"}]}`))
	}))
	defer srv.Close()
	txt, err := (&OpenAITranscriber{Key: "sk-x", Model: "gpt-transcribe", BaseURL: srv.URL}).Transcribe([]byte("OggS..."), "audio.ogg")
	if err != nil || txt != "Gastei trinta e cinco reais no almoço ontem." {
		t.Fatalf("txt=%q err=%v", txt, err)
	}
}

func TestReaderSemImagem(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		resp, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": `{"eh_comprovante":true,"valor":35,"data":"2026-12-02","estabelecimento":"","descricao":"Almoço","categoria":"Alimentação","tipo":"gasto","observacao":""}`}}}})
		w.Write(resp)
	}))
	defer srv.Close()
	r, err := (&OpenAIReader{Key: "k", Model: "m", BaseURL: srv.URL}).Read(nil, "", cats, "gastei trinta e cinco no almoço ontem", now)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "image_url") || !strings.Contains(body, "gastei trinta e cinco no almoço ontem") || !strings.Contains(body, "transcrita de um áudio") {
		t.Errorf("requisição errada: %s", body)
	}
	d, err := ReceiptToDraft(r, cats, now)
	if err != nil || d.Amount != 35 || d.Category != "Alimentação" || d.Date.Day() != 2 {
		t.Errorf("rascunho errado: %+v %v", d, err)
	}
	d.Source = "audio"
	if tags := tagsFor(&d); len(tags) != 2 || tags[1] != "audio" {
		t.Errorf("etiquetas erradas: %v", tags)
	}
	if !strings.Contains(draftText(&d), "(do áudio)") {
		t.Errorf("rascunho sem indicação de áudio")
	}
}

func TestClaudeSemImagem(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		resp, _ := json.Marshal(map[string]any{"content": []any{map[string]any{"type": "text", "text": leitura}}})
		w.Write(resp)
	}))
	defer srv.Close()
	if _, err := (&ClaudeReader{Key: "k", Model: "m", BaseURL: srv.URL}).Read(nil, "", cats, "mercado 187,90", now); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, `"type":"image"`) || !strings.Contains(body, "mercado 187,90") {
		t.Errorf("requisição errada: %s", body)
	}
}
