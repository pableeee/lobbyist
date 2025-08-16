package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/pableeee/lobbyist/internal/adapters/bots"
	"github.com/pableeee/lobbyist/internal/adapters/handlers"
	"github.com/pableeee/lobbyist/internal/adapters/repositories"
	"github.com/pableeee/lobbyist/internal/core"
	"github.com/pableeee/lobbyist/pkg/config"
)

func main() {
	// Create a context that will be canceled on program termination
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Set up signal handling for graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		log.Println("Shutting down...")
		cancel()
		os.Exit(0)
	}()

	// Initialize Redis client
	redisConfig := config.DefaultRedisConfig()
	redisClient := config.NewRedisClient(redisConfig)
	defer redisClient.Close()

	// Test Redis connection
	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	log.Println("Connected to Redis")

	// Initialize repository
	lobbyRepository := repositories.NewRedisLobbyRepository(redisClient)

	// Initialize service
	lobbyService := core.NewLobbyService(lobbyRepository)

	// Initialize handler
	lobbyHandler := handlers.NewLobbyHandler(lobbyService)

	// Get bot configuration
	botConfig := config.DefaultBotConfig()

	// Initialize Discord bot if enabled
	if botConfig.EnableDiscord {
		if botConfig.DiscordToken == "" {
			log.Println("Discord bot is enabled but token is not set. Skipping Discord bot initialization.")
		} else {
			discordBot, err := bots.NewDiscordBot(botConfig.DiscordToken, lobbyHandler)
			if err != nil {
				log.Fatalf("Failed to create Discord bot: %v", err)
			}

			err = discordBot.Start()
			if err != nil {
				log.Fatalf("Failed to start Discord bot: %v", err)
			}
			defer discordBot.Stop()

			log.Println("Discord bot started")
		}
	}

	// Initialize WhatsApp bot if enabled
	if botConfig.EnableWhatsApp {
		whatsappBot := bots.NewWhatsAppBot(lobbyHandler)
		err := whatsappBot.Start()
		if err != nil {
			log.Fatalf("Failed to start WhatsApp bot: %v", err)
		}
		defer whatsappBot.Stop()

		log.Println("WhatsApp bot started")
	}

	log.Println("Lobbyist service started. Press Ctrl+C to exit.")

	// Block until interrupted
	<-ctx.Done()
}
