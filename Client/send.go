package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func sendMessage(msg string) {
	fmt.Fprint(conn, "MSG\n")
	fmt.Fprintln(conn, msg)
}

func sendFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	filename := filepath.Base(path)
	size := len(data)
	fmt.Fprint(conn, "FILE\n")
	fmt.Fprintln(conn, filename)
	fmt.Fprintln(conn, size)
	conn.Write(data)
}
