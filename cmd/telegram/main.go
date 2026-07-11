package main

import (
	"fmt"
	"intellichat/config"
	"intellichat/internal/ai"
	"intellichat/internal/models"
	"intellichat/internal/storage"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	token := config.TelegramToken()
	if token == "" {
		log.Fatal("TELEGRAM_TOKEN is not set in the environment variables")
	}

	db, err := storage.New("bot_data.db")
	if err != nil {
		log.Fatal("Error connecting to DB: ", err)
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

		userId := strconv.FormatInt(update.Message.From.ID, 10)

		user, err := db.GetUser(userId)
		if err != nil {
			log.Println("Error getting user from DB:", err)
		}

		if user == nil {
			user = &models.User{ID: userId, Name: ""}
			db.SaveUser(user)
		}

		if user.Name == "" {
            if update.Message.Text == "/start" {
                bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Привет! Я твой учитель. Как тебя зовут?"))
            } else {
                user.Name = update.Message.Text
                db.SaveUser(user)
                bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Приятно познакомиться, " + user.Name))
            }
            continue
        }

		if update.Message.Text == "/start" {
            bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Привет, "+user.Name+"! Чем сегодня займемся?"))
            continue
        }

		fmt.Printf("Message from [%s] %s: %s\n", update.Message.From.UserName, update.Message.Chat.Title, update.Message.Text)

		response, err := ai.Ask(user, update.Message.Text)
		if err != nil {
			log.Println("Error getting response from AI:", err)
			continue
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
