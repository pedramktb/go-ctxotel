package ctxotel

import (
	"context"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type traceProviderCtxKey struct{}

// NewTracerProviderCtx returns a new context with a new TracerProvider.
func NewTracerProviderCtx(ctx context.Context, opts ...sdktrace.TracerProviderOption) context.Context {
	return context.WithValue(ctx, traceProviderCtxKey{}, trace.TracerProvider(sdktrace.NewTracerProvider(opts...)))
}

// TracerProviderFromCtx returns the TracerProvider from context if it exists,
// otherwise it returns the global TracerProvider.
func TracerProviderFromCtx(ctx context.Context) trace.TracerProvider {
	if tp, ok := ctx.Value(traceProviderCtxKey{}).(trace.TracerProvider); ok {
		return tp
	} else {
		return otel.GetTracerProvider()
	}
}
