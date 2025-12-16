// internal/secrets/env.go

package secrets

import (
    "context"
    "fmt"
    "os"
)

type EnvProvider struct{}

func (p *EnvProvider) Scheme() string {
    return "env"
}

func (p *EnvProvider) Get(ctx context.Context, path string) (string, error) {
    value := os.Getenv(path)
    if value == "" {
        return "", fmt.Errorf("environment variable %s not set", path)
    }
    return value, nil
}
