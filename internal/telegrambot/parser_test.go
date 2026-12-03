package telegrambot

import (
	"testing"
	"time"
)

var cats = []string{"Alimentação", "Mercado", "Transporte", "Moradia", "Contas", "Lazer", "Saúde", "Educação", "Compras", "Outros", "Receita"}
var now = time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)

func TestParseText(t *testing.T) {
	cases := []struct {
		in     string
		name   string
		cat    string
		amount float64
		income bool
		day    int
	}{
		{"almoço 35 alimentação", "Almoço", "Alimentação", 35, false, 3},
		{"almoço 35 alimentacao", "Almoço", "Alimentação", 35, false, 3},
		{"uber 22,50", "Uber", "Transporte", 22.5, false, 3},
		{"35.90 mercado", "Mercado", "Mercado", 35.9, false, 3},
		{"pão de queijo R$12 lanche", "Pão de queijo lanche", "Alimentação", 12, false, 3},
		{"mercado 1.234,56 ontem", "Mercado", "Mercado", 1234.56, false, 2},
		{"farmácia 40 15/11", "Farmácia", "Saúde", 40, false, 15},
		{"+3000 salário", "Salário", "Receita", 3000, true, 3},
		{"recebi 500 freela", "Recebi freela", "Receita", 500, true, 3},
		{"presente da Ana 80", "Presente da Ana", "Compras", 80, false, 3},
		{"coisa 10", "Coisa", "", 10, false, 3},
	}
	for _, c := range cases {
		d, err := ParseText(c.in, cats, now)
		if err != nil {
			t.Errorf("%q: erro %v", c.in, err)
			continue
		}
		if d.Name != c.name || d.Category != c.cat || d.Amount != c.amount || d.IsIncome != c.income || d.Date.Day() != c.day {
			t.Errorf("%q: obtido %+v", c.in, d)
		}
	}
	if _, err := ParseText("almoço com a turma", cats, now); err == nil {
		t.Error("esperava erro sem valor")
	}
}

func TestFormatBRL(t *testing.T) {
	for in, want := range map[float64]string{0: "R$ 0,00", 35.5: "R$ 35,50", 1234.56: "R$ 1.234,56", -1000000: "-R$ 1.000.000,00"} {
		if got := FormatBRL(in); got != want {
			t.Errorf("FormatBRL(%v) = %q, quero %q", in, got, want)
		}
	}
}

func TestPeriodBounds(t *testing.T) {
	s, e := periodBounds(now, 1, time.UTC)
	if s.Day() != 1 || s.Month() != 12 || e.Month() != 1 || e.Year() != 2027 {
		t.Errorf("mês calendário errado: %v %v", s, e)
	}
	s, _ = periodBounds(now, 10, time.UTC)
	if s.Day() != 10 || s.Month() != 11 {
		t.Errorf("início dia 10 errado: %v", s)
	}
}
