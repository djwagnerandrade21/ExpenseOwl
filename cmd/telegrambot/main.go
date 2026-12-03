// Bot de Telegram para lançar gastos no ExpenseOwl.
//
// Configuração: arquivo bot.env (na pasta de onde o bot é executado) ou
// variáveis de ambiente com os mesmos nomes. Veja bot.env.exemplo.
package main

import (
	"bufio"
	"flag"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // fusos horários embutidos (necessário no Windows)

	"github.com/tanq16/expenseowl/internal/telegrambot"
)

func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if os.Getenv(k) == "" { // variável de ambiente tem prioridade
			os.Setenv(k, v)
		}
	}
	log.Printf("configuração lida de %s", path)
}

func main() {
	envFile := flag.String("config", "bot.env", "arquivo de configuração")
	flag.Parse()
	loadEnvFile(*envFile)

	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		log.Fatal("Falta TELEGRAM_TOKEN. Copie bot.env.exemplo para bot.env e cole o token que o BotFather te deu.")
	}
	owlURL := os.Getenv("EXPENSEOWL_URL")
	if owlURL == "" {
		owlURL = "http://localhost:8080"
	}
	allowed := map[int64]bool{}
	for _, s := range strings.FieldsFunc(os.Getenv("TELEGRAM_ALLOWED_IDS"), func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			log.Fatalf("TELEGRAM_ALLOWED_IDS tem um valor inválido: %q", s)
		}
		allowed[id] = true
	}
	tz := os.Getenv("FUSO_HORARIO")
	if tz == "" {
		tz = "America/Sao_Paulo"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		log.Fatalf("FUSO_HORARIO inválido: %v", err)
	}

	bot := telegrambot.New(telegrambot.Settings{
		TelegramToken: token,
		OwlURL:        owlURL,
		AllowedIDs:    allowed,
		Location:      loc,
	})
	if err := bot.Run(); err != nil {
		log.Fatal(err)
	}
}
