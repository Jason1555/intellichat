package config

import (
	"os"

	"github.com/joho/godotenv"
)

func DiscordToken() string {
	godotenv.Load(".env")
	return os.Getenv("DISCORD_TOKEN")
}

func TelegramToken() string {
	godotenv.Load(".env")
	return os.Getenv("TELEGRAM_TOKEN")
}
