package database

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ResenhaCorp/backend/internal/platform/config"
)

func TestOpen(t *testing.T) {
	t.Run("aceita senha com caracteres especiais", func(t *testing.T) {
		pool, err := Open(t.Context(), config.Database{Host: "postgres", Name: "resenha", User: "resenha", Password: "a/b+c=@:?#% d"})
		require.NoError(t, err)
		t.Cleanup(pool.Close)

		got := pool.Config().ConnConfig

		assert.Equal(t, "postgres", got.Host)
		assert.Equal(t, uint16(5432), got.Port)
		assert.Equal(t, "resenha", got.Database)
		assert.Equal(t, "resenha", got.User)
		assert.Equal(t, "a/b+c=@:?#% d", got.Password)
	})

	t.Run("não mostra a senha no erro de configuração", func(t *testing.T) {
		_, err := Open(t.Context(), config.Database{Host: "postgres:porta", Name: "resenha", User: "resenha", Password: "senha-falsa"})

		require.Error(t, err)
		assert.NotContains(t, err.Error(), "senha-falsa")
	})
}
