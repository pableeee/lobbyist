package ports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/pableeee/lobbyist/internal/core/domain"
)

// LobbyRepository defines the interface for lobby data access
type LobbyRepository interface {
	// CreateLobby creates a new lobby with TTL
	CreateLobby(ctx context.Context, lobby *domain.Lobby) error

	// GetLobby retrieves a lobby by ID
	GetLobby(ctx context.Context, id uuid.UUID) (*domain.Lobby, error)

	// AddPlayerToLobby adds a player to a lobby
	AddPlayerToLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error

	// RemovePlayerFromLobby removes a player from a lobby
	RemovePlayerFromLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error

	// DeleteLobby removes a lobby
	DeleteLobby(ctx context.Context, id uuid.UUID) error

	// ExtendLobbyTTL extends the TTL of a lobby
	ExtendLobbyTTL(ctx context.Context, id uuid.UUID, duration time.Duration) error

	// ListLobbies lists all active lobbies
	ListLobbies(ctx context.Context) ([]*domain.Lobby, error)
}
