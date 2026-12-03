package telegrambot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
)

// Transcriber converte áudio em texto.
type Transcriber interface {
	Name() string
	Transcribe(audio []byte, filename string) (string, error)
}

// OpenAITranscriber usa POST /v1/audio/transcriptions (aceita ogg, o formato das mensagens de voz do Telegram).
type OpenAITranscriber struct {
	Key, Model, BaseURL string
}

func (o *OpenAITranscriber) Name() string { return "OpenAI (" + o.Model + ")" }

func (o *OpenAITranscriber) Transcribe(audio []byte, filename string) (string, error) {
	base := o.BaseURL
	if base == "" {
		base = "https://api.openai.com"
	}
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("model", o.Model)
	_ = w.WriteField("prompt", "Áudio em português do Brasil sobre gastos pessoais em reais, por exemplo: almoço trinta e cinco reais, mercado cento e oitenta e sete e noventa, uber, Pix, salário.")
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(audio); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, base+"/v1/audio/transcriptions", &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+o.Key)
	resp, err := aiHTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("sem conexão com a OpenAI")
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode != 200 {
		return "", apiError("OpenAI (transcrição)", resp.StatusCode, buf.Bytes())
	}
	var r struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(buf.Bytes(), &r); err != nil {
		return "", fmt.Errorf("resposta inesperada da transcrição")
	}
	return strings.TrimSpace(r.Text), nil
}
