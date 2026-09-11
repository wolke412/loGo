# Logger

A small logger built on Go's `log/slog` package. It writes to the terminal and
to daily log files under `logs/YYYY/MM/DD.txt`.

Both `log` and `slog` use the same output pipeline.

## Features

- Structured logging with `slog`
- Colored terminal output
- Plain-text daily log files
- Additional `slog.Handler` and callback outputs

## Installation

```bash
go get github.com/wolke412/logger
```

## Usage

```go
package main

import (
	"log"
	"log/slog"

	"github.com/wolke412/logger"
)

func main() {
	logger.SetPath("logs")
	go logger.Init()

	log.Print("message from log")
	slog.Info("message from slog", "version", "1.0.0")
}
```

`Init` blocks while waiting for daily rotation, so it should run in a
goroutine.

## Additional outputs

Register additional outputs before calling `Init`.

```go
logger.AlsoHandler(handler)

logger.AlsoFunc(func(ctx context.Context, record slog.Record) error {
	return sendRecord(record)
})
```

Additional outputs receive records produced through both `log` and `slog`.

## OpenTelemetry

The OpenTelemetry [`otelslog`](https://pkg.go.dev/go.opentelemetry.io/contrib/bridges/otelslog)
bridge implements `slog.Handler` and can be registered directly. The provider
should already contain the exporter and processor required by the application.

```go
import (
	"go.opentelemetry.io/contrib/bridges/otelslog"
	otellog "go.opentelemetry.io/otel/log"

	"github.com/wolke412/logger"
)

func configureLogs(provider otellog.LoggerProvider) {
	logger.AlsoHandler(otelslog.NewHandler(
		"my-service",
		otelslog.WithLoggerProvider(provider),
	))

	go logger.Init()
}
```

The application remains responsible for flushing and shutting down its
OpenTelemetry provider.
