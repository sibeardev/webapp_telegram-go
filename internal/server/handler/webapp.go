package handler

import (
	"html/template"
	"log"
	"path/filepath"

	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"

	"github.com/gofiber/fiber/v2"

	"encoding/json"
	"fmt"

	"gopkg.in/telebot.v3"
)

type webAppPayload struct {
	InitData string          `json:"initData"`
	Data     json.RawMessage `json:"data"`
	User     struct {
		ID        int64  `json:"id"`
		Username  string `json:"username"`
		FirstName string `json:"first_name"`
	} `json:"user"`
}

func NewWebAppHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		templatePath := filepath.Join("templates", "webapp.html")
		tmpl, err := template.ParseFiles(templatePath)
		if err != nil {
			log.Printf("❌ cannot parse template: %v", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		c.Type("html")
		return tmpl.Execute(c.Response().BodyWriter(), nil)
	}
}

func WebAppAPIHandler(bot *telebot.Bot, botToken string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req webAppPayload
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("bad json")
		}

		if !verifyInitData(req.InitData, botToken) {
			return c.Status(fiber.StatusUnauthorized).SendString("invalid initData")
		}

		msg := fmt.Sprintf("WebApp date from @%s (%d):\n%s",
			req.User.Username, req.User.ID, string(req.Data))

		if _, err := bot.Send(&telebot.Chat{ID: req.User.ID}, msg); err != nil {
			log.Printf("send error: %v", err)
			return c.Status(fiber.StatusBadGateway).SendString("send failed")
		}

		return c.JSON(fiber.Map{"ok": true})
	}
}

// initdata validation according to telegram web apps:
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-web-app
func verifyInitData(initData, botToken string) bool {
	if initData == "" || botToken == "" {
		return false
	}

	values, err := url.ParseQuery(initData)
	if err != nil {
		return false
	}
	hash := values.Get("hash")
	if hash == "" {
		return false
	}

	var pairs []string
	for key, value := range values {
		if key == "hash" {
			continue
		}
		pairs = append(pairs, fmt.Sprintf("%s=%s", key, value[0]))
	}
	sort.Strings(pairs)
	dataCheckString := strings.Join(pairs, "\n")

	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(botToken))
	secret := secretKey.Sum(nil)

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(dataCheckString))
	calculated := hex.EncodeToString(mac.Sum(nil))

	return strings.EqualFold(calculated, hash)
}
