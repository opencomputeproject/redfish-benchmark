package main

import (
	"GenericRPC"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/stats"
)

func grpcClient(target string, settings benchmarkParameters, https bool, testName string, resourceType string) {
	// Handle exit gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Export TLS keys for packet capture
	f, err := os.OpenFile("/tmp/keys", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		slog.Error("Failed to open keys file", "error", err)
		panic(err)
	}
	defer f.Close()

	// Create group to wait on later
	var wg sync.WaitGroup
	wg.Add(int(settings.clientThreads))

	// Initialize OTel (only if endpoint is specified)
	var otelShutdown func(context.Context) error
	if otelEndpoint != "" {
		var err error
		otelShutdown, err = setupOTelSDK(ctx, "redfish-grpc-client", testName)
		if err != nil {
			slog.Error("Failed to initialize OTel SDK", "error", err)
			panic("Failed to initialize OTel SDK!")
		}
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()
	} else {
		slog.Info("OpenTelemetry disabled (empty endpoint)")
	}

	// Make gRPC connection options
	var opts []grpc.DialOption

	if https {
		tlsCredentials, err := loadClientTLSCredentials(f)
		if err != nil {
			slog.Error("Unable to load TLS credentials", "error", err)
			panic("Unable to load TLS credentials!")
		}
		opts = append(opts, grpc.WithTransportCredentials(tlsCredentials))
	} else {
		opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	// opts = append(opts, grpc.WithStatsHandler(&Handler{}))

	// Only add OpenTelemetry stats handler if endpoint is configured
	if otelEndpoint != "" {
		opts = append(opts,
			grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
			grpc.WithDefaultCallOptions(grpc.ForceCodecV2(encoding.GetCodecV2(OTelProtoCodecName))),
		)

	}

	startTime := time.Now()

	// For each thread
	var totalCount atomic.Int64
	for cID := 0; cID < settings.clientThreads; cID++ {
		go func(cID int) {
			defer wg.Done()
			threadStartTime := time.Now()

			// Each thread creates its own connection and client
			threadConn, err := grpc.NewClient(target, opts...)
			if err != nil {
				slog.Error("Failed to create gRPC client object for thread", "thread_id", cID, "error", err)
				return
			}
			defer threadConn.Close()

			// Each thread makes a new "client" on its own connection
			client := GenericRPC.NewGenericResourceServiceClient(threadConn)

			// Determine if we're running for iterations or duration
			if settings.clientDuration > 0 {
				// Duration-based benchmarking
				deadline := threadStartTime.Add(settings.clientDuration)
				requestCount := 0
				for time.Now().Before(deadline) {
					// Check if context was cancelled (interrupt signal)
					if ctx.Err() != nil {
						slog.Info("Thread interrupted by signal", "thread_id", cID)
						break
					}
					makeRequestGRPC(&client, ctx, resourceType)
					requestCount++
				}
				slog.Info("Thread completed",
					"thread_id", cID,
					"requests_made", requestCount,
					"duration", time.Since(threadStartTime))
				totalCount.Add(int64(requestCount))
			} else {
				// Iteration-based benchmarking
				var reqID int
				for reqID = 0; reqID < settings.clientIterations; reqID++ {
					// Check if context was cancelled (interrupt signal)
					if ctx.Err() != nil {
						slog.Info("Thread interrupted by signal", "thread_id", cID)
						break
					}
					makeRequestGRPC(&client, ctx, resourceType)
				}
				slog.Info("Thread completed",
					"thread_id", cID,
					"requests_made", reqID+1,
					"duration", time.Since(threadStartTime))
				totalCount.Add(int64(reqID + 1))
			}
		}(cID)
	}

	wg.Wait()
	totalDuration := time.Since(startTime)
	slog.Info("Total stats for all client threads", "duration", totalDuration, "totalRequests", totalCount.Load())
}

func makeRequestGRPC(client *GenericRPC.GenericResourceServiceClient, incomingContext context.Context, resourceType string) {
	ctx := incomingContext

	// Only use OpenTelemetry if endpoint is configured
	if otelEndpoint != "" {
		var outerSpan trace.Span
		ctx, outerSpan = tracer.Start(incomingContext, "makeRequestgRPC")
		defer outerSpan.End()
	}

	// Check if context is already cancelled
	if ctx.Err() != nil {
		// slog.debug("gRPC request cancelled before starting", "error", ctx.Err())
		return
	}

	// Call the GetResource method which makes the actual request
	_, err := (*client).GetResource(
		ctx,
		&GenericRPC.GetResourceRequest{
			Id: resourceType, // Use the resource type as the ID (e.g., "/redfish/v1/AccountService")
		},
	)

	// respStr, _ := protojson.MarshalOptions{Indent: "  "}.Marshal(resp)
	// println(string(respStr))

	// Record the request in metrics
	status := "success"
	if err != nil {
		status = "error"
	}
	countRequest(ctx, "grpc", status)

	if err != nil {
		// Check if error is due to context cancellation
		if ctx.Err() != nil {
			// slog.debug("gRPC request cancelled", "error", ctx.Err())
			return
		}
		slog.Error("Error calling GetAccountService", "error", err)
		return
	}
}

// Below is now unused! Adds additional event markers to gRPC Spans, but has significant
// Performance impact on gRPC. Useful for debugging, not for benchmarking

// Implement the Handler struct to meet the requirements of gRPC's stats.Handler
// These callbacks are responsible for adding events to the main span
// Marshal/unmarshal spans happen inside otel_codec.go
// Referenced grpc/grpc-go/blob/master/examples/features/stats_monitoring/statshandler/handler.go
type Handler struct{}
type connStatCtxKey struct{}
type rpcStatCtxKey struct{}

func (st *Handler) TagConn(ctx context.Context, stat *stats.ConnTagInfo) context.Context {
	// // slog.debug("[TagConn]", "stat", stat)
	// Add information about the gRPC connection to the request context
	return context.WithValue(ctx, connStatCtxKey{}, stat)
}

func (sh *Handler) TagRPC(ctx context.Context, stat *stats.RPCTagInfo) context.Context {
	// // slog.debug("[TagRPC]", "stat", stat)
	// Add information about the RPC to the request context
	return context.WithValue(ctx, rpcStatCtxKey{}, stat)
}

func (sh *Handler) HandleConn(ctx context.Context, stat stats.ConnStats) {
	// var rAddr net.Addr
	// Retrieve information about the gRPC connection from the request context
	// if s, ok := ctx.Value(connStatCtxKey{}).(*stats.ConnTagInfo); ok {
	// rAddr = s.RemoteAddr
	// }

	if stat.IsClient() {
		// // slog.debug("[HandleConn]", "serverAddr", rAddr, "stat", stat)
	} else {
		// // slog.debug("[HandleConn]", "clientAddr", rAddr, "stat", stat)
	}
}

func (sh *Handler) HandleRPC(ctx context.Context, stat stats.RPCStats) {
	// var sMethod string
	// Retrieve information about the RPC from the request context
	// if s, ok := ctx.Value(rpcStatCtxKey{}).(*stats.RPCTagInfo); ok {
	// sMethod = filepath.Base(s.FullMethodName)
	// }

	// var cAddr net.Addr
	// for gRPC clients, key connStatCtxKey{} will not be present in HandleRPC's context.
	// if s, ok := ctx.Value(connStatCtxKey{}).(*stats.ConnTagInfo); ok {
	// cAddr = s.RemoteAddr
	// }

	// if stat.IsClient() {
	// slog.debug("[HandleRPC]", "serverMethod", sMethod, "statType", fmt.Sprintf("%T", stat))
	// } else {
	// slog.debug("[HandleRPC]", "clientAddr", cAddr, "statType", fmt.Sprintf("%T", stat))
	// }

	rpcSpan := trace.SpanFromContext(ctx)
	if rpcSpan == nil {
		return
	}

	// Determine if this is client or server side
	prefix := "server"
	if stat.IsClient() {
		prefix = "client"
	}

	switch s := stat.(type) {
	case *stats.Begin:
		// Begin contains stats for the start of an RPC attempt
		rpcSpan.AddEvent(prefix + "_rpc_begin")
	case *stats.OutHeader:
		// OutHeader contains stats about header transmission
		rpcSpan.AddEvent(prefix + "_header_sent")
	case *stats.OutPayload:
		// OutPayload contains stats about an outgoing payload
		rpcSpan.AddEvent(prefix + "_payload_sent")
		rpcSpan.SetAttributes(attribute.Int("grpc.request_size_bytes", int(s.Length)))
	case *stats.InHeader:
		// InHeader contains stats about header reception
		rpcSpan.AddEvent(prefix + "_header_received")
	case *stats.InTrailer:
		// InTrailer contains stats about trailer reception
		rpcSpan.AddEvent(prefix + "_trailer_received")
	case *stats.InPayload:
		// InPayload contains stats about an incoming payload
		rpcSpan.AddEvent(prefix + "_payload_received")
		rpcSpan.SetAttributes(attribute.Int("grpc.response_size_bytes", int(s.Length)))
	case *stats.End:
		// End contains stats about RPC completion
		rpcSpan.AddEvent(prefix + "_rpc_end")
	case *stats.OutTrailer:
		// OutTrailer contains stats about trailer transmission
		rpcSpan.AddEvent(prefix + "_trailer_sent")
	case *stats.PickerUpdated:
		// PickerUpdated indicates that the LB policy provided a new picker while the RPC was waiting for one
		rpcSpan.AddEvent(prefix + "_picker_updated")
	}
}

func loadClientTLSCredentials(keyFile *os.File) (credentials.TransportCredentials, error) {
	certFile := filepath.Join(certPath, "cert.pem")
	pemServerCA, err := os.ReadFile(certFile)
	if err != nil {
		slog.Error("Failed to read server CA certificate", "error", err)
		return nil, err
	}

	certPool := x509.NewCertPool()
	if !certPool.AppendCertsFromPEM(pemServerCA) {
		slog.Error("Failed to add server CA's certificate")
		return nil, fmt.Errorf("failed to add server CA's certificate")
	}

	// Configure TLS with key logging for packet capture
	config := &tls.Config{
		RootCAs:      certPool,
		KeyLogWriter: keyFile,
	}

	return credentials.NewTLS(config), nil
}
