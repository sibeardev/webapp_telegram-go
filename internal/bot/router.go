package bot

import (
	"go-telegram-bot-fish/internal/server/urls"
	"go-telegram-bot-fish/internal/usecase"
	"log"
	"net/url"
	"os"

	"gopkg.in/telebot.v3"
)

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

func RegisterHandlers(bot *telebot.Bot) {
	uc := usecase.NewBotUseCase()

	bot.Handle("/start", func(c telebot.Context) error {
		baseURL := os.Getenv("WEBHOOK_URL")
		if baseURL == "" {
			log.Println("⚠️ WEBHOOK_URL not set, using default")
			baseURL = "https://example.com"
		}
		base, err := url.Parse(baseURL)
		if err != nil {
			log.Fatalf("Invalid WEBHOOK_URL: %v", err)
		}
		path, _ := url.Parse(urls.WebApp)
		fullURL := base.ResolveReference(path).String()
		text, markup := uc.OnStartWithButton(fullURL)
		return c.Send(text, markup)
	})

	bot.Handle("/help", func(c telebot.Context) error {
		return c.Send(uc.OnHelp())
	})

	bot.Handle(telebot.OnText, func(c telebot.Context) error {
		return c.Send(uc.OnText(c.Text()))
	})
}
