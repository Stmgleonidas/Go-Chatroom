// users management & broadcasting
package main

import "strings"

// Ορισμός τύπου Hub
type Hub struct {
	clients     map[*Client]bool
	broadcast   chan Message
	register    chan *Client
	unregister  chan *Client
	getUserList chan chan []string
}

func newHub() *Hub {
	return &Hub{
		clients:     make(map[*Client]bool),
		broadcast:   make(chan Message),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		getUserList: make(chan chan []string),
	}
}

// user functions
// username όχι duplicate, login, logout, αποστολή μυνημάτων
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				h.broadcastUserList()
			}

		case message := <-h.broadcast:
			for client := range h.clients {
				client.send <- message
			}
		case client := <-h.register:
			duplicate := false
			for c := range h.clients {
				if c.username == client.username {
					duplicate = true
					break
				}
			}

			if duplicate {
				client.send <- Message{Username: "SYSTEM", Content: "ERROR: Username taken"}
				close(client.send)
			} else {
				h.clients[client] = true
				h.broadcastUserList()
				// ON.JOIN PRINT: user joined chat
				joinMsg := Message{
					Username: "SYSTEM",
					Content:  client.username + " joined the chat",
				}
				for c := range h.clients {
					c.send <- joinMsg
				}
			}
		case requestChan := <-h.getUserList:
			var users []string
			for client := range h.clients {
				users = append(users, client.username)
			}
			requestChan <- users
		}
	}
}

// /users command
func (h *Hub) broadcastUserList() {
	var usernames []string
	for client := range h.clients {
		usernames = append(usernames, client.username)
	}

	listMsg := Message{
		Username: "SYSTEM",
		Content:  "ONLINE USERS: " + strings.Join(usernames, ", "),
	}

	for client := range h.clients {
		client.send <- listMsg
	}
}
