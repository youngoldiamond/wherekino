package main

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/youngoldiamond/wherekino/internal/handle"
)

func main() {
	bot, err := tgbotapi.NewBotAPI(os.Getenv("TELEGRAM_APITOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = true

	updateConfig := tgbotapi.NewUpdate(0)

	updateConfig.Timeout = 30

	updates := bot.GetUpdatesChan(updateConfig)

	for update := range updates {
		go func(update tgbotapi.Update) {
			var msg tgbotapi.MessageConfig
			switch {
			case update.Message != nil:
				msg = handle.Message(update.Message)
			case update.CallbackQuery != nil:
				msg = handle.CallbackQuery(update.CallbackQuery)
			default:
				return
			}
			_, err := bot.Send(msg)
			if err != nil {
				log.Println(err.Error())
			}
		}(update)

	}

}
