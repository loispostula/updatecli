package cargopackage

import (
	"github.com/updatecli/updatecli/pkg/plugins/utils/age"
	"github.com/updatecli/updatecli/pkg/plugins/utils/cargo"
	"github.com/updatecli/updatecli/pkg/plugins/utils/version"
)

/*
"cargopackage" defines the specification for retrieving a Cargo package version from a registry.
It can be used as a "source" or a "condition".
*/
type Spec struct {
	// "indexurl" defines the registry URL.
	//
	// deprecated:
	//   * use "registry.url" instead.
	//   * it is ignored when "registry.url" is set.
	//
	IndexUrl string `yaml:",omitempty" jsonschema:"-"`
	// "registry" defines the Cargo registry to query.
	//
	// compatible:
	//   * source
	//   * condition
	//
	// default:
	//   the crates.io API, https://crates.io/api/v1/crates
	//
	// remark:
	//   * in a condition with an scm, the scm directory is used as the registry root directory
	//     and "registry.url" and "registry.rootdir" are ignored.
	//
	Registry cargo.Registry `yaml:",omitempty"`
	// "package" defines the name of the Cargo package.
	//
	// compatible:
	//   * source
	//   * condition
	//
	// remark:
	//   * it is required.
	//
	// example:
	//   * package: serde
	//
	Package string `yaml:",omitempty" jsonschema:"required"`
	// "version" defines the package version to check.
	//
	// compatible:
	//   * condition
	//
	// default:
	//   the output of the associated source.
	//
	// example:
	//   * version: 1.0.0
	//
	Version string `yaml:",omitempty"`
	// "versionfilter" defines the version pattern and its kind, such as regex, semver or latest.
	//
	// compatible:
	//   * source
	//
	// default:
	//   kind: latest
	//
	// remark:
	//   * yanked versions are ignored.
	//
	VersionFilter version.Filter `yaml:",omitempty"`
	// "age" defines the minimum or maximum age a release must have to be considered.
	//
	// compatible:
	//   * source
	//   * condition
	//
	// remark:
	//   * the release dates are read from the "created_at" field returned by the crates.io API,
	//     so no extra API call is needed. Versions without a release date are ignored.
	//   * a registry not reporting "created_at", such as a registry index from "registry.rootdir"
	//     or most private registries from "registry.url", gives no release date, so the age filter
	//     can't be applied to it.
	//   * a source is skipped, not failed, when no version matches the age window yet, or when
	//     the registry reports no release date.
	//
	// example:
	//   * age:
	//       minimum: 7d
	//
	Age age.Spec `yaml:",omitempty"`
}
