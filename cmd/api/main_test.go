package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	require.NoError(t, listener.Close())
	return listener.Addr().String()
}

func setDatabaseEnv(t *testing.T) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "db_password")
	require.NoError(t, os.WriteFile(path, []byte("falsa"), 0o600))
	t.Setenv("DB_HOST", freeAddress(t))
	t.Setenv("DB_NAME", "resenha")
	t.Setenv("DB_USER", "resenha")
	t.Setenv("DB_PASSWORD_FILE", path)
}

func TestRun(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)

	t.Run("sobe com o banco fora do ar, avisa no health e encerra sem erro", func(t *testing.T) {
		setDatabaseEnv(t)
		address := freeAddress(t)
		ctx, cancel := context.WithCancel(t.Context())
		t.Cleanup(cancel)
		stopped := make(chan error, 1)
		go func() { stopped <- run(ctx, address, logger) }()

		var status int
		require.Eventually(t, func() bool {
			response, err := http.Get("http://" + address + "/health")
			if err != nil {
				return false
			}
			status = response.StatusCode
			return response.Body.Close() == nil
		}, 5*time.Second, 20*time.Millisecond)
		assert.Equal(t, http.StatusServiceUnavailable, status)

		cancel()
		select {
		case err := <-stopped:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Fatal("a api não encerrou")
		}
	})

	t.Run("não sobe sem a configuração do banco", func(t *testing.T) {
		setDatabaseEnv(t)
		t.Setenv("DB_HOST", "")

		assert.ErrorContains(t, run(t.Context(), freeAddress(t), logger), "missing DB_HOST")
	})

	t.Run("não sobe quando a porta está ocupada", func(t *testing.T) {
		setDatabaseEnv(t)
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = listener.Close() })

		assert.ErrorContains(t, run(t.Context(), listener.Addr().String(), logger), "listen")
	})
}
