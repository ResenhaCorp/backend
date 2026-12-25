package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setDatabaseEnv(t *testing.T, password string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "db_password")
	require.NoError(t, os.WriteFile(path, []byte(password), 0o600))
	t.Setenv("DB_HOST", "postgres")
	t.Setenv("DB_NAME", "resenha")
	t.Setenv("DB_USER", "resenha")
	t.Setenv("DB_PASSWORD_FILE", path)
}

func TestLoadDatabase(t *testing.T) {
	t.Run("lê a senha do arquivo sem a quebra de linha do fim", func(t *testing.T) {
		setDatabaseEnv(t, " com espaço \n")

		got, err := LoadDatabase()

		require.NoError(t, err)
		assert.Equal(t, Database{Host: "postgres", Name: "resenha", User: "resenha", Password: " com espaço "}, got)
	})

	t.Run("avisa todas as variáveis que faltam de uma vez", func(t *testing.T) {
		setDatabaseEnv(t, "falsa")
		t.Setenv("DB_HOST", "")
		t.Setenv("DB_PASSWORD_FILE", "")

		_, err := LoadDatabase()

		assert.ErrorContains(t, err, "missing DB_HOST")
		assert.ErrorContains(t, err, "missing DB_PASSWORD_FILE")
	})

	t.Run("recusa arquivo de senha vazio", func(t *testing.T) {
		setDatabaseEnv(t, "\n")

		_, err := LoadDatabase()

		assert.ErrorContains(t, err, "empty file in DB_PASSWORD_FILE")
	})

	t.Run("recusa arquivo de senha que não existe", func(t *testing.T) {
		setDatabaseEnv(t, "falsa")
		t.Setenv("DB_PASSWORD_FILE", filepath.Join(t.TempDir(), "nao-existe"))

		_, err := LoadDatabase()

		assert.ErrorIs(t, err, os.ErrNotExist)
	})
}
