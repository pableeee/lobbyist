package bots

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/pableeee/lobbyist/internal/adapters/handlers"
)

// WhatsAppBot represents a WhatsApp bot implementation for Lobbyist
// Note: This is a placeholder implementation since actual WhatsApp integration
// would require WhatsApp Business API or a third-party library.
type WhatsAppBot struct {
	handler *handlers.LobbyHandler
	prefix  string
}

// NewWhatsAppBot creates a new WhatsApp bot
func NewWhatsAppBot(handler *handlers.LobbyHandler) *WhatsAppBot {
	return &WhatsAppBot{
		handler: handler,
		prefix:  "!lobby",
	}
}

// Start starts the WhatsApp bot
func (b *WhatsAppBot) Start() error {
	log.Println("WhatsApp bot started")
	return nil
}

// Stop stops the WhatsApp bot
func (b *WhatsAppBot) Stop() error {
	log.Println("WhatsApp bot stopped")
	return nil
}

// ProcessMessage processes an incoming WhatsApp message
// This is a placeholder method that would be connected to actual WhatsApp API
func (b *WhatsAppBot) ProcessMessage(senderID, message string) string {
	// Check if the message starts with the command prefix
	if !strings.HasPrefix(message, b.prefix) {
		return ""
	}

	// Parse the command
	parts := strings.Fields(message)
	if len(parts) < 2 {
		return b.getHelpMessage()
	}

	// Extract the command and arguments
	command := strings.ToLower(parts[1])
	args := parts[2:]

	// Handle the command
	ctx := context.Background()
	switch command {
	case "create":
		return b.handleCreateLobby(ctx, senderID, args)
	case "join":
		return b.handleJoinLobby(ctx, senderID, args)
	case "leave":
		return b.handleLeaveLobby(ctx, senderID, args)
	case "list":
		return b.handleListLobbies(ctx)
	case "info":
		return b.handleLobbyInfo(ctx, args)
	case "help":
		return b.getHelpMessage()
	default:
		return "Unknown command. Type `!lobby help` for a list of commands."
	}
}

// handleCreateLobby handles the create lobby command
func (b *WhatsAppBot) handleCreateLobby(ctx context.Context, senderID string, args []string) string {
	if len(args) < 2 {
		return "Usage: `!lobby create <name> <capacity>`"
	}

	// Parse the arguments
	name := args[0]
	capacity := 0
	_, err := fmt.Sscanf(args[1], "%d", &capacity)
	if err != nil || capacity < 1 {
		return "Invalid capacity. Please provide a positive number."
	}

	// Create the lobby
	lobby, err := b.handler.CreateLobby(ctx, name, capacity, senderID)
	if err != nil {
		return fmt.Sprintf("Failed to create lobby: %v", err)
	}

	// Return a success message
	return fmt.Sprintf("Created lobby *%s* with capacity %d/%d\nLobby ID: `%s`",
		lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, lobby.ID)
}

// handleJoinLobby handles the join lobby command
func (b *WhatsAppBot) handleJoinLobby(ctx context.Context, senderID string, args []string) string {
	if len(args) < 1 {
		return "Usage: `!lobby join <lobby_id>`"
	}

	// Join the lobby
	lobby, err := b.handler.JoinLobby(ctx, args[0], senderID)
	if err != nil {
		return fmt.Sprintf("Failed to join lobby: %v", err)
	}

	// Return a success message
	return fmt.Sprintf("You joined lobby *%s* (%d/%d)\nPlayers: %s",
		lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, strings.Join(lobby.PlayerIDs, ", "))
}

// handleLeaveLobby handles the leave lobby command
func (b *WhatsAppBot) handleLeaveLobby(ctx context.Context, senderID string, args []string) string {
	if len(args) < 1 {
		return "Usage: `!lobby leave <lobby_id>`"
	}

	// Leave the lobby
	lobby, err := b.handler.LeaveLobby(ctx, args[0], senderID)
	if err != nil {
		return fmt.Sprintf("Failed to leave lobby: %v", err)
	}

	// Return a success message
	return fmt.Sprintf("You left lobby *%s* (%d/%d)\nRemaining players: %s",
		lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, strings.Join(lobby.PlayerIDs, ", "))
}

// handleListLobbies handles the list lobbies command
func (b *WhatsAppBot) handleListLobbies(ctx context.Context) string {
	// Get all lobbies
	lobbies, err := b.handler.ListLobbies(ctx)
	if err != nil {
		return fmt.Sprintf("Failed to list lobbies: %v", err)
	}

	// Create a message with the list of lobbies
	if len(lobbies) == 0 {
		return "No active lobbies found."
	}

	message := "*Active Lobbies:*\n"
	for i, lobby := range lobbies {
		message += fmt.Sprintf("%d. *%s* (%d/%d) - ID: `%s`\n",
			i+1, lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, lobby.ID)
	}

	return message
}

// handleLobbyInfo handles the lobby info command
func (b *WhatsAppBot) handleLobbyInfo(ctx context.Context, args []string) string {
	if len(args) < 1 {
		return "Usage: `!lobby info <lobby_id>`"
	}

	// Get the lobby
	lobby, err := b.handler.GetLobby(ctx, args[0])
	if err != nil {
		return fmt.Sprintf("Failed to get lobby: %v", err)
	}

	// Return the lobby info
	return fmt.Sprintf("*Lobby: %s*\nID: `%s`\nCapacity: %d/%d\nPlayers: %s",
		lobby.Name, lobby.ID, len(lobby.PlayerIDs), lobby.Capacity, strings.Join(lobby.PlayerIDs, ", "))
}

// getHelpMessage returns a help message with the list of available commands
func (b *WhatsAppBot) getHelpMessage() string {
	return "*Lobbyist Commands:*\n" +
		"`!lobby create <name> <capacity>` - Create a new lobby\n" +
		"`!lobby join <lobby_id>` - Join a lobby\n" +
		"`!lobby leave <lobby_id>` - Leave a lobby\n" +
		"`!lobby list` - List all active lobbies\n" +
		"`!lobby info <lobby_id>` - Get information about a lobby\n" +
		"`!lobby help` - Show this help message"
}
