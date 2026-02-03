package logic

import (
	"encoding/json"
	"final/constants"
	"final/models"
	"fmt"

	"github.com/gorilla/websocket"
)

func (rm *RoomManager) HandleMove(conn *websocket.Conn, msg models.Message) {
	rm.ConnToClientIDLock.RLock()
	cID, ok := rm.ConnToClientID[conn]
	rm.ConnToClientIDLock.RUnlock()

	rm.ClientMapLock.RLock()
	client, ok2 := rm.ClientMap[cID]
	rm.ClientMapLock.RUnlock()

	if !ok || !ok2 {
		return
	}

	rm.roomsLock.RLock()
	room, exists := rm.rooms[client.RoomId]
	rm.roomsLock.RUnlock()

	if !exists {
		return
	}

	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	if room.Turn != client.PlayerIndex {
		return
	}

	var move models.MakeMovePayload
	json.Unmarshal([]byte(msg.Payload), &move)

	if move.Index < 0 || move.Index > 8 || room.Board[move.Index] != -1 {
		return
	}

	room.Board[move.Index] = client.PlayerIndex

	broadcastMove(room, move.Index, client.PlayerIndex, cID)

	status := checkWin(room.Board)
	if status != -1 {
		winner := status
		if status == 2 {
			winner = -1
		}
		broadcastGameOver(room, winner)
		go rm.DeleteRoom(room.Id)
	} else {
		room.Turn = 1 - room.Turn
	}
}

func checkWin(b [9]int) int {
	lines := [][]int{{0, 1, 2}, {3, 4, 5}, {6, 7, 8}, {0, 3, 6}, {1, 4, 7}, {2, 5, 8}, {0, 4, 8}, {2, 4, 6}}
	for _, l := range lines {
		if b[l[0]] != -1 && b[l[0]] == b[l[1]] && b[l[1]] == b[l[2]] {
			return b[l[0]]
		}
	}
	for _, v := range b {
		if v == -1 {
			return -1
		}
	}
	return constants.DRAWTOKEN
}

func broadcastGameStart(r *models.Room) {
	for _, c := range r.Clients {
		payload, _ := json.Marshal(models.GameStartPayload{PlayerIndex: c.PlayerIndex, Turn: r.Turn})
		c.Conn.WriteJSON(models.Message{Type: constants.MessageTypeGameStart, Payload: string(payload)})
	}
}

func broadcastMove(r *models.Room, idx, pIdx int, skipID string) {
	payload, _ := json.Marshal(models.BroadcastMovePayload{Index: idx, PlayerIndex: pIdx})
	msg := models.Message{Type: constants.MessageTypeOppMove, Payload: string(payload)}
	for id, c := range r.Clients {
		if id != skipID {
			c.Conn.WriteJSON(msg)
		}
	}
}

func broadcastGameOver(r *models.Room, winner int) {
	payload, _ := json.Marshal(models.GameOverPayload{Winner: winner})
	msg := models.Message{Type: constants.MessageTypeGameOver, Payload: string(payload)}
	for _, c := range r.Clients {
		c.Conn.WriteJSON(msg)
	}
}

func (rm *RoomManager) HandleForfeit(conn *websocket.Conn) {
	rm.ConnToClientIDLock.RLock()
	clientID, ok := rm.ConnToClientID[conn]
	rm.ConnToClientIDLock.RUnlock()

	if !ok {
		fmt.Println("Connection not found for forfeit")
		return
	}

	rm.ClientMapLock.RLock()
	client, ok := rm.ClientMap[clientID]
	rm.ClientMapLock.RUnlock()

	if !ok {
		return
	}

	rm.roomsLock.RLock()
	room, exists := rm.rooms[client.RoomId]
	rm.roomsLock.RUnlock()

	if exists {
		room.Mutex.Lock()

		var winnerIndex int = -1
		for _, c := range room.Clients {
			if c.ID != clientID {
				winnerIndex = c.PlayerIndex
				break
			}
		}

		if winnerIndex != -1 {
			broadcastGameOver(room, winnerIndex)
		}

		room.Mutex.Unlock()

		go rm.DeleteRoom(room.Id)
	}
}
