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
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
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

func (t *TelegramClient) AnswerCallback(id, text string) error {
	return t.call("answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text}, nil)
}
