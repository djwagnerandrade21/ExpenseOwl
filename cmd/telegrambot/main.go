// Bot de Telegram para lançar gastos no ExpenseOwl.
//
// Configuração: arquivo bot.env (na pasta de onde o bot é executado) ou
// variáveis de ambiente com os mesmos nomes. Veja bot.env.exemplo.
package main

import (
	"bufio"
	"flag"
	"log"
	"net"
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

// singleInstance garante uma cópia só do bot no computador. O Telegram não aceita
// duas cópias buscando mensagens ao mesmo tempo (erro "Conflict ... getUpdates").
// Usa uma porta local como trava: o Windows a libera sozinho quando o bot fecha.
func singleInstance() net.Listener {
	l, err := net.Listen("tcp", "127.0.0.1:47811")
	if err != nil {
		log.Println("Já existe outra cópia do bot rodando neste computador (talvez escondida, iniciada com o Windows).")
		log.Println("Nada a fazer: o bot já está funcionando. Para reiniciar, use parar.bat e depois iniciar-windows.bat.")
		log.Println("Esta janela fecha em 15 segundos.")
		time.Sleep(15 * time.Second)
		os.Exit(0)
	}
	return l
}

func main() {
	envFile := flag.String("config", "bot.env", "arquivo de configuração")
	flag.Parse()
	lock := singleInstance()
	defer lock.Close()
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
		Reader:        receiptReaderFromEnv(),
		Transcriber:   transcriberFromEnv(),
	})
	if err := bot.Run(); err != nil {
		log.Fatal(err)
	}
}

// receiptReaderFromEnv escolhe a IA que lê fotos de comprovantes.
func receiptReaderFromEnv() telegrambot.ReceiptReader {
	envOr := func(k, def string) string {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
		return def
	}
	switch strings.ToLower(strings.TrimSpace(os.Getenv("IA_PROVEDOR"))) {
	case "":
		return nil
	case "openai", "chatgpt":
		key := os.Getenv("OPENAI_API_KEY")
		if key == "" {
			log.Fatal("IA_PROVEDOR=openai, mas falta OPENAI_API_KEY no bot.env")
		}
		return &telegrambot.OpenAIReader{Key: key, Model: envOr("OPENAI_MODELO", "gpt-6-luna")}
	case "claude", "anthropic":
		key := os.Getenv("ANTHROPIC_API_KEY")
		if key == "" {
			log.Fatal("IA_PROVEDOR=claude, mas falta ANTHROPIC_API_KEY no bot.env")
		}
		return &telegrambot.ClaudeReader{Key: key, Model: envOr("CLAUDE_MODELO", "claude-haiku-5-5")}
	default:
		log.Fatalf("IA_PROVEDOR inválido: %q (use openai, claude ou deixe vazio)", os.Getenv("IA_PROVEDOR"))
	}
	return nil
}

// transcriberFromEnv liga o áudio quando há chave da OpenAI (o Claude não transcreve áudio).
func transcriberFromEnv() telegrambot.Transcriber {
	key := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	if key == "" || strings.TrimSpace(os.Getenv("IA_PROVEDOR")) == "" {
		return nil
	}
	model := strings.TrimSpace(os.Getenv("OPENAI_TRANSCRICAO_MODELO"))
	if model == "" {
		model = "gpt-transcribe"
	}
	return &telegrambot.OpenAITranscriber{Key: key, Model: model}
}
