package main

import (
	"Redfish/Resource"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func customProtoJsonMarshal(msg proto.Message) []byte {
	customJson := protojson.MarshalOptions{
		CustomEnumHandler: func(vd protoreflect.EnumValueDescriptor) string {
			return proto.GetExtension(vd.Options(), Resource.E_JsonName).(*Resource.EnumJsonName).Name
		},
	}
	body, err := customJson.Marshal(msg)
	if err != nil {
		panic("Protojson failed to marshal provided message!")
	}

	return body
}

func loadStructObjects() {
	json.Unmarshal(customProtoJsonMarshal(&demoServiceRootProto), &demoServiceRootObj)
	json.Unmarshal(customProtoJsonMarshal(&demoAccountServiceProto), &demoAccountServiceObj)
	json.Unmarshal(customProtoJsonMarshal(&demoManagerProto), &demoManagerObj)
	json.Unmarshal(customProtoJsonMarshal(&demoSystemProto), &demoSystemObj)
	json.Unmarshal(customProtoJsonMarshal(&demoMemoryProto), &demoMemoryObj)
}

func restServer(port uint, useHTTPS bool, testName string) {
	// Handle exit gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Initialize objects with data derived from proto messages, but stored
	// in simple go structs which play nice with standard library marshal/unmarshal
	loadStructObjects()

	// Listening address, 0.0.0.0:port
	addr := fmt.Sprintf(":%d", port)

	// Initialize OTel if endpoint is specified
	var otelShutdown func(context.Context) error
	var err error
	if otelEndpoint != "" {
		otelShutdown, err = setupOTelSDK(ctx, "redfish-rest-server", testName)
		if err != nil {
			panic("Failed to initialize OTel SDK!")
		}
		defer func() {
			err = errors.Join(err, otelShutdown(context.Background()))
		}()
	} else {
		slog.Info("OpenTelemetry disabled (empty endpoint)")
	}

	// URIs to return an empty 200 response on
	ignoredPaths := []string{
		"/favicon.ico",
		"/.well-known/appspecific/com.chrome.devtools.json",
	}

	// HTTP handler. Marshal and serve protobuf messages as json
	// Uses the standard library json encode/decode.
	handler := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		slog.Debug("Incoming request", "headers", request.Header)
		ctx := request.Context()

		// Get the current span (only if OpenTelemetry is enabled)
		// if otelEndpoint != "" {
		// 	if span := trace.SpanFromContext(ctx); span.SpanContext().IsValid() {
		// 		slog.Debug("Server trace ID", "traceID", span.SpanContext().TraceID().String())
		// 	} else {
		// 		slog.Debug("Span not found!")
		// 	}
		// }

		// If root URI, redirect to redfish base
		if request.RequestURI == "/" {
			slog.Info("Redirecting / to /redfish/v1")
			http.Redirect(response, request, "/redfish/v1", http.StatusMovedPermanently)
			return
		}
		// Bail early on irrelevant requests
		if slices.Contains(ignoredPaths, request.RequestURI) {
			return
		}

		// This is the marshalling we want to time
		var marshalSpan trace.Span

		if otelEndpoint != "" {
			_, marshalSpan = tracer.Start(ctx, "ServerMarshal")
		}

		// Return the associated object as JSON
		// using the default Go JSON library
		var body []byte
		var err error
		switch request.RequestURI {
		case "/redfish/v1/":
			body, err = json.Marshal(demoServiceRootObj)
		case "/redfish/v1/AccountService":
			body, err = json.Marshal(demoAccountServiceObj)
		case "/redfish/v1/Managers/BMC":
			body, err = json.Marshal(demoManagerObj)
		case "/redfish/v1/Systems/437XR1138R2":
			body, err = json.Marshal(demoSystemObj)
		case "/redfish/v1/Systems/437XR1138R2/Memory/DIMM1":
			body, err = json.Marshal(demoMemoryObj)
		}

		if marshalSpan != nil {
			marshalSpan.End()
		}
		if err != nil {
			slog.Error("Failed to marshal proto message into JSON!", "error", err)
		} else {
			// Measuring of body and headers handled by otelhttp
			response.Write(body)
		}

		// slog.Debug("Served page", "uri", request.RequestURI, "protocol", request.Proto)
	})

	// Conditionally wrap with OpenTelemetry instrumentation
	var otelHandler http.Handler
	var h2cHandler http.Handler

	if otelEndpoint != "" {
		otelHandler = otelhttp.NewHandler(handler, "REST-Server")
	}

	// Only use h2c (HTTP/2 Cleartext) for non-HTTPS connections
	if !useHTTPS && otelHandler != nil {
		h2cHandler = h2c.NewHandler(otelHandler, &http2.Server{})
	} else if !useHTTPS {
		h2cHandler = h2c.NewHandler(handler, &http2.Server{})
	}

	// Http server (calls->) H2C Wrapper (wraps->) otelWrapper (wraps->) handler function
	// Only necessary wrappers/handlers are used
	// Configure the actual HTTP server
	var server http.Server
	if h2cHandler != nil {
		server = http.Server{
			Addr:    addr,
			Handler: h2cHandler,
		}
	} else if otelHandler != nil {
		server = http.Server{
			Addr:    addr,
			Handler: otelHandler,
		}
	} else {
		server = http.Server{
			Addr:    addr,
			Handler: handler,
		}
	}

	srvError := make(chan error, 1)

	slog.Info("Starting HTTP/2 capable server", "address", "localhost"+addr)
	go func() {
		if useHTTPS {
			certFile := filepath.Join(certPath, "cert.pem")
			keyFile := filepath.Join(certPath, "key.pem")
			srvError <- server.ListenAndServeTLS(certFile, keyFile)
		} else {
			srvError <- server.ListenAndServe()
		}
	}()

	select {
	case err = <-srvError:
		if err != nil {
			slog.Error("Server failed to start", "error", err)
		}
		return

	case <-ctx.Done():
		stop()
	}

	if err := server.Shutdown(context.Background()); err != nil {
		slog.Error("Server shutdown failed", "error", err)
	}
}
