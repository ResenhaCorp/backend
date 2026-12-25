package health

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

type pingerFunc func(ctx context.Context) error

func (f pingerFunc) Ping(ctx context.Context) error { return f(ctx) }

func TestHandler(t *testing.T) {
	tests := []struct {
		name       string
		ping       pingerFunc
		wantStatus int
		wantBody   string
	}{
		{"responde ok quando o banco responde", func(context.Context) error { return nil }, http.StatusOK, `{"status":"ok"}`},
		{"responde indisponível sem contar o motivo quando o banco falha", func(context.Context) error { return errors.New("connection refused") }, http.StatusServiceUnavailable, `{"status":"unavailable"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()

			Handler(tt.ping, slog.New(slog.DiscardHandler)).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))

			assert.Equal(t, tt.wantStatus, response.Code)
			assert.JSONEq(t, tt.wantBody, response.Body.String())
			assert.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		})
	}

	t.Run("não espera o banco para sempre", func(t *testing.T) {
		var hasDeadline bool
		ping := pingerFunc(func(ctx context.Context) error {
			_, hasDeadline = ctx.Deadline()
			return nil
		})

		Handler(ping, slog.New(slog.DiscardHandler)).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

		assert.True(t, hasDeadline)
	})
}
