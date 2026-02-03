package main

import (
	"encoding/json"
	"final/constants"
	"final/logic"
	"final/models"
	"final/util"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func main() {
	rm := logic.NewRoomManager()

	http.HandleFunc(constants.DEFAULTROUTE, func(w http.ResponseWriter, r *http.Request) {
		handleConnection(rm, w, r)
	})

	fmt.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(constants.SERVERPORT, nil))
}

func handleConnection(rm *logic.RoomManager, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	clientID := util.GenerateUniqueID()
	rm.RegisterClient(conn, clientID)

	defer rm.HandleDisconnect(conn)

	fmt.Printf("New connection: %s\n", clientID)

	listenLoop(rm, conn, clientID)
}

func listenLoop(rm *logic.RoomManager, conn *websocket.Conn, clientID string) {
	for {
		_, messageBytes, err := conn.ReadMessage()
		if err != nil {
			log.Printf("Client %s disconnected: %v\n", clientID, err)
			break
		}

		var msg models.Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			log.Printf("Invalid JSON from %s: %v\n", clientID, err)
			continue
		}

		routeMessage(rm, conn, clientID, msg)
	}
}

func routeMessage(rm *logic.RoomManager, conn *websocket.Conn, clientID string, msg models.Message) {
	switch msg.Type {
	case constants.MessageTypeFindMatch:
		rm.HandleFindMatch(conn, clientID)
	case constants.MessageTypeMakeMove:
		rm.HandleMove(conn, msg)
	case constants.MessageTypeForfeit:
		rm.HandleForfeit(conn)
	default:
		log.Printf("Unknown message type: %s\n", msg.Type)
	}
}
