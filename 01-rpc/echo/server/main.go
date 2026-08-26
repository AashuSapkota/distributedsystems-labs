package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	// net.Listen opens a TCP socket bound to this adress
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err) // prints the error and exists the program
	}
	defer listener.Close() // ensures the listener closes when main() exists

	fmt.Println("Echo sever listening on :9000")

	for {
		// Accept() blocks untill a client connects, then returns a net.Conn
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue // skip the client, keep serving others
		}

		// Handle each client in its own goroutine so multiple clients
		// can be served concurrently instead of one at a time.
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("Client connected:", conn.RemoteAddr())

	// bufio.NewReader wraps the connection so we can read line-by-line
	reader := bufio.NewReader(conn)

	for {
		// ReadString reads until it hits the delimeter byte ('\n' = newline)
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Client disconnected:", conn.RemoteAddr())
			return
		}

		fmt.Println("Received: %s", message)

		// Write the same message back to the client ("echo")
		conn.Write([]byte(message))
	}
}