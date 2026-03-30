# ctxotel

ctxotel is a package that aims to provide otel instrumentations through contexts.

### Currently Supported Instrumentations

* TracerProvider via `NewTracerProviderCtx` and `TracerProviderFromCtx`
* Span Ending with Error Detection via `EndSpan`
* MeterProvider via `NewMeterProviderCtx` and `MeterProviderFromCtx`
