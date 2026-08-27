package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"net"
	"strconv"
	"framed-rpc/shared"
)

func main() {
	listener, err := net.Listen("tcp", ":9001")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	
	fmt.Println("RPC server listening on :9001")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	for {
		// Read one full framed message (raw bytes)
		payload, err := shared.ReadFrame(conn)
		if err != nil {
			fmt.Println("Client disconnected:", conn.RemoteAddr())
			return
		}

		// Decode the bytes into a Request struct using gob.
		var req shared.Request
		decoder := gob.NewDecoder(bytes.NewReader(payload))
		if err := decoder.Decode(&req); err != nil {
			log.Println("decode error:", err)
			continue
		}

		fmt.Printf("Received request: %s(%v)\n", req.Method, req.Args)

		// Executre the "remote" call.
		resp := execute(req)

		// Encode the response struct back into bytes
		var buf bytes.Buffer
		encoder := gob.NewEncoder(&buf)
		if err := encoder.Encode(resp); err != nil {
			log.Println("encode error:", err)
			continue
		}

		// Send it back, length-prefixed
		if err := shared.WriteFrame(conn, buf.Bytes()); err!= nil {
			log.Println("write error:", err)
			return
		}
	}
}

// execute is our tiny "RPC dispatch table" - it maps method names to actual logic.
func execute(req shared.Request) shared.Response {
	switch req.Method {
		case "Add":
			if len(req.Args) != 2 {
				return shared.Response{Error: "Add requires exactly 2 args"}
			}
			a, _ := strconv.Atoi(req.Args[0])
			b, _ := strconv.Atoi(req.Args[1])
			return shared.Response{Result: a + b}
		case "Multiply":
			if len(req.Args) != 2 {
				return shared.Response{Error: "Multiply requires exactly 2 args"}
			}
			a, _ := strconv.Atoi(req.Args[0])
			b, _ := strconv.Atoi(req.Args[1])
			return shared.Response{Result: a * b}
		default:
			return shared.Response{Error: fmt.Sprintf("Unknown method: %s", req.Method)}
	}
}
