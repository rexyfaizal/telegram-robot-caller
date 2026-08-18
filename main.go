package main

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := getBotToken()

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal("Gagal konek ke Telegram: ", err)
	}

	log.Println("Bot aktif:", bot.Self.UserName)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message != nil {
			handleMessage(bot, update.Message)
			continue
		}

		if update.CallbackQuery != nil {
			handleCallback(bot, update.CallbackQuery)
			continue
		}
	}
}
