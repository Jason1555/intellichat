package main

import (
	"fmt"
	"intellichat/config"
	"intellichat/internal/ai"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
)

func createMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	fmt.Printf("Message from [%s]: %s\n", m.Author.Username, m.Content)

	response, err := ai.Ask(m.Content)
	if err != nil {
		log.Printf("Error getting response from AI: %v", err)
		s.ChannelMessageSend(m.ChannelID, `Error in handling request`)
		return
	}

	fmt.Printf("Response: %s\n", response)

	s.ChannelMessageSend(m.ChannelID, response)
}

func main() {
	token := config.DiscordToken()
	if token == "" {
		log.Fatal("DISCORD_TOKEN is not set in the environment variables")
	}

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal(err)
	}

	dg.AddHandler(createMessage)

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
