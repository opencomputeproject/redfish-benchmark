package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"

	"GenericRPC"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/anypb"
)

type genericServer struct {
	GenericRPC.UnimplementedGenericResourceServiceServer
}

// Main callback. Given request w/ id, look up proto message, send as response
func (s *genericServer) GetResource(_ context.Context, in *GenericRPC.GetResourceRequest) (*GenericRPC.GetResourceResponse, error) {
	// slog.debug("Received generic request", "id", in.GetId())

	// Look up the resource in the demoObjects map
	resource, exists := demoObjectsProtobuf[in.GetId()]
	if !exists {
		return nil, fmt.Errorf("resource not found: %s", in.GetId())
	}

	// Convert the resource to gRPC 'Any' type
	anyResource, err := anypb.New(resource)
	if err != nil {
		return nil, fmt.Errorf("failed to convert resource to Any: %v", err)
	}

	return &GenericRPC.GetResourceResponse{
		Resource:     anyResource,
		ResourceType: in.GetId(),
	}, nil
}

func grpcServer(port uint, useHTTPS bool, testName string) {
	// Handle exit gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Listening address, 0.0.0.0:port
	addr := fmt.Sprintf(":%d", port)

	// Initialize OTel (only if endpoint is specified)
	var otelShutdown func(context.Context) error
	if otelEndpoint != "" {
		var err error
		otelShutdown, err = setupOTelSDK(ctx, "redfish-grpc-server", testName)
		if err != nil {
			panic("Failed to initialize OTel SDK!")
		}
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()
	} else {
		slog.Info("OpenTelemetry disabled (empty endpoint)")
	}

	// Create listener object, not yet started
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("Server failed to open listener", "error", err)
		os.Exit(1)
	}

	// Configure server options
	opts := []grpc.ServerOption{
		// grpc.StatsHandler(&Handler{}),
	}

	// Only add OpenTelemetry stats handler if endpoint is configured
	if otelEndpoint != "" {
		opts = append(opts,
			grpc.StatsHandler(otelgrpc.NewServerHandler()),
			grpc.ForceServerCodecV2(encoding.GetCodecV2(OTelProtoCodecName)),
		)
	}

	if useHTTPS {
		tlsCredentials, err := loadTLSCredentials()
		if err != nil {
			panic("Unable to load TLS credentials!")
		}
		opts = append(opts, grpc.Creds(tlsCredentials))
	}

	grpcServer := grpc.NewServer(opts...)

	// Enable Reflection (proto discovery)
	reflection.Register(grpcServer)

	// Register RPC function
	GenericRPC.RegisterGenericResourceServiceServer(grpcServer, &genericServer{})

	// Start the server
	srvError := make(chan error, 1)
	go func() {
		slog.Info("Server listening", "address", lis.Addr())
		srvError <- grpcServer.Serve(lis)
	}()

	select {
	case err = <-srvError:
		if err != nil {
			slog.Error("Server error", "error", err)
		}
		return

	case <-ctx.Done():
		slog.Info("Shutdown signal received, stopping server...")
		grpcServer.GracefulStop()

		// Wait for server to finish shutting down
		<-srvError
		slog.Info("Server stopped gracefully")
	}
}

func loadTLSCredentials() (credentials.TransportCredentials, error) {
	certFile := filepath.Join(certPath, "cert.pem")
	keyFile := filepath.Join(certPath, "key.pem")
	serverCert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, err
	}

	tlsConfig := tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.NoClientCert,
	}

	return credentials.NewTLS(&tlsConfig), nil
}
