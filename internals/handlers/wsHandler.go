package handlers

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// WebSocket upgrader: μετατρέπει ένα HTTP request σε WebSocket σύνδεση.
// CheckOrigin: επιτρέπουμε όλα τα origins για να μην μπλέξεις με CORS τώρα.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Simple hub: κρατάει όλους τους clients και κάνει broadcast σε όλους.
var (
	wsClients   = make(map[*websocket.Conn]bool)
	wsBroadcast = make(chan []byte)
)

// init τρέχει αυτόματα όταν φορτώνεται το package handlers.
// Εδώ ξεκινάμε ένα goroutine που ακούει στο wsBroadcast και στέλνει σε όλους.
func init() {
	go wsHandleMessages()
}

// WebSocketHandler: handler για τη διαδρομή /ws
func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	// Αναβάθμιση της σύνδεσης σε WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v\n", err)
		return
	}
	defer conn.Close()

	// Προσθέτουμε τον client στο map
	wsClients[conn] = true
	log.Println("New WebSocket client connected")

	// Loop: διαβάζουμε μηνύματα από τον client
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Printf("WebSocket read error: %v\n", err)
			delete(wsClients, conn)
			break
		}

		// Ό,τι μήνυμα λαμβάνουμε, το στέλνουμε στο broadcast channel
		wsBroadcast <- msg
	}
}

// wsHandleMessages: ακούει στο wsBroadcast και στέλνει σε όλους τους clients
func wsHandleMessages() {
	for {
		msg := <-wsBroadcast

		for client := range wsClients {
			if err := client.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Printf("WebSocket write error: %v\n", err)
				client.Close()
				delete(wsClients, client)
			}
		}
	}
}
