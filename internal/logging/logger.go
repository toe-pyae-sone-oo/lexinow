package logging

import (
	"context"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"lexinow/internal/utils/ctxutil"
	"sync"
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
	logger := getDefaultLogger().With(
		zap.String("request_id", ctxutil.GetRequestIdFromContext(c)),
	)
	c.Set(ctxKeyDefaultLogger, logger)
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
