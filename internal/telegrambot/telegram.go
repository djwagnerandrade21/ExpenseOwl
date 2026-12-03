package telegrambot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Cliente mínimo da Bot API do Telegram (long polling, sem dependências externas).

type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

type Message struct {
	MessageID int64       `json:"message_id"`
	From      *User       `json:"from"`
	Chat      Chat        `json:"chat"`
	Text      string      `json:"text"`
	Caption   string      `json:"caption"`
	Photo     []PhotoSize `json:"photo"`
	Document  *Document   `json:"document"`
	Voice     *Media      `json:"voice"`
	Audio     *Media      `json:"audio"`
}

// Media representa mensagens de voz (voice) e arquivos de áudio (audio).
type Media struct {
	FileID   string `json:"file_id"`
	Duration int    `json:"duration"`
	MimeType string `json:"mime_type"`
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
}

type PhotoSize struct {
	FileID   string `json:"file_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	FileSize int64  `json:"file_size"`
}

type Document struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
}

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

type InlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}

type InlineKeyboard struct {
	InlineKeyboard [][]InlineButton `json:"inline_keyboard"`
}

type TelegramClient struct {
	token  string
	http   *http.Client
	apiURL string
}

func NewTelegramClient(token string) *TelegramClient {
	return &TelegramClient{
		token:  token,
		http:   &http.Client{Timeout: 70 * time.Second},
		apiURL: "https://api.telegram.org",
	}
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
}

func (t *TelegramClient) call(method string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/bot%s/%s", t.apiURL, t.token, method)
	resp, err := t.http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		// não vaza o token em logs
		return fmt.Errorf("falha ao chamar %s: erro de rede", method)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var r apiResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return fmt.Errorf("resposta inválida do Telegram em %s (HTTP %d)", method, resp.StatusCode)
	}
	if !r.OK {
		return fmt.Errorf("Telegram recusou %s: %s", method, r.Description)
	}
	if out != nil {
		return json.Unmarshal(r.Result, out)
	}
	return nil
}

func (t *TelegramClient) GetMe() (User, error) {
	var u User
	err := t.call("getMe", map[string]any{}, &u)
	return u, err
}

func (t *TelegramClient) GetUpdates(offset int64) ([]Update, error) {
	var ups []Update
	err := t.call("getUpdates", map[string]any{
		"offset":          offset,
		"timeout":         50,
		"allowed_updates": []string{"message", "callback_query"},
	}, &ups)
	return ups, err
}

func (t *TelegramClient) SendMessage(chatID int64, text string, kb *InlineKeyboard) (Message, error) {
	p := map[string]any{"chat_id": chatID, "text": text, "parse_mode": "HTML"}
	if kb != nil {
		p["reply_markup"] = kb
	}
	var m Message
	err := t.call("sendMessage", p, &m)
	return m, err
}

func (t *TelegramClient) EditMessage(chatID, messageID int64, text string, kb *InlineKeyboard) error {
	p := map[string]any{"chat_id": chatID, "message_id": messageID, "text": text, "parse_mode": "HTML"}
	if kb != nil {
		p["reply_markup"] = kb
	}
	return t.call("editMessageText", p, nil)
}

// DownloadFile baixa um arquivo enviado ao bot (limite do Telegram: 20 MB).
func (t *TelegramClient) DownloadFile(fileID string) ([]byte, error) {
	var f struct {
		FilePath string `json:"file_path"`
	}
	if err := t.call("getFile", map[string]any{"file_id": fileID}, &f); err != nil {
		return nil, err
	}
	resp, err := t.http.Get(fmt.Sprintf("%s/file/bot%s/%s", t.apiURL, t.token, f.FilePath))
	if err != nil {
		return nil, fmt.Errorf("falha ao baixar a imagem do Telegram")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Telegram devolveu HTTP %d ao baixar a imagem", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 20<<20))
}

func (t *TelegramClient) SendChatAction(chatID int64, action string) {
	_ = t.call("sendChatAction", map[string]any{"chat_id": chatID, "action": action}, nil)
}

func (t *TelegramClient) AnswerCallback(id, text string) error {
	return t.call("answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text}, nil)
}
