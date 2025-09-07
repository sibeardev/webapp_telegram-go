package usecase

import (
	"gopkg.in/telebot.v3"
)

type BotUseCase struct{}

func NewBotUseCase() *BotUseCase {
	return &BotUseCase{}
}

func (useCase *BotUseCase) OnStartWithButton(webAppURL string) (string, *telebot.ReplyMarkup) {
	if webAppURL == "" {
		webAppURL = "https://example.com"
	}
	markup := &telebot.ReplyMarkup{}
	button := markup.WebApp("🚀 Start WebApp", &telebot.WebApp{URL: webAppURL})
	markup.Inline(markup.Row(button))
	text := "Hello 👋 I am a bot with WebApp."

	return text, markup
}

func (useCase *BotUseCase) OnHelp() string {
	return "Available commands:\n/start - greeting and button WebApp\n/help - list of commands"
}

func (useCase *BotUseCase) OnText(input string) string {
	return "You wrote: " + input
}
