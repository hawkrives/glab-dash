// internal/secrets/registry.go

package secrets

import (
	"context"
	"fmt"
	"net/url"
)

// Registry manages secret providers
type Registry struct {
    providers map[string]Provider
}

// NewDefaultRegistry creates a registry with all built-in providers
func NewDefaultRegistry() *Registry {
    r := NewRegistry()
    r.Register(&EnvProvider{})
    // r.Register(&KeychainProvider{})
    // r.Register(&AWSSecretsManagerProvider{})
    return r
}

func NewRegistry() *Registry {
    return &Registry{
        providers: make(map[string]Provider),
    }
}

func (r *Registry) Register(p Provider) {
    r.providers[p.Scheme()] = p
}

func (r *Registry) Get(ctx context.Context, uri string) (string, error) {
    parsed, err := url.Parse(uri)
    if err != nil {
        return "", fmt.Errorf("invalid secret URI: %w", err)
    }

    provider, ok := r.providers[parsed.Scheme]
    if !ok {
        return "", fmt.Errorf("unknown secret provider: %s", parsed.Scheme)
    }

    // Reconstruct path from host + path for URIs like keychain://service/account
    path := parsed.Host + parsed.Path

    return provider.Get(ctx, path)
}
