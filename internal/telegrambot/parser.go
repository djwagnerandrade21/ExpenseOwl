package telegrambot

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Draft é um lançamento interpretado a partir do texto, ainda não gravado.
type Draft struct {
	Name     string
	Category string // vazio = precisa perguntar
	Amount   float64
	IsIncome bool
	Date     time.Time
	Note     string // observação da IA, se houver
	Source   string // "texto" ou "foto"
}

var reAmount = regexp.MustCompile(`^(?i)r?\$?\s*(\d{1,3}(?:\.\d{3})+(?:,\d{1,2})?|\d+(?:[.,]\d{1,2})?)$`)
var reDate = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})(?:/(\d{2,4}))?$`)

// palavras-chave que indicam categoria quando o usuário não diz a categoria
var keywordCategory = map[string]string{
	"almoco": "Alimentação", "jantar": "Alimentação", "lanche": "Alimentação",
	"cafe": "Alimentação", "restaurante": "Alimentação", "ifood": "Alimentação", "padaria": "Alimentação",
	"pizza": "Alimentação", "comida": "Alimentação",
	"mercado": "Mercado", "supermercado": "Mercado", "feira": "Mercado", "acougue": "Mercado", "hortifruti": "Mercado",
	"uber": "Transporte", "99": "Transporte", "taxi": "Transporte", "onibus": "Transporte", "metro": "Transporte",
	"gasolina": "Transporte", "combustivel": "Transporte", "estacionamento": "Transporte", "pedagio": "Transporte",
	"aluguel": "Moradia", "condominio": "Moradia", "iptu": "Moradia",
	"luz": "Contas", "energia": "Contas", "agua": "Contas", "internet": "Contas", "celular": "Contas", "gas": "Contas",
	"cinema": "Lazer", "netflix": "Lazer", "spotify": "Lazer", "show": "Lazer", "bar": "Lazer",
	"farmacia": "Saúde", "remedio": "Saúde", "medico": "Saúde", "consulta": "Saúde", "exame": "Saúde", "dentista": "Saúde",
	"curso": "Educação", "livro": "Educação", "escola": "Educação", "faculdade": "Educação",
	"roupa": "Compras", "sapato": "Compras", "presente": "Compras",
	"salario": "Receita", "freela": "Receita",
}

var incomeWords = map[string]bool{"recebi": true, "receita": true, "entrada": true, "ganhei": true, "salario": true}

var accentReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n",
)

// Normalize remove acentos e deixa em minúsculas, para comparar categorias.
func Normalize(s string) string {
	return strings.TrimSpace(accentReplacer.Replace(strings.ToLower(s)))
}

// ParseAmount entende "35", "35,90", "35.90", "R$35", "1.234,56".
func ParseAmount(tok string) (float64, bool) {
	tok = strings.TrimSpace(tok)
	if !reAmount.MatchString(tok) {
		return 0, false
	}
	tok = strings.TrimLeft(strings.ToLower(tok), "r$ ")
	if strings.Contains(tok, ",") {
		tok = strings.ReplaceAll(tok, ".", "")
		tok = strings.ReplaceAll(tok, ",", ".")
	} else if strings.Count(tok, ".") > 1 || regexp.MustCompile(`\.\d{3}$`).MatchString(tok) {
		// "1.234" = mil duzentos e trinta e quatro
		tok = strings.ReplaceAll(tok, ".", "")
	}
	v, err := strconv.ParseFloat(tok, 64)
	if err != nil || v <= 0 {
		return 0, false
	}
	return v, true
}

func matchCategory(word string, categories []string) string {
	n := Normalize(word)
	for _, c := range categories {
		if Normalize(c) == n {
			return c
		}
	}
	return ""
}

func categoryExists(name string, categories []string) string {
	return matchCategory(name, categories)
}

// ParseText interpreta mensagens como:
//
//	"almoço 35 alimentação", "35,90 mercado", "uber 22.50", "+3000 salário",
//	"recebi 500 freela receita", "farmácia 40 ontem", "gasolina 200 15/11".
func ParseText(text string, categories []string, now time.Time) (Draft, error) {
	d := Draft{Date: now}
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return d, fmt.Errorf("mensagem vazia")
	}
	var rest []string
	amountFound := false
	for _, f := range fields {
		low := Normalize(f)
		switch {
		case !amountFound && strings.HasPrefix(f, "+") && len(f) > 1:
			if v, ok := ParseAmount(f[1:]); ok {
				d.Amount, d.IsIncome, amountFound = v, true, true
				continue
			}
		case !amountFound:
			if v, ok := ParseAmount(f); ok {
				d.Amount, amountFound = v, true
				continue
			}
		}
		if low == "hoje" {
			continue
		}
		if low == "ontem" {
			d.Date = now.AddDate(0, 0, -1)
			continue
		}
		if low == "anteontem" {
			d.Date = now.AddDate(0, 0, -2)
			continue
		}
		if m := reDate.FindStringSubmatch(f); m != nil {
			day, _ := strconv.Atoi(m[1])
			mon, _ := strconv.Atoi(m[2])
			year := now.Year()
			if m[3] != "" {
				year, _ = strconv.Atoi(m[3])
				if year < 100 {
					year += 2000
				}
			}
			if day >= 1 && day <= 31 && mon >= 1 && mon <= 12 {
				d.Date = time.Date(year, time.Month(mon), day, now.Hour(), now.Minute(), now.Second(), 0, now.Location())
				continue
			}
		}
		rest = append(rest, f)
	}
	if !amountFound {
		return d, fmt.Errorf("não achei o valor na mensagem")
	}

	// categoria dita explicitamente: procura da última palavra para a primeira
	var nameParts []string
	for i := len(rest) - 1; i >= 0; i-- {
		if d.Category == "" {
			if c := matchCategory(rest[i], categories); c != "" {
				d.Category = c
				continue
			}
		}
		nameParts = append([]string{rest[i]}, nameParts...)
	}
	for _, p := range nameParts {
		if incomeWords[Normalize(p)] {
			d.IsIncome = true
		}
	}
	// sem categoria explícita: tenta por palavra-chave
	if d.Category == "" {
		for _, p := range nameParts {
			if c, ok := keywordCategory[Normalize(p)]; ok {
				if real := categoryExists(c, categories); real != "" {
					d.Category = real
					break
				}
			}
		}
	}
	if d.Category != "" && Normalize(d.Category) == "receita" {
		d.IsIncome = true
	}
	d.Name = strings.TrimSpace(strings.Join(nameParts, " "))
	if d.Name == "" {
		if d.Category != "" {
			d.Name = d.Category
		} else {
			d.Name = "Gasto"
		}
	}
	// primeira letra maiúscula
	r := []rune(d.Name)
	r[0] = unicode.ToUpper(r[0])
	d.Name = string(r)
	return d, nil
}

// FormatBRL formata 1234.5 como "R$ 1.234,50".
func FormatBRL(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	cents := int64(v*100 + 0.5)
	intPart := cents / 100
	dec := cents % 100
	s := strconv.FormatInt(intPart, 10)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	out := fmt.Sprintf("R$ %s,%02d", b.String(), dec)
	if neg {
		out = "-" + out
	}
	return out
}
