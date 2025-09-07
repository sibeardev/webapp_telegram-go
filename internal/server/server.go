package server

import (
	"go-telegram-bot-fish/internal/server/handler"
	"go-telegram-bot-fish/internal/server/urls"

	"github.com/gofiber/fiber/v2"
	"gopkg.in/telebot.v3"
)

func FiberApp(bot *telebot.Bot, botToken string) *fiber.App {
	app := fiber.New()
	app.Post(urls.TelegramWebhook, handler.NewWebhookHandler(bot))
	app.Get(urls.WebApp, handler.NewWebAppHandler())
	app.Post(urls.WebAppAPIData, handler.WebAppAPIHandler(bot, botToken))

	return app
}
