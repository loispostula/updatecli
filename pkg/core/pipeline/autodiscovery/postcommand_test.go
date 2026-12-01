package autodiscovery

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPopPostCommand(t *testing.T) {
	t.Run("leaves a spec without post command untouched", func(t *testing.T) {
		spec := map[string]any{"rootdir": "."}

		got, postCommand, err := popPostCommand(spec)

		require.NoError(t, err)
		assert.Nil(t, postCommand)
		assert.Equal(t, spec, got)
	})

	t.Run("removes the post command from the crawler spec", func(t *testing.T) {
		command := map[string]any{"command": "tools/repin.sh"}
		spec := map[string]any{"rootdir": ".", "PostCommand": command}

		got, postCommand, err := popPostCommand(spec)

		require.NoError(t, err)
		assert.Equal(t, command, postCommand)
		assert.Equal(t, map[string]any{"rootdir": "."}, got)
		assert.Contains(t, spec, "PostCommand", "the caller's spec isn't modified")
	})

	t.Run("rejects a post command without command", func(t *testing.T) {
		_, _, err := popPostCommand(map[string]any{"postcommand": map[string]any{"shell": "bash"}})

		assert.ErrorContains(t, err, postCommandKey)
	})
}

func TestNewPassesPostCommandToResults(t *testing.T) {
	command := map[string]any{"command": "tools/repin.sh"}

	g, err := New(Config{Crawlers: CrawlersConfig{
		"cargo": map[string]any{"postcommand": command},
	}}, t.TempDir())
	require.NoError(t, err)
	require.Len(t, g.crawlers, 1)

	assert.Equal(t, command, g.crawlers[0].postCommand)
}
