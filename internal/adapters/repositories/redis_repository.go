package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/pableeee/lobbyist/internal/core/domain"
)

const (
	// Key prefixes for Redis
	lobbyKeyPrefix    = "lobby:"
	playersKeyPrefix  = "lobby:players:"
	lobbiesListKey    = "lobbies"
	defaultExpiration = 24 * time.Hour
)

// RedisLobbyRepository implements the LobbyRepository interface using Redis
type RedisLobbyRepository struct {
	client *redis.Client
}

// NewRedisLobbyRepository creates a new RedisLobbyRepository
func NewRedisLobbyRepository(client *redis.Client) *RedisLobbyRepository {
	return &RedisLobbyRepository{client: client}
}

// getLobbyKey returns the Redis key for a lobby
func getLobbyKey(id uuid.UUID) string {
	return fmt.Sprintf("%s%s", lobbyKeyPrefix, id.String())
}

// getPlayersKey returns the Redis key for a lobby's players
func getPlayersKey(id uuid.UUID) string {
	return fmt.Sprintf("%s%s", playersKeyPrefix, id.String())
}

// CreateLobby creates a new lobby in Redis
func (r *RedisLobbyRepository) CreateLobby(ctx context.Context, lobby *domain.Lobby) error {
	// Marshal lobby data excluding players (which will be stored in a set)
	lobbyData := struct {
		ID        string
		Name      string
		Capacity  int
		CreatedAt time.Time
	}{
		ID:        lobby.ID.String(),
		Name:      lobby.Name,
		Capacity:  lobby.Capacity,
		CreatedAt: lobby.CreatedAt,
	}

	// Convert to JSON
	lobbyJSON, err := json.Marshal(lobbyData)
	if err != nil {
		return err
	}

	// Start a Redis transaction
	pipe := r.client.TxPipeline()

	if lobby.TTL == 0 {
		lobby.TTL = defaultExpiration // Use default TTL if not set
	}
	// Set lobby info
	lobbyKey := getLobbyKey(lobby.ID)
	pipe.SetNX(ctx, lobbyKey, lobbyJSON, lobby.TTL)

	// Add the creator to the players set
	playersKey := getPlayersKey(lobby.ID)
	for _, playerID := range lobby.Players {
		pipe.SAdd(ctx, playersKey, playerID.String())
	}
	pipe.Expire(ctx, playersKey, lobby.TTL)

	// Add to the list of lobbies
	pipe.SAdd(ctx, lobbiesListKey, lobby.ID.String())

	// Execute the transaction
	_, err = pipe.Exec(ctx)
	return err
}

// GetLobby retrieves a lobby by ID
func (r *RedisLobbyRepository) GetLobby(ctx context.Context, id uuid.UUID) (*domain.Lobby, error) {
	// Get lobby data
	lobbyKey := getLobbyKey(id)
	lobbyJSON, err := r.client.Get(ctx, lobbyKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil // Lobby not found
		}
		return nil, err
	}

	var lobbyData struct {
		ID        string
		Name      string
		Capacity  int
		CreatedAt time.Time
	}

	if err := json.Unmarshal([]byte(lobbyJSON), &lobbyData); err != nil {
		return nil, err
	}

	// Get players
	playersKey := getPlayersKey(id)
	playerStrings, err := r.client.SMembers(ctx, playersKey).Result()
	if err != nil {
		return nil, err
	}

	// Convert player strings to UUIDs
	players := make([]uuid.UUID, 0, len(playerStrings))
	for _, playerStr := range playerStrings {
		playerID, err := uuid.Parse(playerStr)
		if err != nil {
			return nil, err
		}
		players = append(players, playerID)
	}

	// Get TTL
	ttl, err := r.client.TTL(ctx, lobbyKey).Result()
	if err != nil {
		return nil, err
	}

	// Parse the lobby ID
	lobbyID, err := uuid.Parse(lobbyData.ID)
	if err != nil {
		return nil, err
	}

	// Create and return the lobby
	lobby := &domain.Lobby{
		ID:        lobbyID,
		Name:      lobbyData.Name,
		Capacity:  lobbyData.Capacity,
		CreatedAt: lobbyData.CreatedAt,
		TTL:       ttl,
		Players:   players,
	}

	return lobby, nil
}

// AddPlayerToLobby adds a player to a lobby
func (r *RedisLobbyRepository) AddPlayerToLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error {
	// Get the lobby to check if it's full
	lobby, err := r.GetLobby(ctx, lobbyID)
	if err != nil {
		return err
	}

	if lobby == nil {
		return fmt.Errorf("lobby not found")
	}

	if lobby.IsFull() {
		return fmt.Errorf("lobby is full")
	}

	// Add player to the set
	playersKey := getPlayersKey(lobbyID)
	added, err := r.client.SAdd(ctx, playersKey, playerID.String()).Result()
	if err != nil {
		return err
	}

	if added == 0 {
		return fmt.Errorf("player already in lobby")
	}

	return nil
}

// RemovePlayerFromLobby removes a player from a lobby
func (r *RedisLobbyRepository) RemovePlayerFromLobby(ctx context.Context, lobbyID, playerID uuid.UUID) error {
	playersKey := getPlayersKey(lobbyID)
	removed, err := r.client.SRem(ctx, playersKey, playerID.String()).Result()
	if err != nil {
		return err
	}

	if removed == 0 {
		return fmt.Errorf("player not in lobby")
	}

	return nil
}

// DeleteLobby removes a lobby
func (r *RedisLobbyRepository) DeleteLobby(ctx context.Context, id uuid.UUID) error {
	pipe := r.client.TxPipeline()

	// Delete lobby data
	lobbyKey := getLobbyKey(id)
	pipe.Del(ctx, lobbyKey)

	// Delete players set
	playersKey := getPlayersKey(id)
	pipe.Del(ctx, playersKey)

	// Remove from lobbies list
	pipe.SRem(ctx, lobbiesListKey, id.String())

	_, err := pipe.Exec(ctx)
	return err
}

// ExtendLobbyTTL extends the TTL of a lobby
func (r *RedisLobbyRepository) ExtendLobbyTTL(ctx context.Context, id uuid.UUID, duration time.Duration) error {
	pipe := r.client.TxPipeline()

	// Extend TTL for lobby data
	lobbyKey := getLobbyKey(id)
	pipe.Expire(ctx, lobbyKey, duration)

	// Extend TTL for players set
	playersKey := getPlayersKey(id)
	pipe.Expire(ctx, playersKey, duration)

	_, err := pipe.Exec(ctx)
	return err
}

// ListLobbies lists all active lobbies
func (r *RedisLobbyRepository) ListLobbies(ctx context.Context) ([]*domain.Lobby, error) {
	// Get all lobby IDs
	lobbyIDs, err := r.client.SMembers(ctx, lobbiesListKey).Result()
	if err != nil {
		return nil, err
	}

	// Get each lobby
	lobbies := make([]*domain.Lobby, 0, len(lobbyIDs))
	for _, idStr := range lobbyIDs {
		id, err := uuid.Parse(idStr)
		if err != nil {
			continue // Skip invalid UUIDs
		}

		lobby, err := r.GetLobby(ctx, id)
		if err != nil {
			continue // Skip lobbies with errors
		}

		if lobby != nil {
			lobbies = append(lobbies, lobby)
		}
	}

	return lobbies, nil
}
