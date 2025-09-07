package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"go-telegram-bot-fish/internal/bot"
	"go-telegram-bot-fish/internal/server"

	"github.com/joho/godotenv"

	"gopkg.in/telebot.v3"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env no found")
	}

	tgToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if tgToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is not set")
	}

	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" {
		log.Fatal("WEBHOOK_URL is not set")
	}

	tgBot, err := telebot.NewBot(telebot.Settings{
		Token:  tgToken,
		Poller: &telebot.Webhook{},
	})
	if err != nil {
		log.Fatal(err)
	}

	bot.RegisterHandlers(tgBot)

	if err := setWebhook(tgToken, webhookURL+"/webhook"); err != nil {
		log.Fatalf("cannot set webhook: %v", err)
	}
	log.Printf("✅ Webhook set to: %s/webhook", webhookURL)

	app := server.FiberApp(tgBot, tgToken)
	log.Println("🚀 Server running on :8000")
	if err := app.Listen(":8000"); err != nil {
		log.Fatal(err)
	}
}

func setWebhook(token, url string) error {
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/setWebhook?url=%s", token, url)
	resp, err := http.Get(apiURL)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)
	return nil
}
