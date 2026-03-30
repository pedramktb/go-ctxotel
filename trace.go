package ctxotel

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

type traceProviderCtxKey struct{}

// NewTracerProviderCtx returns a new context with a new TracerProvider.
func NewTracerProviderCtx(ctx context.Context, opts ...tracesdk.TracerProviderOption) context.Context {
	return context.WithValue(ctx, traceProviderCtxKey{}, trace.TracerProvider(tracesdk.NewTracerProvider(opts...)))
}

// TracerProviderFromCtx returns the TracerProvider from context if it exists,
// otherwise it returns the global TracerProvider.
func TracerProviderFromCtx(ctx context.Context) trace.TracerProvider {
	if tp, ok := ctx.Value(traceProviderCtxKey{}).(trace.TracerProvider); ok {
		return tp
	}
	return otel.GetTracerProvider()
}

// EndSpan ends the span, and if err points to a non-nil error it records the
// error and sets the span status to Error. Intended to be used with a named
// return error as a drop-in replacement for defer span.End():
//
//	func doWork(ctx context.Context) (err error) {
//	    ctx, span := tracer.Start(ctx, "doWork")
//	    defer ctxotel.EndSpan(span, &err)
//	    ...
//	}
func EndSpan(span trace.Span, err *error) {
	if err != nil && *err != nil {
		span.RecordError(*err)
		span.SetStatus(codes.Error, (*err).Error())
	}
	span.End()
}
