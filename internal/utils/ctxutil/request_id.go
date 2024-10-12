package ctxutil

import (
	"context"
	"github.com/gin-gonic/gin"
	"lexinow/internal/utils/idutil"
)

const (
	ctxKeyRequestId = "request_id"
)

func InjectRequestIdIntoContext(c *gin.Context) {
	c.Set(ctxKeyRequestId, idutil.GenerateUUID())
}

func GetRequestIdFromContext(ctx context.Context) string {
	requestIdFromCtx := ctx.Value(ctxKeyRequestId)
	if requestIdFromCtx == nil {
		return ""
	}

	requestId, ok := requestIdFromCtx.(string)
	if !ok {
		return ""
	}

	return requestId
}
