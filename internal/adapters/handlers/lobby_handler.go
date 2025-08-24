package handlers

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/pableeee/lobbyist/internal/core/ports"
)

// LobbyHandler provides an API for bots to interact with the lobby system
type LobbyHandler struct {
	service ports.LobbyService
}

// NewLobbyHandler creates a new LobbyHandler
func NewLobbyHandler(service ports.LobbyService) *LobbyHandler {
	return &LobbyHandler{
		service: service,
	}
}

// LobbyInfo represents a simplified lobby view for clients
type LobbyInfo struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Capacity  int      `json:"capacity"`
	PlayerIDs []string `json:"player_ids"`
	IsFull    bool     `json:"is_full"`
}

// CreateLobby creates a new lobby
func (h *LobbyHandler) CreateLobby(ctx context.Context, name string, capacity int, creatorID string) (*LobbyInfo, error) {
	creatorUUID, err := uuid.Parse(creatorID)
	if err != nil {
		return nil, fmt.Errorf("invalid creator ID: %w", err)
	}

	lobby, err := h.service.CreateLobby(ctx, name, capacity, creatorUUID)
	if err != nil {
		return nil, err
	}

	// Convert player UUIDs to strings
	playerIDs := make([]string, len(lobby.Players))
	for i, playerID := range lobby.Players {
		playerIDs[i] = playerID.String()
	}

	return &LobbyInfo{
		ID:        lobby.ID.String(),
		Name:      lobby.Name,
		Capacity:  lobby.Capacity,
		PlayerIDs: playerIDs,
		IsFull:    lobby.IsFull(),
	}, nil
}

// JoinLobby adds a player to a lobby
func (h *LobbyHandler) JoinLobby(ctx context.Context, lobbyID, playerID string) (*LobbyInfo, error) {
	lobbyUUID, err := uuid.Parse(lobbyID)
	if err != nil {
		return nil, fmt.Errorf("invalid lobby ID: %w", err)
	}

	playerUUID, err := uuid.Parse(playerID)
	if err != nil {
		return nil, fmt.Errorf("invalid player ID: %w", err)
	}

	if err := h.service.JoinLobby(ctx, lobbyUUID, playerUUID); err != nil {
		return nil, err
	}

	// Get the updated lobby
	lobby, err := h.service.GetLobby(ctx, lobbyUUID)
	if err != nil {
		return nil, err
	}

	// Convert player UUIDs to strings
	playerIDs := make([]string, len(lobby.Players))
	for i, id := range lobby.Players {
		playerIDs[i] = id.String()
	}

	return &LobbyInfo{
		ID:        lobby.ID.String(),
		Name:      lobby.Name,
		Capacity:  lobby.Capacity,
		PlayerIDs: playerIDs,
		IsFull:    lobby.IsFull(),
	}, nil
}

// LeaveLobby removes a player from a lobby
func (h *LobbyHandler) LeaveLobby(ctx context.Context, lobbyID, playerID string) (*LobbyInfo, error) {
	lobbyUUID, err := uuid.Parse(lobbyID)
	if err != nil {
		return nil, fmt.Errorf("invalid lobby ID: %w", err)
	}

	playerUUID, err := uuid.Parse(playerID)
	if err != nil {
		return nil, fmt.Errorf("invalid player ID: %w", err)
	}

	if err := h.service.LeaveLobby(ctx, lobbyUUID, playerUUID); err != nil {
		return nil, err
	}

	// Get the updated lobby
	lobby, err := h.service.GetLobby(ctx, lobbyUUID)
	if err != nil {
		return nil, err
	}

	// Convert player UUIDs to strings
	playerIDs := make([]string, len(lobby.Players))
	for i, id := range lobby.Players {
		playerIDs[i] = id.String()
	}

	return &LobbyInfo{
		ID:        lobby.ID.String(),
		Name:      lobby.Name,
		Capacity:  lobby.Capacity,
		PlayerIDs: playerIDs,
		IsFull:    lobby.IsFull(),
	}, nil
}

// GetLobby retrieves a lobby by ID
func (h *LobbyHandler) GetLobby(ctx context.Context, lobbyID string) (*LobbyInfo, error) {
	lobbyUUID, err := uuid.Parse(lobbyID)
	if err != nil {
		return nil, fmt.Errorf("invalid lobby ID: %w", err)
	}

	lobby, err := h.service.GetLobby(ctx, lobbyUUID)
	if err != nil {
		return nil, err
	}

	// Convert player UUIDs to strings
	playerIDs := make([]string, len(lobby.Players))
	for i, id := range lobby.Players {
		playerIDs[i] = id.String()
	}

	return &LobbyInfo{
		ID:        lobby.ID.String(),
		Name:      lobby.Name,
		Capacity:  lobby.Capacity,
		PlayerIDs: playerIDs,
		IsFull:    lobby.IsFull(),
	}, nil
}

// ListLobbies lists all active lobbies
func (h *LobbyHandler) ListLobbies(ctx context.Context) ([]*LobbyInfo, error) {
	lobbies, err := h.service.ListLobbies(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to LobbyInfo list
	lobbyInfos := make([]*LobbyInfo, len(lobbies))
	for i, lobby := range lobbies {
		// Convert player UUIDs to strings
		playerIDs := make([]string, len(lobby.Players))
		for j, id := range lobby.Players {
			playerIDs[j] = id.String()
		}

		lobbyInfos[i] = &LobbyInfo{
			ID:        lobby.ID.String(),
			Name:      lobby.Name,
			Capacity:  lobby.Capacity,
			PlayerIDs: playerIDs,
			IsFull:    lobby.IsFull(),
		}
	}

	return lobbyInfos, nil
}
