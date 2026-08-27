package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"net"
	"framed-rpc/shared"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:9001")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Make a couple of "remote calls" to demonstrate the framework.
	callRpc(conn, shared.Request{Method: "Add", Args: []string{"4", "7"}})
	callRpc(conn, shared.Request{Method: "Multiply", Args: []string{"3", "6"}})
	callRpc(conn, shared.Request{Method: "Subtract", Args: []string{"10", "2"}}) // unknown method on purpose
}

func callRpc(conn net.Conn, req shared.Request) {
	// Encode the Request struct into bytes.
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(req); err != nil {
		log.Println("encode error:", err)
		return
	}

	// Send it, length-prefixed.
	if err:= shared.WriteFrame(conn, buf.Bytes()); err != nil {
		log.Println("write error:", err)
		return
	}

	// Read the length-prefixed response.
	payload, err := shared.ReadFrame(conn)
	if err != nil {
		log.Println("read error:", err)
		return
	}

	// Decode it into a Response struct.
	var resp shared.Response
	decoder := gob.NewDecoder(bytes.NewReader(payload))
	if err := decoder.Decode(&resp); err != nil {
		log.Println("decode error:", err)
		return
	}

	if resp.Error != "" {
		fmt.Printf("%s(%v) → error: %s\n", req.Method, req.Args, resp.Error)
	} else {
		fmt.Printf("%s(%v) → result: %v\n", req.Method, req.Args, resp.Result)
	}
}