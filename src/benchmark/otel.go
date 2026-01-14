// Majority standard/boilerplate code, referenced otel docs here:
// https://opentelemetry.io/docs/languages/go/getting-started/#initialize-the-opentelemetry-sdk

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/shirou/gopsutil/v4/process"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	otelSdkMetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	otelSdkTrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

var (
	tracer             = otel.Tracer("")
	meter              = otel.Meter("")
	requestsCounter    metric.Int64Counter
	cpuGauge           metric.Float64Gauge
	cpuUserTimeGauge   metric.Float64Gauge
	cpuSystemTimeGauge metric.Float64Gauge
	connectionsGauge   metric.Int64Gauge
)

// setupOTelSDK bootstraps the OpenTelemetry pipeline.
// If it does not return an error, make sure to call shutdown for proper cleanup.
func setupOTelSDK(ctx context.Context, serviceName string, testName string) (shutdown func(context.Context) error, err error) {
	var shutdownFuncs []func(context.Context) error

	// shutdown calls cleanup functions registered via shutdownFuncs.
	// The errors from the calls are joined.
	// Each registered cleanup will be invoked once.
	shutdown = func(ctx context.Context) error {
		var err error
		for _, fn := range shutdownFuncs {
			err = errors.Join(err, fn(ctx))
		}
		shutdownFuncs = nil
		return err
	}

	// handleErr calls shutdown for cleanup and makes sure that all errors are returned.
	handleErr := func(inErr error) {
		err = errors.Join(inErr, shutdown(ctx))
	}

	// Set up propagator.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	// Set up trace provider.
	tracerProvider, err := newTracerProvider(ctx, serviceName, testName)
	if err != nil {
		handleErr(err)
		return
	}
	shutdownFuncs = append(shutdownFuncs, tracerProvider.Shutdown)
	otel.SetTracerProvider(tracerProvider)

	// Set up meter provider.
	meterProvider, err := newMeterProvider(ctx, serviceName, testName)
	if err != nil {
		handleErr(err)
		return
	}
	shutdownFuncs = append(shutdownFuncs, meterProvider.Shutdown)
	otel.SetMeterProvider(meterProvider)

	// Initialize metrics after setting up providers
	err = initializeMetrics()
	if err != nil {
		handleErr(err)
		return
	}

	proc, err := process.NewProcessWithContext(ctx, int32(os.Getpid()))
	if err != nil {
		logger.Error("Unable to get information about process, can't track CPU metrics!")
		return
	}

	// Begin the background CPU Metric collection
	startAsyncGaugeMonitoring(ctx, proc)
	return
}

func newTracerProvider(ctx context.Context, serviceName string, testName string) (*otelSdkTrace.TracerProvider, error) {
	traceClient := otlptracegrpc.NewClient(
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithEndpoint(otelEndpoint),
		otlptracegrpc.WithTimeout(time.Second),
	)
	traceExporter, err := otlptrace.New(ctx, traceClient)
	if err != nil {
		return nil, err
	}
	slog.Info("Successfully created OTel tracer with endpoint", "endpoint", otelEndpoint)
	slog.Info(testName)

	traceResources, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceInstanceID(testName), // Using Instance ID to store test name
		),
	)
	if err != nil {
		return nil, err
	}

	tracerProvider := otelSdkTrace.NewTracerProvider(
		otelSdkTrace.WithSampler(otelSdkTrace.TraceIDRatioBased(1.0/10)), // Sample 1/10th of requests
		otelSdkTrace.WithBatcher(traceExporter),
		otelSdkTrace.WithResource(traceResources),
	)
	return tracerProvider, nil
}

func newMeterProvider(ctx context.Context, serviceName string, testName string) (*otelSdkMetric.MeterProvider, error) {
	metricExporter, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithInsecure(),
		otlpmetricgrpc.WithEndpoint(otelEndpoint),
		otlpmetricgrpc.WithTimeout(time.Second),
	)
	if err != nil {
		return nil, err
	}
	metricResources, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceInstanceID(testName),
		),
	)
	if err != nil {
		return nil, err
	}

	meterProvider := otelSdkMetric.NewMeterProvider(
		otelSdkMetric.WithResource(metricResources),
		otelSdkMetric.WithReader(otelSdkMetric.NewPeriodicReader(metricExporter,
			otelSdkMetric.WithInterval(3*time.Second))),
	)
	return meterProvider, nil
}

// initializeMetrics creates the metric instruments after OTel providers are set up
func initializeMetrics() error {
	var err error
	var metricErr error

	requestsCounter, err = meter.Int64Counter("requests_total", metric.WithUnit("{request}"))
	metricErr = errors.Join(metricErr, err)

	cpuGauge, err = meter.Float64Gauge("redfish_process_cpu_usage")
	metricErr = errors.Join(metricErr, err)

	cpuUserTimeGauge, err = meter.Float64Gauge("redfish_process_cpu_user_time", metric.WithUnit("s"))
	metricErr = errors.Join(metricErr, err)

	cpuSystemTimeGauge, err = meter.Float64Gauge("redfish_process_cpu_system_time", metric.WithUnit("s"))
	metricErr = errors.Join(metricErr, err)

	connectionsGauge, err = meter.Int64Gauge("redfish_process_open_connections", metric.WithUnit("connections"))
	metricErr = errors.Join(metricErr, err)

	return metricErr
}

// countRequest increments the request counter with optional attributes
func countRequest(ctx context.Context, protocol string, status string) {
	if requestsCounter != nil {
		requestsCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.String("protocol", protocol),
				attribute.String("status", status),
			),
		)
	}
}

func startAsyncGaugeMonitoring(ctx context.Context, proc *process.Process) {
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		// Record zero values for all metrics when monitoring ends
		endedAttr := metric.WithAttributes(attribute.Bool("ended", true))
		defer func() {
			cpuGauge.Record(ctx, 0, endedAttr)
			cpuUserTimeGauge.Record(ctx, 0, endedAttr)
			cpuSystemTimeGauge.Record(ctx, 0, endedAttr)
			connectionsGauge.Record(ctx, 0, endedAttr)
		}()

		for {
			select {
			case <-ticker.C:
				submitGaugeValues(ctx, proc)
			case <-ctx.Done():
				return
			}
		}
	}()
}

func submitGaugeValues(ctx context.Context, proc *process.Process) {
	if proc == nil {
		return
	}

	notEndedAttr := metric.WithAttributes(attribute.Bool("ended", false))

	// Get CPU percentage since last call
	currentUsage, err := proc.Percent(0)
	if err != nil {
		slog.Error("Failed to collect CPU Usage percentage!", "error", err)
	} else {
		cpuGauge.Record(ctx, currentUsage, notEndedAttr)
	}

	// Get CPU timing statistics
	times, err := proc.Times()
	if err != nil {
		slog.Error("Failed to collect CPU timing stats!", "error", err)
	} else {

		// logger.Info(fmt.Sprintf("CPU Usage: %f%% CPU Times - User: %f, System: %f", currentUsage, times.User, times.System))

		// Record all CPU timing metrics
		if cpuUserTimeGauge != nil {
			cpuUserTimeGauge.Record(ctx, times.User, notEndedAttr)
		}
		if cpuSystemTimeGauge != nil {
			cpuSystemTimeGauge.Record(ctx, times.System, notEndedAttr)
		}
	}

	// Record active connections
	if connectionsGauge != nil {
		connectionsList, err := proc.Connections()
		if err != nil {
			slog.Error("Failed to collect connection information!", "error", err)
		} else {
			// Track connections by destination
			destinationCounts := make(map[string]int)
			for _, conn := range connectionsList {
				if conn.Raddr.IP != "" {
					destination := fmt.Sprintf("%s:%d", conn.Raddr.IP, conn.Raddr.Port)
					destinationCounts[destination]++
				}
			}

			// Record metrics for each destination
			for destination, count := range destinationCounts {
				connectionsGauge.Record(ctx, int64(count),
					metric.WithAttributes(
						attribute.String("destination", destination),
					),
					notEndedAttr,
				)
			}

			// Also record total connections
			connectionsGauge.Record(ctx, int64(len(connectionsList)),
				metric.WithAttributes(
					attribute.String("destination", "total"),
				),
				notEndedAttr,
			)
		}
	}

}
