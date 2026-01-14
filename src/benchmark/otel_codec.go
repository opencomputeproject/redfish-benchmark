package main

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/mem"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/protoadapt"
)

// Name is the name registered for our instrumented proto codec
const OTelProtoCodecName = "otel-proto"

func init() {
	// Register our custom codec which will override the default proto codec
	encoding.RegisterCodecV2(&otelProtoCodecV2{})
}

// otelProtoCodecV2 is a CodecV2 implementation that wraps protobuf marshal/unmarshal
// with OpenTelemetry spans for performance measurement. It must have a marshal and unmarshal function
// implemented on it. This implementation requires a patched version of the library, provided as
// `ctxpatch.patch`, to pass request context all the way into this function to make OpenTelemetry spans work
type otelProtoCodecV2 struct{}

func (c *otelProtoCodecV2) Marshal(ctx context.Context, v any) (data mem.BufferSlice, err error) {
	// Start OpenTelemetry span for marshalling
	_, span := tracer.Start(ctx, "grpc.marshal")
	defer span.End()

	// Convert to proto message (same logic as default codec)
	vv := messageV2Of(v)
	if vv == nil {
		err = fmt.Errorf("proto: failed to marshal, message is %T, want proto.Message", v)
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "invalid_message_type"))
		return nil, err
	}

	// Marshal using the same logic as the default proto codec
	// Reference grpc-go/encoding/proto/proto.go
	size := proto.Size(vv)
	if mem.IsBelowBufferPoolingThreshold(size) {
		buf, marshalErr := proto.Marshal(vv)
		if marshalErr != nil {
			span.RecordError(marshalErr)
			span.SetAttributes(attribute.String("error", "marshal_failed"))
			return nil, marshalErr
		}
		data = append(data, mem.SliceBuffer(buf))
	} else {
		pool := mem.DefaultBufferPool()
		buf := pool.Get(size)
		if _, marshalErr := (proto.MarshalOptions{}).MarshalAppend((*buf)[:0], vv); marshalErr != nil {
			pool.Put(buf)
			span.RecordError(marshalErr)
			span.SetAttributes(attribute.String("error", "marshal_append_failed"))
			return nil, marshalErr
		}
		data = append(data, mem.NewBuffer(buf, pool))
	}

	// Record timing and size metrics
	span.SetAttributes(
		attribute.Int("proto.size_bytes", size),
		attribute.String("proto.message_type", string(vv.ProtoReflect().Descriptor().FullName())),
	)

	return data, nil
}

func (c *otelProtoCodecV2) Unmarshal(ctx context.Context, data mem.BufferSlice, v any) (err error) {
	// Start OpenTelemetry span for unmarshal
	_, span := tracer.Start(ctx, "grpc.unmarshal")
	defer span.End()

	// Convert to proto message (same logic as default codec)
	// Reference grpc-go/encoding/proto/proto.go
	vv := messageV2Of(v)
	if vv == nil {
		err = fmt.Errorf("failed to unmarshal, message is %T, want proto.Message", v)
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", "invalid_message_type"))
		return err
	}

	// Unmarshal using the same logic as the default proto codec
	buf := data.MaterializeToBuffer(mem.DefaultBufferPool())
	defer buf.Free()

	unmarshalErr := proto.Unmarshal(buf.ReadOnlyData(), vv)
	if unmarshalErr != nil {
		span.RecordError(unmarshalErr)
		span.SetAttributes(attribute.String("error", "unmarshal_failed"))
		return unmarshalErr
	}

	// Record timing and size metrics
	span.SetAttributes(
		attribute.Int("proto.size_bytes", len(buf.ReadOnlyData())),
		attribute.String("proto.message_type", string(vv.ProtoReflect().Descriptor().FullName())),
	)

	return nil
}

func (c *otelProtoCodecV2) Name() string {
	return OTelProtoCodecName
}

// messageV2Of converts interface{} to proto.Message - copied from grpc-go proto codec
func messageV2Of(v any) proto.Message {
	switch v := v.(type) {
	case protoadapt.MessageV1:
		return protoadapt.MessageV2Of(v)
	case protoadapt.MessageV2:
		return v
	}
	return nil
}
