package label

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSanitizePrefixes(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected []string
	}{
		{
			name:     "nil falls back to defaults",
			input:    nil,
			expected: []string{"traefix", "traefik"},
		},
		{
			name:     "empty and whitespace entries fall back to defaults",
			input:    []string{"", "   ", "..."},
			expected: []string{"traefix", "traefik"},
		},
		{
			name:     "trims spaces, trailing dots, lowercases and deduplicates",
			input:    []string{" TRAEFIX. ", "traefik", "traefix", " Edge.. ", ""},
			expected: []string{"traefix", "traefik", "edge"},
		},
		{
			name:     "single custom prefix",
			input:    []string{"proxy"},
			expected: []string{"proxy"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.expected, SanitizePrefixes(tc.input))
		})
	}
}

func TestDecodeConfiguration_labelPrefixes(t *testing.T) {
	t.Run("default prefixes read traefix and traefik", func(t *testing.T) {
		cfg, err := DecodeConfiguration(map[string]string{
			"traefix.http.routers.r1.rule":                                           "Host(`r1.example.com`)",
			"traefik.http.routers.r2.rule":                                           "Host(`r2.example.com`)",
			"traefix.http.middlewares.auth.forwardauth.requestheaders.Authorization": "Bearer secret",
		})
		require.NoError(t, err)

		require.Contains(t, cfg.HTTP.Routers, "r1")
		require.Contains(t, cfg.HTTP.Routers, "r2")
		assert.Equal(t, "Host(`r1.example.com`)", cfg.HTTP.Routers["r1"].Rule)
		assert.Equal(t, "Host(`r2.example.com`)", cfg.HTTP.Routers["r2"].Rule)
		assert.Equal(t, map[string]string{"Authorization": "Bearer secret"}, cfg.HTTP.Middlewares["auth"].ForwardAuth.RequestHeaders)
	})

	t.Run("conflict prefers higher-priority prefix (traefix over traefik by default)", func(t *testing.T) {
		cfg, err := DecodeConfiguration(map[string]string{
			"traefik.http.routers.app.rule": "Host(`old.example.com`)",
			"traefix.http.routers.app.rule": "Host(`new.example.com`)",
		})
		require.NoError(t, err)

		require.Contains(t, cfg.HTTP.Routers, "app")
		assert.Equal(t, "Host(`new.example.com`)", cfg.HTTP.Routers["app"].Rule)
	})

	t.Run("reversed priority prefers traefik over traefix", func(t *testing.T) {
		cfg, err := DecodeConfigurationWithPrefixes(map[string]string{
			"traefik.http.routers.app.rule": "Host(`traefik.example.com`)",
			"traefix.http.routers.app.rule": "Host(`traefix.example.com`)",
		}, []string{"traefik", "traefix"})
		require.NoError(t, err)

		require.Contains(t, cfg.HTTP.Routers, "app")
		assert.Equal(t, "Host(`traefik.example.com`)", cfg.HTTP.Routers["app"].Rule)
	})

	t.Run("single prefix excludes unconfigured traefik prefix", func(t *testing.T) {
		cfg, err := DecodeConfigurationWithPrefixes(map[string]string{
			"traefik.http.routers.ignored.rule": "Host(`ignored.example.com`)",
			"traefix.http.routers.kept.rule":    "Host(`kept.example.com`)",
		}, []string{"traefix"})
		require.NoError(t, err)

		assert.NotContains(t, cfg.HTTP.Routers, "ignored")
		require.Contains(t, cfg.HTTP.Routers, "kept")
		assert.Equal(t, "Host(`kept.example.com`)", cfg.HTTP.Routers["kept"].Rule)
	})

	t.Run("custom prefix works", func(t *testing.T) {
		cfg, err := DecodeConfigurationWithPrefixes(map[string]string{
			"edge.http.routers.api.rule":    "Host(`api.example.com`)",
			"traefik.http.routers.api.rule": "Host(`fallback.example.com`)",
		}, []string{"edge", "traefik"})
		require.NoError(t, err)

		require.Contains(t, cfg.HTTP.Routers, "api")
		assert.Equal(t, "Host(`api.example.com`)", cfg.HTTP.Routers["api"].Rule)
	})
}

func TestDecodeWithPrefixes(t *testing.T) {
	type sample struct {
		Enable bool
		Docker *struct {
			Network string
		}
	}

	var out sample
	err := DecodeWithPrefixes(map[string]string{
		"traefik.enable":         "false",
		"traefix.enable":         "true",
		"traefix.docker.network": "frontend",
	}, &out, nil, "traefik.docker.", "traefik.enable")
	require.NoError(t, err)

	assert.True(t, out.Enable)
	require.NotNil(t, out.Docker)
	assert.Equal(t, "frontend", out.Docker.Network)
}

func TestExpandLabels(t *testing.T) {
	t.Run("adds cross-prefix aliases without overwriting existing keys", func(t *testing.T) {
		orig := map[string]string{
			"traefix.domain": "new.example.com",
			"traefik.domain": "old.example.com",
			"traefix.env":    "prod",
			"traefik.tier":   "web",
			"app":            "demo",
		}

		expanded := ExpandLabels(orig, []string{"traefix", "traefik"})

		assert.Equal(t, map[string]string{
			"traefix.domain": "new.example.com",
			"traefik.domain": "old.example.com",
			"traefix.env":    "prod",
			"traefik.env":    "prod",
			"traefik.tier":   "web",
			"traefix.tier":   "web",
			"app":            "demo",
		}, expanded)

		// Original map must not be mutated.
		assert.NotContains(t, orig, "traefik.env")
	})

	t.Run("uses higher-priority prefix when filling missing third prefix", func(t *testing.T) {
		expanded := ExpandLabels(map[string]string{
			"edge.env":    "edge-prod",
			"traefik.env": "legacy-prod",
		}, []string{"edge", "traefix", "traefik"})

		assert.Equal(t, "edge-prod", expanded["edge.env"])
		assert.Equal(t, "legacy-prod", expanded["traefik.env"])
		assert.Equal(t, "edge-prod", expanded["traefix.env"])
	})

	t.Run("single prefix preserves labels without adding aliases", func(t *testing.T) {
		expanded := ExpandLabels(map[string]string{
			"traefix.env": "prod",
		}, []string{"traefix"})

		assert.Equal(t, map[string]string{"traefix.env": "prod"}, expanded)
	})
}

func TestSetDefaultPrefixes(t *testing.T) {
	prev := DefaultPrefixes()
	t.Cleanup(func() { SetDefaultPrefixes(prev) })

	SetDefaultPrefixes([]string{"edge", "traefix"})
	assert.Equal(t, []string{"edge", "traefix"}, DefaultPrefixes())

	cfg, err := DecodeConfiguration(map[string]string{
		"edge.http.routers.r1.rule":    "Host(`edge.example.com`)",
		"traefik.http.routers.r2.rule": "Host(`ignored.example.com`)",
	})
	require.NoError(t, err)

	assert.Contains(t, cfg.HTTP.Routers, "r1")
	assert.NotContains(t, cfg.HTTP.Routers, "r2")
}
