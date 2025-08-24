package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/pableeee/lobbyist/internal/adapters/handlers"
	"github.com/pableeee/lobbyist/internal/adapters/repositories"
	"github.com/pableeee/lobbyist/internal/core"
	"github.com/pableeee/lobbyist/pkg/config"
)

func main() {
	// Create a context
	ctx := context.Background()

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

	// Example usage
	demonstrateFeatures(ctx, lobbyHandler, lobbyRepository)
}

func demonstrateFeatures(ctx context.Context, handler *handlers.LobbyHandler, repository *repositories.RedisLobbyRepository) {
	// Create some example player IDs
	player1 := uuid.New().String()
	player2 := uuid.New().String()
	player3 := uuid.New().String()

	fmt.Printf("Player 1 ID: %s\n", player1)
	fmt.Printf("Player 2 ID: %s\n", player2)
	fmt.Printf("Player 3 ID: %s\n", player3)

	// Create a lobby
	lobby, err := handler.CreateLobby(ctx, "Example Lobby", 3, player1)
	if err != nil {
		log.Fatalf("Failed to create lobby: %v", err)
	}
	fmt.Printf("Created lobby: %s (ID: %s)\n", lobby.Name, lobby.ID)
	fmt.Printf("  Capacity: %d/%d\n", len(lobby.PlayerIDs), lobby.Capacity)
	fmt.Printf("  Players: %v\n", lobby.PlayerIDs)

	// Join the lobby with player 2
	lobby, err = handler.JoinLobby(ctx, lobby.ID, player2)
	if err != nil {
		log.Fatalf("Failed to join lobby: %v", err)
	}
	fmt.Printf("Player 2 joined lobby: %s\n", lobby.ID)
	fmt.Printf("  Capacity: %d/%d\n", len(lobby.PlayerIDs), lobby.Capacity)
	fmt.Printf("  Players: %v\n", lobby.PlayerIDs)

	// Join the lobby with player 3
	lobby, err = handler.JoinLobby(ctx, lobby.ID, player3)
	if err != nil {
		log.Fatalf("Failed to join lobby: %v", err)
	}
	fmt.Printf("Player 3 joined lobby: %s\n", lobby.ID)
	fmt.Printf("  Capacity: %d/%d\n", len(lobby.PlayerIDs), lobby.Capacity)
	fmt.Printf("  Players: %v\n", lobby.PlayerIDs)
	fmt.Printf("  Is full: %v\n", lobby.IsFull)

	// Try to join with player 1 again (should fail)
	_, err = handler.JoinLobby(ctx, lobby.ID, player1)
	fmt.Printf("Player 1 tried to join again: %v (expected error)\n", err)

	// Leave the lobby with player 2
	lobby, err = handler.LeaveLobby(ctx, lobby.ID, player2)
	if err != nil {
		log.Fatalf("Failed to leave lobby: %v", err)
	}
	fmt.Printf("Player 2 left lobby: %s\n", lobby.ID)
	fmt.Printf("  Capacity: %d/%d\n", len(lobby.PlayerIDs), lobby.Capacity)
	fmt.Printf("  Players: %v\n", lobby.PlayerIDs)
	fmt.Printf("  Is full: %v\n", lobby.IsFull)

	// List all lobbies
	lobbies, err := handler.ListLobbies(ctx)
	if err != nil {
		log.Fatalf("Failed to list lobbies: %v", err)
	}
	fmt.Printf("Found %d lobbies:\n", len(lobbies))
	for i, l := range lobbies {
		fmt.Printf("  %d. %s (ID: %s) - %d/%d players\n", i+1, l.Name, l.ID, len(l.PlayerIDs), l.Capacity)
	}

	// Pause to demonstrate TTL (in a real application, this would be much longer)
	fmt.Println("Waiting 5 seconds to demonstrate persistence...")
	time.Sleep(5 * time.Second)

	// Check if lobby still exists
	lobby, err = handler.GetLobby(ctx, lobby.ID)
	if err != nil {
		log.Fatalf("Failed to get lobby: %v", err)
	}
	fmt.Printf("Lobby still exists after waiting: %s\n", lobby.ID)
	fmt.Printf("  Capacity: %d/%d\n", len(lobby.PlayerIDs), lobby.Capacity)
	fmt.Printf("  Players: %v\n", lobby.PlayerIDs)

	// Clean up the lobbies created in this demo
	err = repository.DeleteLobby(ctx, uuid.MustParse(lobby.ID))
	if err != nil {
		log.Printf("Error cleaning up lobby: %v", err)
	}

	fmt.Println("Demo complete!")
	os.Exit(0)
}
