package main

import (
	"fmt"
	"net"
)

// server's address
var ip string = "192.168.1.11"
var port int = 8080
var address = fmt.Sprintf("%s:%d", ip, port)

// connected clients
var clients = make(map[net.Conn]bool)

func main() {

	listener, _ := net.Listen("tcp", address)

	fmt.Println("Server started on", address)

	for {
		conn, _ := listener.Accept()
		fmt.Println("Client connected:", conn.RemoteAddr().String())
		// store the client
		clients[conn] = true
		// make a goroutine for each client
		go handleClient(conn)
	}
}
