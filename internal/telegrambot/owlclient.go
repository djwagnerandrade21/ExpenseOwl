package telegrambot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Cliente HTTP da API do ExpenseOwl.

type OwlConfig struct {
	Categories []string `json:"categories"`
	Currency   string   `json:"currency"`
	StartDate  int      `json:"startDate"`
}

type OwlExpense struct {
	ID       string    `json:"id,omitempty"`
	Name     string    `json:"name"`
	Category string    `json:"category"`
	Amount   float64   `json:"amount"`
	Tags     []string  `json:"tags,omitempty"`
	Date     time.Time `json:"date"`
}

type OwlClient struct {
	baseURL string
	http    *http.Client
}

func NewOwlClient(baseURL string) *OwlClient {
	return &OwlClient{baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 15 * time.Second}}
}

func (c *OwlClient) do(method, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("não consegui falar com o ExpenseOwl em %s (ele está rodando?)", c.baseURL)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return fmt.Errorf("ExpenseOwl respondeu HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func (c *OwlClient) Config() (OwlConfig, error) {
	var cfg OwlConfig
	err := c.do(http.MethodGet, "/config", nil, &cfg)
	return cfg, err
}

func (c *OwlClient) Expenses() ([]OwlExpense, error) {
	var list []OwlExpense
	err := c.do(http.MethodGet, "/expenses", nil, &list)
	return list, err
}

func (c *OwlClient) AddExpense(e OwlExpense) error {
	return c.do(http.MethodPut, "/expense", e, nil)
}
