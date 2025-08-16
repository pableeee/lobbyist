package bots

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/pableeee/lobbyist/internal/adapters/handlers"
)

// DiscordBot represents a Discord bot implementation for Lobbyist
type DiscordBot struct {
	session *discordgo.Session
	handler *handlers.LobbyHandler
	prefix  string
}

// NewDiscordBot creates a new Discord bot
func NewDiscordBot(token string, handler *handlers.LobbyHandler) (*DiscordBot, error) {
	// Create a new Discord session
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	bot := &DiscordBot{
		session: session,
		handler: handler,
		prefix:  "!lobby",
	}

	// Register the message handler
	session.AddHandler(bot.messageHandler)

	return bot, nil
}

// Start starts the Discord bot
func (b *DiscordBot) Start() error {
	return b.session.Open()
}

// Stop stops the Discord bot
func (b *DiscordBot) Stop() error {
	return b.session.Close()
}

// messageHandler handles incoming Discord messages
func (b *DiscordBot) messageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignore messages from the bot itself
	if m.Author.ID == s.State.User.ID {
		return
	}

	// Check if the message starts with the command prefix
	if !strings.HasPrefix(m.Content, b.prefix) {
		return
	}

	// Parse the command
	parts := strings.Fields(m.Content)
	if len(parts) < 2 {
		b.sendHelp(s, m.ChannelID)
		return
	}

	// Extract the command and arguments
	command := strings.ToLower(parts[1])
	args := parts[2:]

	// Handle the command
	ctx := context.Background()
	switch command {
	case "create":
		b.handleCreateLobby(ctx, s, m, args)
	case "join":
		b.handleJoinLobby(ctx, s, m, args)
	case "leave":
		b.handleLeaveLobby(ctx, s, m, args)
	case "list":
		b.handleListLobbies(ctx, s, m)
	case "info":
		b.handleLobbyInfo(ctx, s, m, args)
	case "help":
		b.sendHelp(s, m.ChannelID)
	default:
		b.sendMessage(s, m.ChannelID, "Unknown command. Type `!lobby help` for a list of commands.")
	}
}

// handleCreateLobby handles the create lobby command
func (b *DiscordBot) handleCreateLobby(ctx context.Context, s *discordgo.Session, m *discordgo.MessageCreate, args []string) {
	if len(args) < 2 {
		b.sendMessage(s, m.ChannelID, "Usage: `!lobby create <name> <capacity>`")
		return
	}

	// Parse the arguments
	name := args[0]
	capacity := 0
	_, err := fmt.Sscanf(args[1], "%d", &capacity)
	if err != nil || capacity < 1 {
		b.sendMessage(s, m.ChannelID, "Invalid capacity. Please provide a positive number.")
		return
	}

	// Create the lobby
	lobby, err := b.handler.CreateLobby(ctx, name, capacity, m.Author.ID)
	if err != nil {
		b.sendMessage(s, m.ChannelID, fmt.Sprintf("Failed to create lobby: %v", err))
		return
	}

	// Send a success message
	b.sendMessage(s, m.ChannelID, fmt.Sprintf("Created lobby **%s** with capacity %d/"+
		"%d\nLobby ID: `%s`", lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, lobby.ID))
}

// handleJoinLobby handles the join lobby command
func (b *DiscordBot) handleJoinLobby(ctx context.Context, s *discordgo.Session, m *discordgo.MessageCreate, args []string) {
	if len(args) < 1 {
		b.sendMessage(s, m.ChannelID, "Usage: `!lobby join <lobby_id>`")
		return
	}

	// Join the lobby
	lobby, err := b.handler.JoinLobby(ctx, args[0], m.Author.ID)
	if err != nil {
		b.sendMessage(s, m.ChannelID, fmt.Sprintf("Failed to join lobby: %v", err))
		return
	}

	// Get the list of players in the lobby
	playerList := ""
	for i, playerID := range lobby.PlayerIDs {
		if i > 0 {
			playerList += ", "
		}
		// Try to get Discord user name if available
		member, err := s.GuildMember(m.GuildID, playerID)
		if err == nil && member != nil {
			playerList += member.User.Username
		} else {
			playerList += playerID
		}
	}

	// Send a success message
	b.sendMessage(s, m.ChannelID, fmt.Sprintf("You joined lobby **%s** (%d/%d)\nPlayers: %s",
		lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, playerList))
}

// handleLeaveLobby handles the leave lobby command
func (b *DiscordBot) handleLeaveLobby(ctx context.Context, s *discordgo.Session, m *discordgo.MessageCreate, args []string) {
	if len(args) < 1 {
		b.sendMessage(s, m.ChannelID, "Usage: `!lobby leave <lobby_id>`")
		return
	}

	// Leave the lobby
	lobby, err := b.handler.LeaveLobby(ctx, args[0], m.Author.ID)
	if err != nil {
		b.sendMessage(s, m.ChannelID, fmt.Sprintf("Failed to leave lobby: %v", err))
		return
	}

	// Get the list of players in the lobby
	playerList := ""
	for i, playerID := range lobby.PlayerIDs {
		if i > 0 {
			playerList += ", "
		}
		// Try to get Discord user name if available
		member, err := s.GuildMember(m.GuildID, playerID)
		if err == nil && member != nil {
			playerList += member.User.Username
		} else {
			playerList += playerID
		}
	}

	// Send a success message
	b.sendMessage(s, m.ChannelID, fmt.Sprintf("You left lobby **%s** (%d/%d)\nRemaining players: %s",
		lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, playerList))
}

// handleListLobbies handles the list lobbies command
func (b *DiscordBot) handleListLobbies(ctx context.Context, s *discordgo.Session, m *discordgo.MessageCreate) {
	// Get all lobbies
	lobbies, err := b.handler.ListLobbies(ctx)
	if err != nil {
		b.sendMessage(s, m.ChannelID, fmt.Sprintf("Failed to list lobbies: %v", err))
		return
	}

	// Create a message with the list of lobbies
	if len(lobbies) == 0 {
		b.sendMessage(s, m.ChannelID, "No active lobbies found.")
		return
	}

	message := "**Active Lobbies:**\n"
	for i, lobby := range lobbies {
		message += fmt.Sprintf("%d. **%s** (%d/%d) - ID: `%s`\n",
			i+1, lobby.Name, len(lobby.PlayerIDs), lobby.Capacity, lobby.ID)
	}

	b.sendMessage(s, m.ChannelID, message)
}

// handleLobbyInfo handles the lobby info command
func (b *DiscordBot) handleLobbyInfo(ctx context.Context, s *discordgo.Session, m *discordgo.MessageCreate, args []string) {
	if len(args) < 1 {
		b.sendMessage(s, m.ChannelID, "Usage: `!lobby info <lobby_id>`")
		return
	}

	// Get the lobby
	lobby, err := b.handler.GetLobby(ctx, args[0])
	if err != nil {
		b.sendMessage(s, m.ChannelID, fmt.Sprintf("Failed to get lobby: %v", err))
		return
	}

	// Get the list of players in the lobby
	playerList := ""
	for i, playerID := range lobby.PlayerIDs {
		if i > 0 {
			playerList += ", "
		}
		// Try to get Discord user name if available
		member, err := s.GuildMember(m.GuildID, playerID)
		if err == nil && member != nil {
			playerList += member.User.Username
		} else {
			playerList += playerID
		}
	}

	// Send the lobby info
	b.sendMessage(s, m.ChannelID, fmt.Sprintf("**Lobby: %s**\nID: `%s`\nCapacity: %d/%d\nPlayers: %s",
		lobby.Name, lobby.ID, len(lobby.PlayerIDs), lobby.Capacity, playerList))
}

// sendHelp sends a help message with the list of available commands
func (b *DiscordBot) sendHelp(s *discordgo.Session, channelID string) {
	message := "**Lobbyist Commands:**\n" +
		"`!lobby create <name> <capacity>` - Create a new lobby\n" +
		"`!lobby join <lobby_id>` - Join a lobby\n" +
		"`!lobby leave <lobby_id>` - Leave a lobby\n" +
		"`!lobby list` - List all active lobbies\n" +
		"`!lobby info <lobby_id>` - Get information about a lobby\n" +
		"`!lobby help` - Show this help message"

	b.sendMessage(s, channelID, message)
}

// sendMessage sends a message to the specified channel
func (b *DiscordBot) sendMessage(s *discordgo.Session, channelID, message string) {
	_, err := s.ChannelMessageSend(channelID, message)
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}
