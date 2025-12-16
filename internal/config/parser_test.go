package config

import (
	"path"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Testwd(t *testing.T) string {
	_, filename, _, _ := runtime.Caller(0)
	return path.Dir(filename)
}

func TestParser(t *testing.T) {
	t.Run("Should read config", func(t *testing.T) {
		cwd := Testwd(t)
		parsed, err := ParseConfig(Location{
			ConfigFlag: path.Join(cwd, "testdata/test-config.yml"),
		})

		require.NoError(t, err)
		assert.Equal(t, "https://gitlab.com", parsed.Instance)
		assert.Equal(t, "personal_access_token", parsed.Auth.Type)
		assert.Equal(t, "env://GITLAB_TOKEN", parsed.Auth.Secret)
		require.Len(t, parsed.Sections, 1)
		assert.Equal(t, "My MRs", parsed.Sections[0].Title)
		assert.Equal(t, SectionTypeMergeRequests, parsed.Sections[0].Type)
		require.Len(t, parsed.Sections[0].Projects, 1)
		assert.Equal(t, "hawkrives/glab-dash", parsed.Sections[0].Projects[0])
		assert.Equal(t, "opened", parsed.Sections[0].Filters["state"])
		assert.Equal(t, "created_by_me", parsed.Sections[0].Filters["scope"])
		require.Len(t, parsed.Views, 1)
		assert.Equal(t, "Default", parsed.Views[0].Name)
		require.Len(t, parsed.Views[0].Sections, 1)
		assert.Equal(t, "My MRs", parsed.Views[0].Sections[0])
	})
}
