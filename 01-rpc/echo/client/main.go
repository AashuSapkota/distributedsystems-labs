package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	// Dial opens a TCP connection to the server
	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// os.Stdin lets us read what the user types in the terminal
	stdinReader := bufio.NewReader(os.Stdin)
	connReader := bufio.NewReader(conn)

	for {
		fmt.Println("> =")
		text, _ := stdinReader.ReadString('\n')

		// Send what the user typed to the server
		conn.Write([]byte(text))

		// Read the servers schoed response
		response, err := connReader.ReadString('\n')
		if err != nil {
			fmt.Println("Server closed connection")
			return
		}
		fmt.Println("Echo: ", response)
	}
}