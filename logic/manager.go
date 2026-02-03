package logic

import (
	"final/models"
	"fmt"
	"sync"

	"github.com/gorilla/websocket"
)

type RoomManager struct {
	matchmakingQueue []string
	queueLock        sync.Mutex

	rooms     map[string]*models.Room
	roomsLock sync.RWMutex

	totalMatches int

	ClientMap     map[string]*models.Client
	ClientMapLock sync.RWMutex

	ConnToClientID     map[*websocket.Conn]string
	ConnToClientIDLock sync.RWMutex
}

func NewRoomManager() *RoomManager {
	return &RoomManager{
		matchmakingQueue: make([]string, 0),
		rooms:            make(map[string]*models.Room),
		ClientMap:        make(map[string]*models.Client),
		ConnToClientID:   make(map[*websocket.Conn]string),
	}
}

func (rm *RoomManager) RegisterClient(conn *websocket.Conn, clientID string) {
	rm.ConnToClientIDLock.Lock()
	rm.ConnToClientID[conn] = clientID
	rm.ConnToClientIDLock.Unlock()

	rm.ClientMapLock.Lock()
	rm.ClientMap[clientID] = &models.Client{ID: clientID, Conn: conn}
	rm.ClientMapLock.Unlock()
	fmt.Printf("Registered: %s\n", clientID)
}

func (rm *RoomManager) DeleteRoom(roomId string) {
	rm.roomsLock.Lock()
	room, exists := rm.rooms[roomId]
	if !exists {
		rm.roomsLock.Unlock()
		return
	}
	delete(rm.rooms, roomId)
	rm.roomsLock.Unlock()

	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	rm.ClientMapLock.Lock()
	for id := range room.Clients {
		delete(rm.ClientMap, id)
	}
	rm.ClientMapLock.Unlock()
	fmt.Printf("Room %s closed.\n", roomId)
}

func (rm *RoomManager) HandleDisconnect(conn *websocket.Conn) {
	rm.ConnToClientIDLock.RLock()
	clientID, ok := rm.ConnToClientID[conn]
	rm.ConnToClientIDLock.RUnlock()

	if ok {
		rm.RemoveFromQueue(clientID)
		rm.HandleForfeit(conn)
	}

	rm.ConnToClientIDLock.Lock()
	delete(rm.ConnToClientID, conn)
	rm.ConnToClientIDLock.Unlock()
}
