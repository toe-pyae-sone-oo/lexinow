package logging

import (
	"context"
	"sync"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	ctxKeyDefaultLogger = "default_logger"
)

var (
	defaultLogger *zap.Logger
	once          sync.Once
)

func getDefaultLogger() *zap.Logger {
	once.Do(func() {
		var err error
		defaultLogger, err = zap.NewProduction()
		if err != nil {
			panic(err)
		}
	})

	return defaultLogger
}

func InjectDefaultLoggerIntoContext(c *gin.Context) {
	c.Set(ctxKeyDefaultLogger, getDefaultLogger())
}

func InjectRequestIdIntoDefaultLogger(c *gin.Context, requestId string) {
	c.Set(ctxKeyDefaultLogger, DefaultLoggerFromContext(c).With(
		zap.String("request_id", requestId),
	))
}

func DefaultLoggerFromContext(ctx context.Context) *zap.Logger {
	loggerFromCtx := ctx.Value(ctxKeyDefaultLogger)
	if loggerFromCtx == nil {
		return getDefaultLogger()
	}

	logger, ok := loggerFromCtx.(*zap.Logger)
	if !ok {
		return getDefaultLogger()
	}

	return logger
}
