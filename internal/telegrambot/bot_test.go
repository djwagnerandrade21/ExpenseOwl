package telegrambot

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSummary(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/config":
			w.Write([]byte(`{"categories":["Alimentação","Mercado"],"currency":"brl","startDate":1}`))
		case "/expenses":
			mes := time.Now().Format("2006-01")
			w.Write([]byte(`[
			 {"name":"Almoço","category":"Alimentação","amount":-35.5,"date":"` + mes + `-02T15:00:00Z"},
			 {"name":"Feira","category":"Mercado","amount":-100,"date":"` + mes + `-02T15:00:00Z"},
			 {"name":"Salário","category":"Receita","amount":3000,"date":"` + mes + `-02T15:00:00Z"},
			 {"name":"Antigo","category":"Mercado","amount":-999,"date":"2020-01-02T15:00:00Z"}]`))
		}
	}))
	defer srv.Close()
	b := New(Settings{OwlURL: srv.URL, Location: time.UTC})
	out := b.summary("")
	for _, want := range []string{"Mercado: R$ 100,00 (74%)", "Alimentação: R$ 35,50 (26%)", "Gastos: <b>R$ 135,50", "Receitas: <b>R$ 3.000,00", "Saldo: <b>R$ 2.864,50", "3 lançamentos"} {
		if !strings.Contains(out, want) {
			t.Errorf("resumo sem %q:\n%s", want, out)
		}
	}
	if out := b.summary("01/2020"); !strings.Contains(out, "R$ 999,00") {
		t.Errorf("resumo de 01/2020 errado:\n%s", out)
	}
	if out := b.summary("abc"); !strings.Contains(out, "Formato") {
		t.Errorf("esperava ajuda de formato: %s", out)
	}
}

func TestSummaryPeriodos(t *testing.T) {
	agora := time.Now().UTC()
	hoje := agora.Format("2006-01-02")
	semanaPassada := agora.AddDate(0, 0, -7).Format("2006-01-02")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/config":
			w.Write([]byte(`{"categories":["Alimentação","Mercado"],"currency":"brl","startDate":1}`))
		case "/expenses":
			w.Write([]byte(`[
			 {"name":"Almoço","category":"Alimentação","amount":-35.5,"date":"` + hoje + `T12:00:00Z"},
			 {"name":"Feira","category":"Mercado","amount":-100,"date":"` + semanaPassada + `T12:00:00Z"}]`))
		}
	}))
	defer srv.Close()
	b := New(Settings{OwlURL: srv.URL, Location: time.UTC})
	if out := b.summary("hoje"); !strings.Contains(out, "Gastos: <b>R$ 35,50") || !strings.Contains(out, "Resumo de hoje") {
		t.Errorf("resumo de hoje errado:\n%s", out)
	}
	if out := b.summary("semana"); !strings.Contains(out, "Gastos: <b>R$ 35,50") {
		t.Errorf("resumo da semana errado:\n%s", out)
	}
	if out := b.summary("semana passada"); !strings.Contains(out, "Gastos: <b>R$ 100,00") {
		t.Errorf("resumo da semana passada errado:\n%s", out)
	}
}

func TestDraftDataDiferente(t *testing.T) {
	loc := time.UTC
	d := &Draft{Name: "Salário", Amount: 10, Category: "Receita", Date: time.Now().In(loc).AddDate(0, 0, -3)}
	if txt := draftText(d); !strings.Contains(txt, "não é hoje (há 3 dias)") {
		t.Errorf("sem aviso de data: %s", txt)
	}
	kb := confirmKeyboard("1", d)
	achou := false
	for _, row := range kb.InlineKeyboard {
		for _, btn := range row {
			if btn.CallbackData == "hoje:1" {
				achou = true
			}
		}
	}
	if !achou {
		t.Error("faltou o botão Usar a data de hoje")
	}
	d.Date = time.Now().In(loc)
	if txt := draftText(d); strings.Contains(txt, "não é hoje") {
		t.Errorf("aviso indevido: %s", txt)
	}
	if len(confirmKeyboard("1", d).InlineKeyboard) != 3 {
		t.Error("botão de data não deveria aparecer para hoje")
	}
}
