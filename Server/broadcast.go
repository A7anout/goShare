package main

import (
	"fmt"
	"net"
)

func broadcastMessage(sender net.Conn, msg string) {
	for conn := range clients {
		if conn != sender {
			fmt.Fprint(conn, msg)
		}
	}
}
