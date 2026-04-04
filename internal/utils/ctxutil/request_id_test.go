package ctxutil

import (
	"context"
	"testing"
)

func TestGetRequestIdFromContext(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		wantVal string
	}{
		{
			name:    "missing key returns empty string",
			ctx:     context.Background(),
			wantVal: "",
		},
		{
			name:    "wrong type for key returns empty string",
			ctx:     context.WithValue(context.Background(), ctxKeyRequestId, 12345),
			wantVal: "",
		},
		{
			name:    "valid request id is returned",
			ctx:     context.WithValue(context.Background(), ctxKeyRequestId, "test-request-id"),
			wantVal: "test-request-id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetRequestIdFromContext(tt.ctx)
			if got != tt.wantVal {
				t.Errorf("GetRequestIdFromContext() = %q, want %q", got, tt.wantVal)
			}
		})
	}
}
