package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptrace"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/httptrace/otelhttptrace"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func restClient(target string, settings benchmarkParameters, requestHTTP2 bool, testName string) {
	// Handle exit gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Export TLS keys for packet capture
	f, err := os.OpenFile("/tmp/keys", os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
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
		otelShutdown, err = setupOTelSDK(ctx, "redfish-rest-client", testName)
		if err != nil {
			panic("Failed to initialize OTel SDK!")
		}
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()
	} else {
		slog.Info("OpenTelemetry disabled (empty endpoint)")
	}

	// Mark start time for whole test
	startTime := time.Now()

	// For each thread
	var totalCount atomic.Int64
	for cID := 0; cID < settings.clientThreads; cID++ {
		go func(cID int) {
			defer wg.Done()
			threadStartTime := time.Now()

			// Each thread creates its own HTTP client
			client := createHTTPClient(f, settings, requestHTTP2)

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
					// Use the cancellable context for each request
					makeRequestREST(target, &client, ctx, requestHTTP2)
					requestCount++
				}
				slog.Info("Thread completed",
					"thread_id", cID,
					"requests_made", requestCount,
					"duration", time.Since(threadStartTime))
				totalCount.Add(int64(requestCount))
			} else {
				// Iteration-based benchmarking
				for reqID := 0; reqID < settings.clientIterations; reqID++ {
					// Check if context was cancelled (interrupt signal)
					if ctx.Err() != nil {
						slog.Info("Thread interrupted by signal", "thread_id", cID)
						break
					}
					// Use the cancellable context for each request
					makeRequestREST(target, &client, ctx, requestHTTP2)
				}
				slog.Info("Thread completed",
					"thread_id", cID,
					"requests_made", settings.clientIterations,
					"duration", time.Since(threadStartTime))
				totalCount.Add(int64(settings.clientIterations))
			}
		}(cID)
	}

	wg.Wait()
	totalDuration := time.Since(startTime)
	slog.Info("Total stats for all client threads", "duration", totalDuration, "totalRequests", totalCount.Load())

	// Trigger graceful shutdown
	stop()

	// Give a brief moment for the background cleanup goroutine to complete
	time.Sleep(200 * time.Millisecond)
	slog.Info("Shutdown complete")
}

func makeRequestREST(target string, client *http.Client, context context.Context, requestHTTP2 bool) {
	ctx := context
	// var traceID string

	// Only use OpenTelemetry if endpoint is configured
	if otelEndpoint != "" {
		var outerSpan trace.Span
		ctx, outerSpan = tracer.Start(context, "makeRequestREST")
		defer outerSpan.End()
		// traceID = outerSpan.SpanContext().TraceID().String()
	}
	// } else {
	// 	traceID = "no-tracing"
	// }

	// Check if context is already cancelled before making request
	if ctx.Err() != nil {
		slog.Debug("Request cancelled before starting", "error", ctx.Err())
		return
	}

	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		slog.Error("Failed to create request", "error", err)
		return
	}
	req = req.WithContext(ctx)

	// Add headers to encourage keep-alive and connection reuse
	if requestHTTP2 {
		req.Header.Set("Connection", "keep-alive")
		req.Header.Set("Keep-Alive", "timeout=60, max=1000") // Request long-lived connections
	}
	// slog.Debug("Request details", "headers", req.Header, "trace_id", traceID)

	var requestSpan trace.Span
	if otelEndpoint != "" {
		_, requestSpan = tracer.Start(ctx, "ClientRequest")
	}
	resp, err := client.Do(req)

	if requestSpan != nil {
		requestSpan.End()
	}

	// Record the request in metrics
	status := "success"
	if err != nil {
		status = "error"
		slog.Error("Request failed", "error", err)
		countRequest(ctx, "http", status)
		return
	}
	countRequest(ctx, "http", status)
	defer resp.Body.Close()

	// Read the entire response body before decoding
	var readSpan trace.Span
	if otelEndpoint != "" {
		_, readSpan = tracer.Start(ctx, "ClientRead")
	}

	respBody, err := io.ReadAll(resp.Body)

	if readSpan != nil {
		readSpan.End()
	}
	if err != nil {
		slog.Error("Failed to read response body", "error", err)
		return
	}

	// Measure time to unmarshal data
	var unmarshalSpan trace.Span
	if otelEndpoint != "" {
		_, unmarshalSpan = tracer.Start(ctx, "ClientUnmarshal")
	}

	// Given the full body, deserialize it into a map
	// using the default Go JSON library
	switch req.URL.Path {
	case "/redfish/v1/":
		var body demoServiceRootStruct
		err = json.Unmarshal(respBody, &body)
	case "/redfish/v1/AccountService":
		var body demoAccountServiceStruct
		err = json.Unmarshal(respBody, &body)
	case "/redfish/v1/Managers/BMC":
		var body demoManagerStruct
		err = json.Unmarshal(respBody, &body)
	case "/redfish/v1/Systems/437XR1138R2":
		var body demoSystemStruct
		err = json.Unmarshal(respBody, &body)
	case "/redfish/v1/Systems/437XR1138R2/Memory/DIMM1":
		var body demoMemoryStruct
		err = json.Unmarshal(respBody, &body)
	}
	// var body demoSystemStruct
	// err = json.Unmarshal(respBody, &body)

	if unmarshalSpan != nil {
		unmarshalSpan.End()
	}

	if err != nil {
		slog.Error("Failed to unmarshal response", "error", err)
		return
	}
}

func createHTTPClient(keyFile *os.File, settings benchmarkParameters, requestHTTP2 bool) http.Client {
	// Make HTTP Client
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true,
		KeyLogWriter:       keyFile,
	}

	// Set up protocol object to match requested test
	protocols := new(http.Protocols)
	protocols.SetHTTP1(!requestHTTP2)
	protocols.SetHTTP2(requestHTTP2)
	protocols.SetUnencryptedHTTP2(requestHTTP2)

	// Create the underlying transport with protocol-specific optimizations
	transport := &http.Transport{
		TLSClientConfig:   tlsConfig,
		ForceAttemptHTTP2: requestHTTP2,
		Protocols:         protocols,

		// Ensure some common sense settings are enabled
		DisableKeepAlives:  false,
		DisableCompression: false,

		// Additional optimizations
		ResponseHeaderTimeout: 10 * time.Second, // Timeout for server response headers
		ExpectContinueTimeout: 1 * time.Second,  // Timeout for 100-continue responses
		TLSHandshakeTimeout:   10 * time.Second, // TLS handshake timeout
	}

	// Configure connection pools based on protocol - since each thread has its own client,
	// we can use smaller connection pools per client
	if requestHTTP2 {
		// HTTP/2 optimizations: Single connection, rely on multiplexing
		transport.MaxIdleConns = 1
		transport.MaxIdleConnsPerHost = 1
		transport.MaxConnsPerHost = 1
		transport.IdleConnTimeout = 60 * time.Second
	} else {
		// HTTP/1.1 optimizations: Use browser-default connection count per client
		transport.MaxIdleConns = 10
		transport.MaxIdleConnsPerHost = 10
		transport.MaxConnsPerHost = 10
		transport.IdleConnTimeout = 60 * time.Second
	}

	// Conditionally wrap transport with OTel instrumentation
	var finalTransport http.RoundTripper = transport
	if otelEndpoint != "" {
		// Wrap existing transport with OTel instrumented one
		finalTransport = otelhttp.NewTransport(
			transport,
			otelhttp.WithClientTrace(func(ctx context.Context) *httptrace.ClientTrace {
				return otelhttptrace.NewClientTrace(ctx)
			}),
			otelhttp.WithPropagators(propagation.NewCompositeTextMapPropagator(
				propagation.TraceContext{},
				propagation.Baggage{},
			)),
		)
	}

	return http.Client{
		Transport: finalTransport,
		Timeout:   30 * time.Second, // Add timeout to prevent hanging connections
	}
}
