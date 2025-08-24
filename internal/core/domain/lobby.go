package domain

import (
	"time"

	"github.com/google/uuid"
)

// Lobby represents a game lobby where players can join
type Lobby struct {
	ID        uuid.UUID
	Name      string
	Capacity  int
	CreatedAt time.Time
	TTL       time.Duration
	Players   []uuid.UUID
}

// NewLobby creates a new lobby with the given name, capacity, and creator
func NewLobby(name string, capacity int, creator uuid.UUID, ttl time.Duration) *Lobby {
	if ttl == 0 {
		// Default TTL of 24 hours if not specified
		ttl = 24 * time.Hour
	}

	return &Lobby{
		ID:        uuid.New(),
		Name:      name,
		Capacity:  capacity,
		CreatedAt: time.Now(),
		TTL:       ttl,
		Players:   []uuid.UUID{creator},
	}
}

// IsPlayerInLobby checks if a player is already in the lobby
func (l *Lobby) IsPlayerInLobby(playerID uuid.UUID) bool {
	for _, id := range l.Players {
		if id == playerID {
			return true
		}
	}
	return false
}

// IsFull checks if the lobby has reached its capacity
func (l *Lobby) IsFull() bool {
	return len(l.Players) >= l.Capacity
}

// AddPlayer adds a player to the lobby if it's not full
func (l *Lobby) AddPlayer(playerID uuid.UUID) bool {
	if l.IsFull() || l.IsPlayerInLobby(playerID) {
		return false
	}

	l.Players = append(l.Players, playerID)
	return true
}

// RemovePlayer removes a player from the lobby
func (l *Lobby) RemovePlayer(playerID uuid.UUID) bool {
	for i, id := range l.Players {
		if id == playerID {
			// Remove player by replacing with the last element and truncating
			l.Players[i] = l.Players[len(l.Players)-1]
			l.Players = l.Players[:len(l.Players)-1]
			return true
		}
	}
	return false
}
