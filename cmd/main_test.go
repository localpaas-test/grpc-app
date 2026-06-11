package main

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	pb "github.com/localpaas-test/grpc-app/proto-gen"
)

func TestHealthCheck(t *testing.T) {
	// --- 1. Setup Test Server ---
	// Listen on a random free port (port 0)
	lis, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}

	// Create server and register services (mimic your main function)
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})

	// Create and register health server
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, healthServer)

	// Set Status to SERVING
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus(pb.Greeter_ServiceDesc.ServiceName, grpc_health_v1.HealthCheckResponse_SERVING)

	// Run server in a goroutine so the test can continue
	go func() {
		if err := s.Serve(lis); err != nil {
			// We might get an error when we Stop() the server, which is expected
			return
		}
	}()
	defer s.Stop() // Ensure server shuts down when test ends

	// --- 2. Create Client to Test ---
	// specific dial options to connect to the test listener
	conn, err := grpc.NewClient(
		lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	healthClient := grpc_health_v1.NewHealthClient(conn)

	// --- 3. Execute Checks ---
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Scenario A: Check overall server health (empty string)
	resp, err := healthClient.Check(ctx, &grpc_health_v1.HealthCheckRequest{Service: ""})
	if err != nil {
		t.Fatalf("Health check failed: %v", err)
	}

	if resp.Status != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("Expected SERVING, got %v", resp.Status)
	}

	// Scenario B: Check specific Greeter service health
	resp, err = healthClient.Check(ctx, &grpc_health_v1.HealthCheckRequest{Service: pb.Greeter_ServiceDesc.ServiceName})
	if err != nil {
		t.Fatalf("Greeter service health check failed: %v", err)
	}

	if resp.Status != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("Expected Greeter to be SERVING, got %v", resp.Status)
	}
}
