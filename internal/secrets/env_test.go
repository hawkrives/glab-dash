// internal/secrets/env_test.go

package secrets

import (
    "context"
    "os"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestEnvProvider(t *testing.T) {
    p := &EnvProvider{}

    t.Run("returns value when set", func(t *testing.T) {
        os.Setenv("TEST_SECRET", "mysecret")
        defer os.Unsetenv("TEST_SECRET")

        val, err := p.Get(context.Background(), "TEST_SECRET")
        require.NoError(t, err)
        assert.Equal(t, "mysecret", val)
    })

    t.Run("errors when not set", func(t *testing.T) {
        _, err := p.Get(context.Background(), "NONEXISTENT_VAR")
        require.Error(t, err)
    })
}
