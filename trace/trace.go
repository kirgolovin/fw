package trace

import (
	"context"
	"fmt"
	"reflect"

	"github.com/kirgolovin/fw/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

const HeaderTraceID = "X-Request-Id"

func InitTracer(cfg Config, serviceName string) (func(context.Context) error, error) {
	if cfg.Jaeger.IsEnable == false {
		return func(ctx context.Context) error { return nil }, nil
	}
	endpoint := fmt.Sprintf(
		"%s:%s",
		cfg.Jaeger.Host,
		cfg.Jaeger.Port,
	)

	exp, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	// exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(url)))
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
		)),
	)
	otel.SetTracerProvider(tp)

	// Настройка распространения контекста (для сквозной трассировки)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	return tp.Shutdown, nil
}

func WrapWithTracing(ctx context.Context, tracerName, spanName string, fn interface{}, attrs ...attribute.KeyValue) error {
	tracer := otel.Tracer(tracerName)
	ctx, span := tracer.Start(
		ctx,
		spanName,
		trace.WithSpanKind(trace.SpanKindClient),
	)
	for _, attr := range attrs {
		span.SetAttributes(attr)
	}
	span.SetAttributes(attribute.String("trace_id", utils.GetReqID(ctx)))
	defer span.End()
	// / Осторожно, здесь черная магия через рефлексию
	fnVal := reflect.ValueOf(fn)
	in := []reflect.Value{reflect.ValueOf(ctx)}
	result := fnVal.Call(in)

	var err error
	if len(result) > 0 && !result[len(result)-1].IsNil() {
		errVal := result[len(result)-1]
		if errVal.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
			err = errVal.Interface().(error)
			if err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			}
		}
	}

	return err
}
