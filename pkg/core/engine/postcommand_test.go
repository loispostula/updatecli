package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/updatecli/updatecli/pkg/core/config"
	"github.com/updatecli/updatecli/pkg/core/pipeline"
	"github.com/updatecli/updatecli/pkg/core/pipeline/action"
	"github.com/updatecli/updatecli/pkg/core/pipeline/scm"
	"github.com/updatecli/updatecli/pkg/core/pipeline/target"
	"github.com/updatecli/updatecli/pkg/core/result"
)

func pipelineWithTargetResult(name, targetResult string, changed bool) *pipeline.Pipeline {
	p := &pipeline.Pipeline{
		Name: name,
		Targets: map[string]target.Target{
			"default": {Result: &result.Target{Result: targetResult, Changed: changed}},
		},
	}
	p.Report.Result = result.SUCCESS
	return p
}

func TestPostCommandSkipReason(t *testing.T) {
	tests := []struct {
		name     string
		earlier  []*pipeline.Pipeline
		wantSkip bool
	}{
		{
			name:    "runs when a pipeline it follows changed something",
			earlier: []*pipeline.Pipeline{pipelineWithTargetResult("a", result.SUCCESS, false), pipelineWithTargetResult("b", result.ATTENTION, true)},
		},
		{
			name:     "skips when nothing changed",
			earlier:  []*pipeline.Pipeline{pipelineWithTargetResult("a", result.SUCCESS, false), pipelineWithTargetResult("b", result.SKIPPED, false)},
			wantSkip: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := pipelineWithTargetResult("post", result.SKIPPED, false)
			p.PostCommandOf = tt.earlier

			assert.Equal(t, tt.wantSkip, postCommandSkipReason(p) != "")
		})
	}

	assert.Empty(t, postCommandSkipReason(pipelineWithTargetResult("regular", result.SUCCESS, false)),
		"a pipeline without post command never skips")
}

func TestIdlePostCommandSkipsActionsOnly(t *testing.T) {
	post := pipelineWithTargetResult("post", result.SKIPPED, false)
	post.PostCommandOf = []*pipeline.Pipeline{pipelineWithTargetResult("a", result.SUCCESS, false)}

	skipPostCommandPipeline(post, "idle")

	assert.Equal(t, result.SKIPPED, post.Report.Result)
	assert.True(t, post.PostCommandIdle)
	assert.Equal(t, "idle", post.Targets["default"].Result.Description)

	// The shared pull request is still cleaned up by the pipelines it follows.
	e := Engine{Pipelines: []*pipeline.Pipeline{post}}
	assert.False(t, e.skipsActions(post))
}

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

	got := postCommandManifest(postCommandGroup{spec: spec}, command, "default", "deps: cargo (post command)")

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
