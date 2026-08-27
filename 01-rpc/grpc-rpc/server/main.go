package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"

	pb "github.com/AashuSapkota/distributedsystems-labs/01-rpc/grpc-rpc/calculator"
)

// server implements the CalculatorServer interface generated from the .proto file.
// Embedding pb.UnimplementedCalculatorServer future-proofs us if the .proto
// gains new methods later — we won't break the interface contract.
type server struct {
	pb.UnimplementedCalculatorServer
}

// Add implements the Add RPC. Notice: no manual byte parsing, no gob decoding —
// gRPC has already deserialized the request into a typed *pb.CalculateRequest.
func (s *server) Add(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error) {
	fmt.Printf("Received Add(%d, %d)\n", req.A, req.B)
	return &pb.CalculateResponse{Result: req.A + req.B}, nil
}

func (s *server) Multiply(ctx context.Context, req *pb.CalculateRequest) (*pb.CalculateResponse, error) {
	fmt.Printf("Received Multiply(%d, %d)\n", req.A, req.B)
	return &pb.CalculateResponse{Result: req.A * req.B}, nil
}

func main() {
	listener, err := net.Listen("tcp", ":9002")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCalculatorServer(grpcServer, &server{})

	fmt.Println("gRPC server listening on :9002")
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatal(err)
	}
}