package autodiscovery

import (
	"fmt"

	"github.com/updatecli/updatecli/pkg/plugins/resources/shell"
)

const postCommandKey = "postcommand"

// PostCommandSpec holds the "postcommand" setting, shared by every crawler.
type PostCommandSpec struct {
	// "postcommand" defines a shell command run once after the pipelines sharing a pipeline ID,
	// on the same working branch, so its changes land in the same pull request.
	//
	// default:
	//   empty, no command runs.
	//
	// remark:
	//   * it accepts the settings of a "shell" target, such as "command", "environments" and "changedif".
	//   * it runs once per pull request: once per crawler run with "groupby: all" or in a group,
	//     and once per dependency with "groupby: individual".
	//   * it only runs when one of those pipelines changed something during the same Updatecli run,
	//     so a pull request already up to date doesn't run it again.
	//   * it runs in the repository directory of the autodiscovery scm, or in the autodiscovery
	//     working directory without one.
	//   * as with any "shell" target, "DRY_RUN" is set to "true" during "diff", where the command must change nothing.
	//   * typical use: regenerating files derived from what the crawler updated, such as a Bazel lockfile
	//     repinned from "Cargo.lock".
	//
	// example:
	//   ```
	//   postcommand:
	//     command: |
	//       [ "$DRY_RUN" = "true" ] && exit 0
	//       CARGO_BAZEL_REPIN=true bazel mod tidy
	//     environments:
	//       - name: PATH
	//       - name: HOME
	//     changedif:
	//       kind: file/checksum
	//       spec:
	//         files:
	//           - MODULE.bazel.lock
	//   ```
	//
	PostCommand *shell.Spec `yaml:",omitempty"`
}

// popPostCommand removes "postcommand" from a crawler spec and validates it.
// It returns the spec left for the crawler, and the post command, nil when unset.
func popPostCommand(spec any) (any, any, error) {
	specMap, ok := asMap(spec)
	if !ok {
		return spec, nil, nil
	}

	postCommand, found := popKey(specMap, postCommandKey)
	if !found {
		return spec, nil, nil
	}

	if postCommand == nil {
		return specMap, nil, nil
	}

	if _, err := shell.New(postCommand); err != nil {
		return nil, nil, fmt.Errorf("%q: %w", postCommandKey, err)
	}

	return specMap, postCommand, nil
}
