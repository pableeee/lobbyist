package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/pableeee/lobbyist/internal/core/domain"
)

// LobbyService defines the interface for the lobby service
type LobbyService interface {
	// CreateLobby creates a new lobby
	CreateLobby(ctx context.Context, name string, capacity int, creatorID uuid.UUID) (*domain.Lobby, error)

	// JoinLobby adds a player to a lobby
	JoinLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error

	// LeaveLobby removes a player from a lobby
	LeaveLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error

	// GetLobby retrieves a lobby by ID
	GetLobby(ctx context.Context, lobbyID uuid.UUID) (*domain.Lobby, error)

	// ListLobbies lists all active lobbies
	ListLobbies(ctx context.Context) ([]*domain.Lobby, error)
}
