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
	"syscall"

	"github.com/bwmarrin/discordgo"
)


func main() {
	token := config.DiscordToken()
	if token == "" {
		log.Fatal("DISCORD_TOKEN is not set")
	}

	// Инициализация базы данных
	db, err := storage.New("bot_data.db")
	if err != nil {
		log.Fatal("Error connecting to DB: ", err)
	}

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal(err)
	}

	// Регистрируем обработчик, передавая в него db
	dg.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.ID == s.State.User.ID {
			return
		}

		userId := m.Author.ID
		user, _ := db.GetUser(userId)

		// 1. Создание нового пользователя
		if user == nil {
			user = &models.User{ID: userId, Name: ""}
			db.SaveUser(user)
		}

		// 2. Регистрация (запрос имени)
		if user.Name == "" {
			if m.Content == "!start" {
				s.ChannelMessageSend(m.ChannelID, "Привет! Я твой учитель. Как тебя зовут?")
			} else {
				user.Name = m.Content
				db.SaveUser(user)
				s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Приятно познакомиться, %s! Можем начинать.", user.Name))
			}
			return // Прерываем выполнение
		}

		// 3. Обработка команд
		if m.Content == "!start" {
			s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Привет, %s! Чем сегодня займемся?", user.Name))
			return
		}

		// 4. Основная логика: общение с ИИ
		response, err := ai.Ask(user, m.Content)
		if err != nil {
			log.Printf("AI Error: %v", err)
			s.ChannelMessageSend(m.ChannelID, "Произошла ошибка при общении.")
			return
		}

		s.ChannelMessageSend(m.ChannelID, response)
	})

	err = dg.Open()
	if err != nil {
		log.Fatal("Error opening Discord session: ", err)
	}

	fmt.Println("Bot is now running. Press CTRL-C to exit.")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
	dg.Close()
}
