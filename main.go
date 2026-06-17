package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Upgrades: http -> web socket, username validation &client instance
func serverWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "Username Required", http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		username: username,
		conn:     conn,
		send:     make(chan Message, 256),
		hub:      hub,
	}

	hub.register <- client

	go client.write()
	go client.read()
}

// hub, server statics,webSocket route, starts the server
func main() {
	hub := newHub()
	go hub.Run()

	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		// Create a channel to get the list back from the hub
		resp := make(chan []string)
		hub.getUserList <- resp

		// Wait for the hub to return the list
		users := <-resp

		// Encode and send back as JSON
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	})
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serverWs(hub, w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port: ", port)
	http.ListenAndServe(":"+port, nil)
}
