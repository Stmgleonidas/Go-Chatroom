// client connection

package main

import "github.com/gorilla/websocket"

type Client struct {
	username string
	conn     *websocket.Conn
	send     chan Message
	hub      *Hub
}

// Read message
func (c *Client) read() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		var msg Message
		err := c.conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		msg.Username = c.username
		c.hub.broadcast <- msg
	}
}

// Write message
func (c *Client) write() {
	for msg := range c.send {
		c.conn.WriteJSON(msg)
	}
}
