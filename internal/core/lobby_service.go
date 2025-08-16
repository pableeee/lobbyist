package core

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/pableeee/lobbyist/internal/core/domain"
	"github.com/pableeee/lobbyist/internal/core/ports"
)

var (
	// ErrLobbyNotFound is returned when the lobby is not found
	ErrLobbyNotFound = errors.New("lobby not found")

	// ErrLobbyFull is returned when the lobby is at capacity
	ErrLobbyFull = errors.New("lobby is full")

	// ErrPlayerAlreadyInLobby is returned when a player is already in the lobby
	ErrPlayerAlreadyInLobby = errors.New("player already in lobby")

	// ErrPlayerNotInLobby is returned when a player is not in the lobby
	ErrPlayerNotInLobby = errors.New("player not in lobby")
)

// LobbyService implements the LobbyService interface
type LobbyService struct {
	repository ports.LobbyRepository
	defaultTTL time.Duration
}

// NewLobbyService creates a new LobbyService
func NewLobbyService(repository ports.LobbyRepository) *LobbyService {
	return &LobbyService{
		repository: repository,
		defaultTTL: 24 * time.Hour, // Default TTL of 24 hours
	}
}

// CreateLobby creates a new lobby
func (s *LobbyService) CreateLobby(ctx context.Context, name string, capacity int, creatorID uuid.UUID) (*domain.Lobby, error) {
	lobby := domain.NewLobby(name, capacity, creatorID, s.defaultTTL)

	if err := s.repository.CreateLobby(ctx, lobby); err != nil {
		return nil, err
	}

	return lobby, nil
}

// JoinLobby adds a player to a lobby
func (s *LobbyService) JoinLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error {
	lobby, err := s.repository.GetLobby(ctx, lobbyID)
	if err != nil {
		return err
	}

	if lobby == nil {
		return ErrLobbyNotFound
	}

	if lobby.IsFull() {
		return ErrLobbyFull
	}

	if lobby.IsPlayerInLobby(playerID) {
		return ErrPlayerAlreadyInLobby
	}

	return s.repository.AddPlayerToLobby(ctx, lobbyID, playerID)
}

// LeaveLobby removes a player from a lobby
func (s *LobbyService) LeaveLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error {
	lobby, err := s.repository.GetLobby(ctx, lobbyID)
	if err != nil {
		return err
	}

	if lobby == nil {
		return ErrLobbyNotFound
	}

	if !lobby.IsPlayerInLobby(playerID) {
		return ErrPlayerNotInLobby
	}

	return s.repository.RemovePlayerFromLobby(ctx, lobbyID, playerID)
}

// GetLobby retrieves a lobby by ID
func (s *LobbyService) GetLobby(ctx context.Context, lobbyID uuid.UUID) (*domain.Lobby, error) {
	lobby, err := s.repository.GetLobby(ctx, lobbyID)
	if err != nil {
		return nil, err
	}

	if lobby == nil {
		return nil, ErrLobbyNotFound
	}

	return lobby, nil
}

// ListLobbies lists all active lobbies
func (s *LobbyService) ListLobbies(ctx context.Context) ([]*domain.Lobby, error) {
	return s.repository.ListLobbies(ctx)
}
