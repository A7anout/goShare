package main

import (
	"bufio"
	"fmt"
	"net"
)

func handleClient(conn net.Conn) {
	defer func() {
		conn.Close()
		delete(clients, conn)
	}()

	reader := bufio.NewReader(conn)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Client disconnected:", conn.RemoteAddr().String())
			return
		}
		// show sent message in the server log
		formatted := fmt.Sprintf("[%s] %s", conn.RemoteAddr(), msg)
		// broadcast to all other clients
		broadcastMessage(conn, formatted)
	}
}
