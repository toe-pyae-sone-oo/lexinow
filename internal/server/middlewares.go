package server

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"lexinow/internal/errz"
	"lexinow/internal/logging"
	"lexinow/internal/utils/ctxutil"
	"lexinow/internal/utils/jsonutil"
	"lexinow/internal/utils/logutil"
)

func requestAndResponseLogger(f handlerFunc) handlerFunc {
	return func(c *gin.Context, req interface{}, resp interface{}) error {
		logger := logging.DefaultLoggerFromContext(c)

		err := f(c, req, resp)
		if err != nil {
			logger.With(
				zap.String("request", logutil.Truncate(jsonutil.SafeMarshal(req))),
				zap.Error(err),
			).Info("request failed")
			return err
		}

		logger.With(
			zap.String("request", logutil.Truncate(jsonutil.SafeMarshal(req))),
			zap.String("response", logutil.Truncate(jsonutil.SafeMarshal(resp))),
		).Info("request succeeded")
		return nil
	}
}

func requestIdInjector(f handlerFunc) handlerFunc {
	return func(c *gin.Context, req interface{}, resp interface{}) error {
		ctxutil.InjectRequestIdIntoContext(c)
		logging.InjectRequestIdIntoDefaultLogger(c, ctxutil.GetRequestIdFromContext(c))
		c.Header("request-id", ctxutil.GetRequestIdFromContext(c))
		return f(c, req, resp)
	}
}

func loggerInjector(f handlerFunc) handlerFunc {
	return func(c *gin.Context, req interface{}, resp interface{}) error {
		logging.InjectDefaultLoggerIntoContext(c)
		defer logging.DefaultLoggerFromContext(c).Sync()
		return f(c, req, resp)
	}
}

func panicRecovery(f handlerFunc) handlerFunc {
	return func(c *gin.Context, req interface{}, resp interface{}) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logging.DefaultLoggerFromContext(c).With(
					zap.String("request", logutil.Truncate(jsonutil.SafeMarshal(req))),
					zap.Any("cause", r),
				).Error("recovered from panic")

				err = errz.New(errz.SYSTEM, "something went wrong")
			}
		}()

		return f(c, req, resp)
	}
}

func ProvideMiddlewares() []middlewareFunc {
	return []middlewareFunc{
		// executed last
		panicRecovery,
		requestAndResponseLogger,
		requestIdInjector,
		loggerInjector,
		// executed first
	}
}
