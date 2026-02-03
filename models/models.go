package models

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	ID          string
	Conn        *websocket.Conn
	PlayerIndex int
	RoomId      string
}

type Room struct {
	Id      string
	Clients map[string]*Client
	Turn    int
	Board   [9]int
	Mutex   sync.Mutex
}

type Message struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

type GameStartPayload struct {
	PlayerIndex int `json:"playerIndex"`
	Turn        int `json:"turn"`
}

type MakeMovePayload struct {
	Index int `json:"index"`
}

type BroadcastMovePayload struct {
	Index       int `json:"index"`
	PlayerIndex int `json:"playerIndex"`
}

type GameOverPayload struct {
	Winner int `json:"winner"`
}
