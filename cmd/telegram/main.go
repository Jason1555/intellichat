package main

import (
	"fmt"
	"intellichat/config"
	"intellichat/internal/ai"
	"log"
	"os"
	"os/signal"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := config.TelegramToken()
	if token == "" {
		log.Fatal("TELEGRAM_TOKEN is not set in the environment variables")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal("Error creating Telegram bot: ", err)
	}

	fmt.Println("Bot is successfully running")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil || update.Message.Text == "" {
			continue
		}

		fmt.Printf("Message from [%s] %s: %s\n", update.Message.From.UserName, update.Message.Chat.Title, update.Message.Text)

		response, err := ai.Ask(update.Message.Text)
		if err != nil {
			log.Println("Error getting response from AI:", err)
		}

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, response)
		_, err = bot.Send(msg)
		if err != nil {
			log.Println("Error sending message:", err)
		}
		fmt.Printf("Response sent to [%s] %s: %s\n", update.Message.From.UserName, update.Message.Chat.Title, response)
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
	bot.StopReceivingUpdates()
}
