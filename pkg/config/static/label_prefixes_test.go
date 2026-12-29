package static

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/traefik/traefik/v3/pkg/provider/docker"
	"github.com/traefik/traefik/v3/pkg/provider/ecs"
)

func TestSetEffectiveConfiguration_LabelPrefixes(t *testing.T) {
	t.Run("Core.SetDefaults uses traefix then traefik", func(t *testing.T) {
		core := &Core{}
		core.SetDefaults()
		assert.Equal(t, []string{"traefix", "traefik"}, core.LabelPrefixes)
	})

	t.Run("propagates Core.LabelPrefixes and preserves provider overrides", func(t *testing.T) {
		cfg := &Configuration{
			Core: &Core{
				DefaultRuleSyntax: "v3",
				LabelPrefixes:     []string{" Edge. ", "traefix", "edge"},
			},
			Providers: &Providers{
				Docker: &docker.Provider{},
				Swarm: &docker.SwarmProvider{
					Shared: docker.Shared{
						LabelPrefixes: []string{"traefik."},
					},
				},
				Ecs: &ecs.Provider{},
			},
		}

		cfg.SetEffectiveConfiguration()

		assert.Equal(t, []string{"edge", "traefix"}, cfg.Core.LabelPrefixes)
		assert.Equal(t, []string{"edge", "traefix"}, cfg.Providers.Docker.LabelPrefixes)
		assert.Equal(t, []string{"traefik"}, cfg.Providers.Swarm.LabelPrefixes)
		assert.Equal(t, []string{"edge", "traefix"}, cfg.Providers.Ecs.LabelPrefixes)
	})
}
