package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/updatecli/updatecli/pkg/core/config"
	"github.com/updatecli/updatecli/pkg/core/pipeline"
	"github.com/updatecli/updatecli/pkg/core/pipeline/action"
	"github.com/updatecli/updatecli/pkg/core/pipeline/scm"
)

func TestOrderPipelinesRunsPostCommandLast(t *testing.T) {
	first := newPipelineForOrderTest("first", "", nil)
	second := newPipelineForOrderTest("second", "", nil)
	post := newPipelineForOrderTest("post", "", nil)
	post.PostCommandOf = []*pipeline.Pipeline{first, second}
	other := newPipelineForOrderTest("other", "", nil)

	e := Engine{Pipelines: []*pipeline.Pipeline{post, first, other, second}}
	require.NoError(t, e.OrderPipelines())

	var names []string
	for _, p := range e.Pipelines {
		names = append(names, p.Name)
	}
	assert.Equal(t, []string{"first", "other", "second", "post"}, names)
}

func TestPostCommandManifest(t *testing.T) {
	spec := config.Spec{
		Name:       "deps(cargo): bump serde",
		ID:         "deps",
		PipelineID: "deps_cargo_default_minor",
		DependsOn:  []string{"base"},
		Labels:     map[string]string{"updatecli.io/track": "minor"},
		SCMs:       map[string]scm.Config{"default": {Kind: "github"}},
		Actions:    map[string]action.Config{"default": {Kind: "github/pullrequest", Title: "deps: cargo"}},
	}
	command := map[string]any{"command": "tools/repin.sh"}

	got := postCommandManifest(spec, command, "default", "deps: cargo (post command)")

	assert.Equal(t, "deps: cargo (post command)", got.Name)
	assert.Equal(t, spec.PipelineID, got.PipelineID)
	assert.Equal(t, spec.ID, got.ID)
	assert.Equal(t, spec.DependsOn, got.DependsOn)
	assert.Equal(t, spec.Labels, got.Labels)
	assert.Equal(t, spec.SCMs, got.SCMs)
	assert.Equal(t, spec.Actions, got.Actions)
	require.Len(t, got.Targets, 1)

	postTarget := got.Targets[postCommandTargetID]
	assert.Equal(t, "shell", postTarget.Kind)
	assert.Equal(t, "default", postTarget.SCMID)
	assert.Equal(t, command, postTarget.Spec)
	assert.True(t, postTarget.DisableSourceInput)
}
