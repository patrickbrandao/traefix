package docker

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/traefik/traefik/v3/pkg/provider"
)

func TestDockerLabelPrefixes(t *testing.T) {
	t.Run("reads traefix labels, overrides traefik on conflict, and expands constraints and defaultRule", func(t *testing.T) {
		defaultRuleTpl, err := provider.MakeDefaultRuleTemplate(`Host("{{ .Name }}.{{ index .Labels "traefik.domain" }}")`, nil)
		require.NoError(t, err)

		builder := &DynConfBuilder{
			Shared: Shared{
				ExposedByDefault: false,
				Constraints:      "Label(`traefik.env`, `prod`)",
				defaultRuleTpl:   defaultRuleTpl,
			},
		}

		container := dockerData{
			ID:          "abc123",
			Name:        "/myapp",
			ServiceName: "myapp",
			Labels: map[string]string{
				"traefik.enable":         "false",
				"traefix.enable":         "true",
				"traefix.env":            "prod",
				"traefix.domain":         "example.com",
				"traefix.docker.network": "web",
				"traefix.http.services.myapp.loadbalancer.server.port": "8080",
			},
			NetworkSettings: networkSettings{
				Networks: map[string]*networkData{
					"web": {Addr: "10.0.0.5"},
				},
			},
		}

		extraConf, err := builder.extractDockerLabels(container)
		require.NoError(t, err)
		assert.True(t, extraConf.Enable)
		assert.Equal(t, "web", extraConf.Network)
		container.ExtraConf = extraConf

		cfg := builder.build(t.Context(), []dockerData{container})
		require.NotNil(t, cfg.HTTP)
		require.Contains(t, cfg.HTTP.Routers, "myapp")
		assert.Equal(t, `Host("myapp.example.com")`, cfg.HTTP.Routers["myapp"].Rule)
		require.Contains(t, cfg.HTTP.Services, "myapp")
		require.Len(t, cfg.HTTP.Services["myapp"].LoadBalancer.Servers, 1)
		assert.Equal(t, "http://10.0.0.5:8080", cfg.HTTP.Services["myapp"].LoadBalancer.Servers[0].URL)
	})

	t.Run("provider-level LabelPrefixes restricts accepted prefixes", func(t *testing.T) {
		defaultRuleTpl, err := provider.MakeDefaultRuleTemplate(DefaultTemplateRule, nil)
		require.NoError(t, err)

		builder := &DynConfBuilder{
			Shared: Shared{
				ExposedByDefault: false,
				LabelPrefixes:    []string{"edge"},
				defaultRuleTpl:   defaultRuleTpl,
			},
		}

		traefikOnly := dockerData{
			ID:   "old1",
			Name: "/oldapp",
			Labels: map[string]string{
				"traefik.enable": "true",
			},
		}
		extraOld, err := builder.extractDockerLabels(traefikOnly)
		require.NoError(t, err)
		assert.False(t, extraOld.Enable)

		edgeApp := dockerData{
			ID:          "new1",
			Name:        "/edgeapp",
			ServiceName: "edgeapp",
			Labels: map[string]string{
				"edge.enable":                    "true",
				"edge.http.routers.edgeapp.rule": "Host(`edge.example.com`)",
				"edge.http.services.edgeapp.loadbalancer.server.port": "8080",
				"traefik.http.routers.edgeapp.rule":                   "Host(`ignored.example.com`)",
			},
			NetworkSettings: networkSettings{
				Networks: map[string]*networkData{
					"bridge": {Addr: "10.0.0.9"},
				},
			},
		}
		extraEdge, err := builder.extractDockerLabels(edgeApp)
		require.NoError(t, err)
		assert.True(t, extraEdge.Enable)
		edgeApp.ExtraConf = extraEdge

		cfg := builder.build(t.Context(), []dockerData{edgeApp})
		require.Contains(t, cfg.HTTP.Routers, "edgeapp")
		assert.Equal(t, "Host(`edge.example.com`)", cfg.HTTP.Routers["edgeapp"].Rule)
	})
}
