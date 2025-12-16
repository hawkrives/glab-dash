// internal/secrets/provider.go

package secrets

import (
    "context"
)

// Provider retrieves secrets from various backends
type Provider interface {
    // Scheme returns the URI scheme this provider handles (e.g., "env", "keychain")
    Scheme() string

    // Get retrieves a secret given the URI (without scheme)
    // For env://GITLAB_TOKEN, path would be "GITLAB_TOKEN"
    // For keychain://service/account, path would be "service/account"
    Get(ctx context.Context, path string) (string, error)
}
