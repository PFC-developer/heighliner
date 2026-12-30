package builder

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

func TestChainVersionOverrides(t *testing.T) {
	var chain ChainNodeConfig
	require.NoError(t, yaml.Unmarshal([]byte("go-version: 1.23\nalpine-version: 3.19"), &chain))

	var cfg HeighlinerDockerBuildConfig
	require.Empty(t, cfg.resolveGoVersion(ChainNodeConfig{}, ""))
	require.Equal(t, "1.23-alpine3.19", cfg.resolveGoVersion(chain, "").Image)
	require.Equal(t, "1.25.0-alpine3.23", cfg.resolveGoVersion(ChainNodeConfig{}, "1.25.0").Image)
	require.Equal(t, "1.23-alpine3.19", cfg.resolveGoVersion(chain, "1.25.0").Image)

	cfg.AlpineVersion = "3.20"
	require.Equal(t, "1.23-alpine3.20", cfg.resolveGoVersion(chain, "1.25.0").Image)
	cfg.GoVersion = "1.23.5"
	require.Equal(t, "1.23.5-alpine3.20", cfg.resolveGoVersion(chain, "1.25.0").Image)
	cfg.AlpineVersion = ""
	require.Equal(t, "1.23.5-alpine3.19", cfg.resolveGoVersion(chain, "1.25.0").Image)
}

func TestTerraBuilderImage(t *testing.T) {
	data, err := os.ReadFile("../chains/terra.yaml")
	require.NoError(t, err)
	var chains []ChainNodeConfig
	require.NoError(t, yaml.Unmarshal(data, &chains))
	require.NotEmpty(t, chains)
	var cfg HeighlinerDockerBuildConfig
	require.Equal(t, "1.25.0-alpine3.22", cfg.resolveGoVersion(chains[0], "1.25.0").Image)
}
