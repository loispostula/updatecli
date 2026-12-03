package cargo

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/updatecli/updatecli/pkg/plugins/utils/age"
	"github.com/updatecli/updatecli/pkg/plugins/utils/cargo"
	"github.com/updatecli/updatecli/pkg/plugins/utils/version"
)

var (
	// sourceRegex captures the package name, the age filter and the versionfilter pattern of
	// the cargopackage source of a generated manifest.
	sourceRegex = regexp.MustCompile(`(?s)kind: 'cargopackage'\n    spec:\n      package: '([^']+)'\n(.*?)      versionfilter:\n        kind: '[^']*'\n        pattern: '([^']*)'`)
)

// sourceSpec holds the settings of a generated cargopackage source checked by the tests.
type sourceSpec struct {
	// age is the age block of the source, as emitted by the age template.
	age     string
	pattern string
}

// sourceSpecs maps each crate getting a manifest to the settings of its source.
func sourceSpecs(t *testing.T, manifests [][]byte) map[string]sourceSpec {
	t.Helper()

	got := map[string]sourceSpec{}
	for _, manifest := range manifests {
		match := sourceRegex.FindStringSubmatch(string(manifest))
		require.NotNil(t, match, "no cargopackage source in manifest:\n%s", manifest)
		got[match[1]] = sourceSpec{age: match[2], pattern: match[3]}
	}
	return got
}

func TestDiscoverManifestsAge(t *testing.T) {
	const (
		defaultAge  = "      age:\n        minimum: '7d'\n"
		explicitAge = "      age:\n        minimum: '3d'\n        maximum: '1y'\n"
	)

	testdata := []struct {
		name string
		spec Spec
		// expected maps each crate of testdata/simple_crate to the settings of its source.
		expected map[string]sourceSpec
	}{
		{
			name: "the default age never downgrades the declared version",
			expected: map[string]sourceSpec{
				"anyhow":  {age: defaultAge, pattern: ">=1.0.1"},
				"rand":    {age: defaultAge, pattern: ">=0.8.0"},
				"built":   {age: defaultAge, pattern: ">=0.8.0"},
				"futures": {age: defaultAge, pattern: ">=0.3.21"},
			},
		},
		{
			name: "an explicit age replaces the default",
			spec: Spec{
				Age:           &age.AutodiscoverySpec{Spec: age.Spec{Minimum: "3d", Maximum: "1y"}},
				VersionFilter: version.Filter{Kind: "semver", Pattern: "minor"},
			},
			expected: map[string]sourceSpec{
				"anyhow":  {age: explicitAge, pattern: ">=1.0.1, 1.x"},
				"rand":    {age: explicitAge, pattern: ">=0.8.0, 0.x"},
				"built":   {age: explicitAge, pattern: ">=0.8.0, 0.x"},
				"futures": {age: explicitAge, pattern: ">=0.3.21, 0.x"},
			},
		},
		{
			name: "allowdowngrade alone keeps the default age and the declared pattern",
			spec: Spec{Age: &age.AutodiscoverySpec{AllowDowngrade: new(true)}},
			expected: map[string]sourceSpec{
				"anyhow":  {age: defaultAge, pattern: "*"},
				"rand":    {age: defaultAge, pattern: "*"},
				"built":   {age: defaultAge, pattern: "*"},
				"futures": {age: defaultAge, pattern: "*"},
			},
		},
		{
			name: "an empty age disables the default",
			spec: Spec{Age: &age.AutodiscoverySpec{}},
			expected: map[string]sourceSpec{
				"anyhow":  {pattern: "*"},
				"rand":    {pattern: "*"},
				"built":   {pattern: "*"},
				"futures": {pattern: "*"},
			},
		},
	}

	for _, tt := range testdata {
		t.Run(tt.name, func(t *testing.T) {
			c, err := New(tt.spec, "testdata/simple_crate", "", "")
			require.NoError(t, err)

			manifests, err := c.DiscoverManifests()
			require.NoError(t, err)
			assert.Equal(t, tt.expected, sourceSpecs(t, manifests))
		})
	}
}

func TestGenerateManifestAgeForPrivateRegistry(t *testing.T) {
	crate := &crateMetadata{Name: "test-crate", CargoFile: "testdata/simple_crate/Cargo.toml"}
	dependency := &crateDependency{Name: "corp-utils", Registry: "corp", Version: "1.2.0"}
	registries := map[string]cargo.Registry{"corp": {URL: "https://registry.example.com/api/v1/crates"}}

	testdata := []struct {
		name     string
		spec     Spec
		expected sourceSpec
	}{
		{
			name:     "the default age doesn't apply to a private registry",
			spec:     Spec{Registries: registries},
			expected: sourceSpec{pattern: "*"},
		},
		{
			name:     "an explicit age applies to a private registry",
			spec:     Spec{Registries: registries, Age: &age.AutodiscoverySpec{Spec: age.Spec{Minimum: "3d"}}},
			expected: sourceSpec{age: "      age:\n        minimum: '3d'\n", pattern: ">=1.2.0"},
		},
	}

	for _, tt := range testdata {
		t.Run(tt.name, func(t *testing.T) {
			c, err := New(tt.spec, "testdata/simple_crate", "", "")
			require.NoError(t, err)

			manifest, err := c.generateManifest(crate, dependency, "dependencies", "dependency")
			require.NoError(t, err)
			assert.Equal(t, map[string]sourceSpec{"corp-utils": tt.expected}, sourceSpecs(t, [][]byte{manifest.Bytes()}))
		})
	}
}

func TestNewInvalidAge(t *testing.T) {
	_, err := New(Spec{Age: &age.AutodiscoverySpec{Spec: age.Spec{Minimum: "7"}}}, "testdata/simple_crate", "", "")
	assert.Error(t, err)
}
