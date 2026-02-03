This README is designed to reflect the modular architecture we’ve built. It provides clear instructions for setup, explains the package structure, and outlines the communication protocol.

---

# Tic-Tac-Toe Game Server (Go) 

A high-performance, concurrent game server built with Go and WebSockets. This server handles real-time matchmaking, game state synchronization, and room lifecycle management.

## 🏗 Architecture Overview

The server is broken down into modular packages to ensure separation of concerns:

| Package | Responsibility |
| --- | --- |
| **`main`** | Entry point, WebSocket upgrading, and message routing. |
| **`logic`** | Contains the `RoomManager` (orchestrator) and Matchmaking logic. |
| **`models`** | Shared data structures and JSON schemas. |
| **`game`** | Pure Tic-Tac-Toe rules (win conditions and board validation). |
| **`constants`** | Centralized message types and configuration strings. |

---

## 🚀 Quick Start

### Prerequisites

* Go 1.20 or higher
* `github.com/gorilla/websocket`
* `github.com/google/uuid`

### Installation

1. Clone the repository:
```bash
git clone <repo-url>
cd final

```


2. Install dependencies:
```bash
go mod tidy

```


3. Run the server:
```bash
go run .

```


*The server will start on `localhost:8080`.*

---

## 📡 WebSocket Protocol

All communication is done via JSON. Every message follows this structure:

```json
{
  "type": "MESSAGE_TYPE",
  "payload": "STRING_ENCODED_JSON_OBJECT"
}

```

### Supported Message Types

| Type | Direction | Description |
| --- | --- | --- |
| `FIND_MATCH` | Client ➔ Server | Adds player to the matchmaking queue. |
| `GAME_START` | Server ➔ Client | Sent when two players are matched. |
| `MAKE_MOVE` | Client ➔ Server | Contains the cell index (0-8). |
| `OPP_MOVE` | Server ➔ Client | Broadcasts opponent's move to the other player. |
| `GAME_OVER` | Server ➔ Client | Sent when a win, draw, or forfeit occurs. |

---

## 🛠 Internal Logic Flow

1. **Connection**: `main.go` upgrades the connection and registers a unique UUID via `RoomManager`.
2. **Matchmaking**: Players sending `FIND_MATCH` are paired. A unique `Room` is created.
3. **Turn Management**: The server tracks whose turn it is. Moves made out of turn are ignored.
4. **Validation**: `GameEngine` validates move indices against the current board state.
5. **Cleanup**: When a player disconnects or a game ends, the `DeleteRoom` routine cleans up memory and removes stale client mappings.

---

## 🧪 Testing with `wscat`

You can test the server logic without a frontend using `wscat`:

```bash
wscat -c ws://localhost:8080/ws
> {"type": "FIND_MATCH", "payload": ""}

```

Would you like me to add a **Deployment** section to this README explaining how to containerize the server with Docker?
