package logic

import (
	"final/models"
	"final/util"
	"fmt"

	"github.com/gorilla/websocket"
)

func (rm *RoomManager) HandleFindMatch(conn *websocket.Conn, clientID string) {
	rm.queueLock.Lock()
	if len(rm.matchmakingQueue) == 0 {
		rm.matchmakingQueue = append(rm.matchmakingQueue, clientID)
		rm.queueLock.Unlock()
		return
	}

	oppID := rm.matchmakingQueue[0]
	if oppID == clientID {
		rm.queueLock.Unlock()
		return
	}
	rm.matchmakingQueue = rm.matchmakingQueue[1:]
	rm.queueLock.Unlock()

	rm.ClientMapLock.RLock()
	oppClient, exists := rm.ClientMap[oppID]
	rm.ClientMapLock.RUnlock()

	if !exists {
		rm.HandleFindMatch(conn, clientID)
		return
	}

	rm.CreateMatch(clientID, conn, oppID, oppClient.Conn)
}

func (rm *RoomManager) CreateMatch(p1ID string, p1Conn *websocket.Conn, p2ID string, p2Conn *websocket.Conn) {
	rID := fmt.Sprintf("%s", util.GenerateUniqueID())
	room := &models.Room{
		Id:      rID,
		Clients: make(map[string]*models.Client),
		Board:   [9]int{-1, -1, -1, -1, -1, -1, -1, -1, -1},
	}
	rm.rooms[rID] = room
	rm.roomsLock.Unlock()

	room.Clients[p1ID] = &models.Client{ID: p1ID, Conn: p1Conn, PlayerIndex: 0, RoomId: rID}
	room.Clients[p2ID] = &models.Client{ID: p2ID, Conn: p2Conn, PlayerIndex: 1, RoomId: rID}

	rm.ClientMapLock.Lock()
	rm.ClientMap[p1ID] = room.Clients[p1ID]
	rm.ClientMap[p2ID] = room.Clients[p2ID]
	rm.ClientMapLock.Unlock()

	broadcastGameStart(room)
}

func (rm *RoomManager) RemoveFromQueue(clientID string) {
	rm.queueLock.Lock()
	defer rm.queueLock.Unlock()
	for i, id := range rm.matchmakingQueue {
		if id == clientID {
			rm.matchmakingQueue = append(rm.matchmakingQueue[:i], rm.matchmakingQueue[i+1:]...)
			break
		}
	}
}
