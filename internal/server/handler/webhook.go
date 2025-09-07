package handler

import (
	"encoding/json"
	"log"

	"github.com/gofiber/fiber/v2"
	"gopkg.in/telebot.v3"
)

func NewWebhookHandler(bot *telebot.Bot) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var update telebot.Update
		if err := json.Unmarshal(c.Body(), &update); err != nil {
			log.Printf("❌ cannot decode update: %v", err)
			return c.SendStatus(fiber.StatusBadRequest)
		}
		bot.ProcessUpdate(update)
		return c.SendStatus(fiber.StatusOK)
	}
}
