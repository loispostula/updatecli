package cargopackage

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/updatecli/updatecli/pkg/core/result"
	"github.com/updatecli/updatecli/pkg/plugins/utils/age"
	"github.com/updatecli/updatecli/pkg/plugins/utils/cargo"
	"github.com/updatecli/updatecli/pkg/plugins/utils/pathresolver"
	"github.com/updatecli/updatecli/pkg/plugins/utils/version"
)

// daysAgo returns the RFC 3339 date of n days ago, as reported in "created_at".
func daysAgo(n int) string {
	return time.Now().AddDate(0, 0, -n).UTC().Format(time.RFC3339Nano)
}

// datedPackageData is a crates.io API response where 1.2.0 was published yesterday,
// 1.1.0 ten days ago and 1.0.0 a year ago, and 0.9.0 is yanked.
var datedPackageData = fmt.Sprintf(`{
  "crate": {"name": "crate-test"},
  "versions": [
    {"num": "1.2.0", "yanked": false, "created_at": %q},
    {"num": "1.1.0", "yanked": false, "created_at": %q},
    {"num": "1.0.0", "yanked": false, "created_at": %q},
    {"num": "0.9.0", "yanked": true, "created_at": %q}
  ]
}`, daysAgo(1), daysAgo(10), daysAgo(365), daysAgo(400))

// newRegistryServer returns a registry serving body for any package.
func newRegistryServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestSourceAge(t *testing.T) {
	semverAny := version.Filter{Kind: "semver", Pattern: "*"}

	tests := []struct {
		name           string
		body           string
		filter         version.Filter
		releaseAge     age.Spec
		expectedResult string
		expectedOutput string
		expectedError  bool
	}{
		{
			name:           "without age filter, the latest version is used",
			body:           datedPackageData,
			filter:         semverAny,
			expectedResult: result.SUCCESS,
			expectedOutput: "1.2.0",
		},
		{
			name:           "a version too recent is ignored",
			body:           datedPackageData,
			filter:         semverAny,
			releaseAge:     age.Spec{Minimum: "7d"},
			expectedResult: result.SUCCESS,
			expectedOutput: "1.1.0",
		},
		{
			name:           "a version too old is ignored",
			body:           datedPackageData,
			filter:         version.Filter{Kind: "semver", Pattern: "<1.2.0"},
			releaseAge:     age.Spec{Maximum: "30d"},
			expectedResult: result.SUCCESS,
			expectedOutput: "1.1.0",
		},
		{
			name:           "every version matching the filter is too recent, the source is skipped",
			body:           datedPackageData,
			filter:         version.Filter{Kind: "semver", Pattern: ">=1.2.0"},
			releaseAge:     age.Spec{Minimum: "7d"},
			expectedResult: result.SKIPPED,
		},
		{
			name:          "a filter matching no published version still fails",
			body:          datedPackageData,
			filter:        version.Filter{Kind: "semver", Pattern: ">=2.0.0"},
			releaseAge:    age.Spec{Minimum: "7d"},
			expectedError: true,
		},
		{
			name:           "a registry without release date is skipped with an age filter",
			body:           existingPackageData,
			filter:         semverAny,
			releaseAge:     age.Spec{Minimum: "7d"},
			expectedResult: result.SKIPPED,
		},
		{
			name:           "a registry without release date works without age filter",
			body:           existingPackageData,
			filter:         semverAny,
			expectedResult: result.SUCCESS,
			expectedOutput: "0.2.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newRegistryServer(t, tt.body)

			got, err := New(Spec{
				Registry:      cargo.Registry{URL: server.URL},
				Package:       "crate-test",
				VersionFilter: tt.filter,
				Age:           tt.releaseAge,
			}, false)
			require.NoError(t, err)

			gotResult := result.Source{}
			err = got.Source(context.Background(), pathresolver.Resolver{}, &gotResult)
			if tt.expectedError {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expectedResult, gotResult.Result)
			assert.Equal(t, tt.expectedOutput, gotResult.Information)
		})
	}
}

func TestSourceAgeFromFilesystemIndex(t *testing.T) {
	dir, err := CreateDummyIndex()
	require.NoError(t, err)
	defer os.RemoveAll(dir)

	got, err := New(Spec{
		Registry: cargo.Registry{RootDir: dir},
		Package:  "crate-test",
		Age:      age.Spec{Minimum: "7d"},
	}, false)
	require.NoError(t, err)

	gotResult := result.Source{}
	require.NoError(t, got.Source(context.Background(), pathresolver.Resolver{}, &gotResult))
	assert.Equal(t, result.SKIPPED, gotResult.Result)
}

func TestConditionAge(t *testing.T) {
	server := newRegistryServer(t, datedPackageData)

	got, err := New(Spec{
		Registry: cargo.Registry{URL: server.URL},
		Package:  "crate-test",
		Age:      age.Spec{Minimum: "7d"},
	}, false)
	require.NoError(t, err)

	pass, _, err := got.Condition(context.Background(), "1.1.0", nil, pathresolver.Resolver{})
	require.NoError(t, err)
	assert.True(t, pass)

	pass, message, err := got.Condition(context.Background(), "1.2.0", nil, pathresolver.Resolver{})
	require.NoError(t, err)
	assert.False(t, pass)
	assert.Contains(t, message, "doesn't match the age filter")
}

func TestNewInvalidAge(t *testing.T) {
	_, err := New(Spec{Package: "crate-test", Age: age.Spec{Minimum: "7"}}, false)
	assert.Error(t, err)
}
