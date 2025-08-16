package config

import (
	"os"
)

// BotConfig contains configuration for the bots
type BotConfig struct {
	DiscordToken   string
	EnableDiscord  bool
	EnableWhatsApp bool
}

// DefaultBotConfig returns default bot configuration
func DefaultBotConfig() *BotConfig {
	return &BotConfig{
		DiscordToken:   os.Getenv("DISCORD_TOKEN"),
		EnableDiscord:  os.Getenv("ENABLE_DISCORD") != "false",
		EnableWhatsApp: os.Getenv("ENABLE_WHATSAPP") == "true",
	}
}
