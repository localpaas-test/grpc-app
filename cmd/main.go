package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"

	pb "github.com/localpaas-test/grpc-app/proto-gen"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

var (
	port = flag.Int("port", 50051, "The server port")
)

// server is used to implement helloworld.GreeterServer.
type server struct {
	pb.UnimplementedGreeterServer
}

// SayHello implements helloworld.GreeterServer
func (s *server) SayHello(_ context.Context, in *pb.HelloRequest) (*pb.HelloReply, error) {
	log.Printf("Received: %v", in.GetName())
	return &pb.HelloReply{Message: "Hello " + in.GetName()}, nil
}

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})
	healthServer := health.NewServer()

	// 3. Register the Health Server with the gRPC server
	healthpb.RegisterHealthServer(s, healthServer)

	// 4. Set the logic to "SERVING"
	// Setting the status for the empty string "" represents the overall server health.
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	// Optional: You can also set the status for the specific service name.
	// This allows clients to check if specifically the "Greeter" service is up.
	healthServer.SetServingStatus(pb.Greeter_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)

	log.Printf("server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
