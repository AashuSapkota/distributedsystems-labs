package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/AashuSapkota/distributedsystems-labs/01-rpc/grpc-rpc/calculator"
)

func main() {
	// Dial establishes a connection to the gRPC server.
	// insecure.NewCredentials() skips TLS — fine for local dev, never for production.
	conn, err := grpc.NewClient("localhost:9002", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := pb.NewCalculatorClient(conn)

	// context.WithTimeout sets a deadline for the call — if the server
	// doesn't respond in time, the call fails instead of hanging forever.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	addResp, err := client.Add(ctx, &pb.CalculateRequest{A: 4, B: 7})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Add(4, 7) → %d\n", addResp.Result)

	mulResp, err := client.Multiply(ctx, &pb.CalculateRequest{A: 3, B: 6})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Multiply(3, 6) → %d\n", mulResp.Result)
}
