package builder

// DefaultContainerRegistry is the registry images are named after and pushed to
// when --registry/-r is not provided.
const DefaultContainerRegistry = "ghcr.io/pfc-developer/heighliner"

type DockerfileType string

const (
	DockerfileTypeCosmos    DockerfileType = "cosmos"
	DockerfileTypeSei       DockerfileType = "sei"
	DockerfileTypeAvalanche DockerfileType = "avalanche"
	DockerfileTypeCargo     DockerfileType = "cargo"
	DockerfileTypeImported  DockerfileType = "imported"

	DockerfileTypeGo   DockerfileType = "go"   // DEPRECATED, use "cosmos" instead
	DockerfileTypeRust DockerfileType = "rust" // DEPRECATED, use "cargo" instead
)

// The first values for `dockerfile` are deprecated. Their recommended replacement is the second value.
var deprecationReplacements = [][2]DockerfileType{
	{DockerfileTypeGo, DockerfileTypeCosmos},
	{DockerfileTypeGo, DockerfileTypeAvalanche},
	{DockerfileTypeRust, DockerfileTypeCargo},
	{DockerfileTypeGo, DockerfileTypeSei},
}

type ChainNodeConfig struct {
	Name               string         `yaml:"name"`
	RepoHost           string         `yaml:"repo-host"`
	GithubOrganization string         `yaml:"github-organization"`
	GithubRepo         string         `yaml:"github-repo"`
	CloneKey           string         `yaml:"clone-key"`
	Language           DockerfileType `yaml:"language"` // DEPRECATED, use "dockerfile" instead
	Dockerfile         DockerfileType `yaml:"dockerfile"`
	BuildTarget        string         `yaml:"build-target"`
	FinalImage         string         `yaml:"final-image"`
	BuildDir           string         `yaml:"build-dir"`
	Binaries           []string       `yaml:"binaries"`
	Libraries          []string       `yaml:"libraries"`
	TargetLibraries    []string       `yaml:"target-libraries"`
	Directories        []string       `yaml:"directories"`
	PreBuild           string         `yaml:"pre-build"`
	Platforms          []string       `yaml:"platforms"`
	BuildEnv           []string       `yaml:"build-env"`
	GoVersion          string         `yaml:"go-version"`
	AlpineVersion      string         `yaml:"alpine-version"`
	Pie                bool           `yaml:"pie"` // build a static position-independent executable (go builds only)
	BaseImage          string         `yaml:"base-image"`
}

type ChainNodeDockerBuildConfig struct {
	Build  ChainNodeConfig
	Ref    string
	Tag    string
	Latest bool
}

type HeighlinerDockerBuildConfig struct {
	ContainerRegistry string
	SkipPush          bool
	TarExportPath     string
	UseBuildKit       bool
	BuildKitAddr      string
	Platform          string
	NoCache           bool
	NoBuildCache      bool
	GoVersion         string
	AlpineVersion     string
}

type HeighlinerQueuedChainBuilds struct {
	ChainConfigs []ChainNodeDockerBuildConfig
}
