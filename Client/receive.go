package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func receive() {
	reader := bufio.NewReader(conn)
	for {
		typeLine, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Disconnected")
			return
		}
		switch strings.TrimSpace(typeLine) {
		case "MSG":
			msg, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			fmt.Print(msg)
		case "FILE":
			filename, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			sizeStr, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			size, err := strconv.Atoi(strings.TrimSpace(sizeStr))
			if err != nil {
				return
			}
			data := make([]byte, size)
			_, err = io.ReadFull(reader, data)
			if err != nil {
				return
			}
			// save file
			err = os.WriteFile(strings.TrimSpace(filename), data, 0644)
			if err != nil {
				fmt.Println("Error saving file:", err)
			} else {
				fmt.Printf("Received file: %s\n", strings.TrimSpace(filename))
			}
		}
	}
}
