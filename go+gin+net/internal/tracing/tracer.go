package tracing

import (
	"context"
	"fmt"

	"example.com/ginapp/internal/logger"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.uber.org/zap"
)

// InitTracer sets up a simple stdout exporter and tracer provider for development.
// Returns a shutdown function you must call during app shutdown.
func InitTracer(ctx context.Context, serviceName string) (func(context.Context) error, error) {
	l := logger.Get()
	l.Info("initializing opentelemetry tracer", zap.String("service_name", serviceName))
	
	// stdout exporter for demonstration/dev. Replace with OTLP exporter in prod.
	exp, err := stdouttrace.New(
		stdouttrace.WithPrettyPrint(),
	)
	if err != nil {
		l.Error("failed to create trace exporter", zap.Error(err))
		return nil, err
	}

	res, err := sdkresource.New(ctx,
		sdkresource.WithAttributes(
			semconv.ServiceName(serviceName),
		),
	)
	if err != nil {
		l.Error("failed to create tracer resource", zap.Error(err))
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)
	l.Info("tracer provider registered successfully")

	// return shutdown
	return func(ctx context.Context) error {
		if tp == nil {
			return nil
		}

		l.Info("shutting down tracer provider...")
		err := tp.Shutdown(ctx)
		if err != nil {
			l.Error("tracer shutdown failed", zap.Error(err))
			return fmt.Errorf("tracer shutdown: %w", err)
		}
		l.Info("tracer shutdown complete")
		return nil
	}, nil
}

// Middleware wrapper (convenience) - returns the otelgin middleware handler name.
// Simplified to return a standard gin.HandlerFunc.
func Middleware(serviceName string) gin.HandlerFunc {
	logger.Get().Debug("attaching otelgin middleware", zap.String("service", serviceName))
	return otelgin.Middleware(serviceName)
}
// func Middleware(serviceName string) ginHandler {
// 	return func() interface{} {
// 		return otelgin.Middleware(serviceName)
// 	}
// }

// minimal type adapt helper (used only for readability in router modifications)
// type ginHandler func() interface{}
