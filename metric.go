package ctxotel

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	metricsdk "go.opentelemetry.io/otel/sdk/metric"
)

type meterProviderCtxKey struct{}

// NewMeterProviderCtx returns a new context with a new MeterProvider.
func NewMeterProviderCtx(ctx context.Context, opts ...metricsdk.Option) context.Context {
	return context.WithValue(ctx, meterProviderCtxKey{}, metric.MeterProvider(metricsdk.NewMeterProvider(opts...)))
}

// MeterProviderFromCtx returns the MeterProvider from context if it exists,
// otherwise it returns the global MeterProvider.
func MeterProviderFromCtx(ctx context.Context) metric.MeterProvider {
	if tp, ok := ctx.Value(meterProviderCtxKey{}).(metric.MeterProvider); ok {
		return tp
	} else {
		return otel.GetMeterProvider()
	}
}
