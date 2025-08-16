# Project Lobbyist

## Overview
Lobbyist is a coordination tool for gamers that simplifies how groups form and manage lobbies across different platforms.  
Today, players often have to:
- Manually create private lobbies.
- Update their availability or status by editing messages.
- Coordinate across multiple channels (Discord, WhatsApp, etc.).
- Track progress and stats separately, if at all.

Lobbyist automates and centralizes this process, making it seamless for players and communities to organize, play, and track their games.

---

## Example Use Cases

### 1. Destiny 2 Clans
In Destiny 2, activities like raids require a full team of six and can take hours to complete. Players usually plan in advance, coordinating through Discord or WhatsApp.  
The typical workflow today involves:
- A clan leader posting a raid request.
- Members replying in the chat to reserve their spot.
- Manually updating the post when players join or leave.
- Sometimes duplicating the process across multiple channels or apps.

Lobbyist reduces this friction by:
- Allowing players to join or leave a raid lobby with a simple command.
- Automatically updating the lobby status across platforms.
- Collecting metrics (missions played, completions, performance) to power leaderboards.

### 2. Older Games Without Matchmaking
Games like **Counter-Strike 1.6** require players to manually assemble a group (e.g., 10 players for a competitive match).  
Lobbyist helps by:
- Providing quick lobby creation and filling tools.
- Handling matchmaking-like coordination outside of the game itself.
- Broadcasting lobby details across different channels.

---

## Goals
- **Easy lobby creation & updates** — Create, fill, and manage lobbies with minimal effort.  
- **Cross-platform sync** — Avoid redundant communication across Discord, WhatsApp, etc.  
- **Metrics & leaderboards** — Track basic stats (e.g., games played) and allow custom post-match metrics.  
- **Extendable** — Support both modern and legacy games, across different gaming communities.

---

## Target Users
- Casual and competitive gamers who play with friends or clans.  
- Community leaders managing groups across multiple chat platforms.  
- Players of older games without built-in matchmaking.  

---

## Technology Stack
- **Language:** Go (simplicity, concurrency, and performance).  
- **Frontend:** Bots as the primary interface (Discord, WhatsApp, potentially others).  
- **Backend:** Golang service handling lobbies, status sync, and metrics collection.  
- **Database:** Backed by redis to store user and lobby information.
- **Other tools/libraries:**  
  - `discordgo` (Discord bot integration)  
  - WhatsApp API/bridge (e.g., via Twilio or WhatsApp Business API)  
  - Redis (optional) for matchmaking queue management  
---

## Benefits
- Reduce manual coordination overhead for players.  
- Enable seamless cross-platform organization.  
- Create lightweight matchmaking for games that lack it.  
- Foster community engagement with leaderboards and stats.  

---

## Features
The project will initially cover anly this use cases.
- Create Lobby
- Join Lobby
- Leave Lobby

Implementation will be backed by redis, and everything should be tied to a TTL, to evantually free its onw resources.

## Create Lobby
When creating a lobby the user needs to specify at least two things, the name of the lobby and the team capacity.
A random uuid is created and this will be used as the lobby id.

### Steps in the implementation
1. SETNX using the uuid as key, and the capacity as value. The key should not exist, if exists it should fail.
2. SSADD using the uuid as key as well, or a variation if cannot be repeated, and add the user's UUID (the one that's doing the creation) to the datatype that models the users in the lobby.

## Join / Leave Lobby
Both join and Leave lobby would try to modify the SET containing the player list for the lobby, but with some prior different checks
1. Join will validate the capacity before adding the user to the user. Here we can compare the capacity in with the SCARD of the set.
2. Leave lobby should do a SREM from the user on the lobby set.

---

## Project Implementation

### Architecture

This project is implemented using hexagonal architecture (also known as ports and adapters) with the following components:

- **Core Domain**: Contains the business logic and domain models
- **Ports**: Interfaces that define how the core domain interacts with the outside world
- **Adapters**: Implementations of the ports that connect to external systems

### Directory Structure

```
lobbyist/
├── cmd/                    # Application entry points
│   ├── lobbyist/           # Main application
│   └── demo/               # Demo application
├── internal/               # Internal packages
│   ├── adapters/           # Adapter implementations
│   │   ├── bots/           # Bot implementations (Discord, WhatsApp)
│   │   ├── handlers/       # API handlers for bots
│   │   └── repositories/   # Data repositories
│   └── core/               # Core domain
│       ├── domain/         # Domain models
│       └── ports/          # Interface definitions
└── pkg/                    # Public packages
    └── config/             # Configuration
```

### Key Components

1. **Lobby Domain Model**: Represents a game lobby with players, capacity, and TTL
2. **Redis Repository**: Implements the repository interfaces to store lobby data in Redis
3. **Lobby Service**: Implements the business logic for creating, joining, and leaving lobbies
4. **Bot Adapters**: Discord and WhatsApp bot implementations that use the lobby service

### Bot Commands

The following commands are available in both Discord and WhatsApp bots:

- `!lobby create <name> <capacity>` - Create a new lobby
- `!lobby join <lobby_id>` - Join a lobby
- `!lobby leave <lobby_id>` - Leave a lobby
- `!lobby list` - List all active lobbies
- `!lobby info <lobby_id>` - Get information about a lobby
- `!lobby help` - Show help message

### Running the Application

#### Prerequisites

- Go 1.21 or higher
- Redis server running locally or accessible

#### Using Docker Compose

The easiest way to run the application is using Docker Compose:

```bash
# Set Discord token if using Discord bot
export DISCORD_TOKEN=your_discord_bot_token
export ENABLE_DISCORD=true  # Enable Discord bot
export ENABLE_WHATSAPP=false  # Disable WhatsApp bot

# Start the application and Redis
docker-compose up -d
```

#### Running Locally

To run the application locally:

```bash
# Build the application
go build -o bin/lobbyist cmd/lobbyist/main.go

# Set environment variables
export REDIS_ADDRESS=localhost:6379
export REDIS_PASSWORD=
export REDIS_DB=0
export DISCORD_TOKEN=your_discord_bot_token  # If using Discord bot
export ENABLE_DISCORD=true  # Enable Discord bot
export ENABLE_WHATSAPP=false  # Disable WhatsApp bot

# Run the application
./bin/lobbyist
```

#### Running the Demo

To run the demo application (without bots):

```bash
# Make sure Redis is running
go run cmd/demo/main.go
```

This will demonstrate creating, joining, and leaving lobbies using the core functionality.

### Future Enhancements

- Add authentication and user profiles
- Implement metrics and leaderboards
- Add support for more chat platforms
- Add a web interface for lobby management
