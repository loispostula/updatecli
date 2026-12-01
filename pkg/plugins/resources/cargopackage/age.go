package cargopackage

import (
	"time"

	"github.com/updatecli/updatecli/pkg/core/log"
	"github.com/updatecli/updatecli/pkg/plugins/utils/age"
)

// filterVersionsByAge removes the versions which were published outside of the age
// window defined by the release age spec.
// publishDates maps a version to the "created_at" date returned by the crates.io API.
// Versions without a valid release date are discarded.
func filterVersionsByAge(versions []string, publishDates map[string]string, releaseAge age.Spec) []string {
	if releaseAge.IsZero() {
		return versions
	}

	sanitizedVersions := []string{}
	now := time.Now()

	for _, v := range versions {
		releaseDate, err := time.Parse(time.RFC3339, publishDates[v])
		if err != nil {
			log.Debugf("ignoring version %q because the registry doesn't report any valid release date for it\n", v)
			continue
		}

		if releaseAge.IsOlderThan(releaseDate, &now) {
			log.Debugf("ignoring version %q because its age is below %q (released on %s)\n", v, releaseAge.Minimum, releaseDate)
			continue
		}

		if releaseAge.IsNewerThan(releaseDate, &now) {
			log.Debugf("ignoring version %q because its age is above %q (released on %s)\n", v, releaseAge.Maximum, releaseDate)
			continue
		}

		sanitizedVersions = append(sanitizedVersions, v)
	}

	return sanitizedVersions
}

// datedVersions returns the versions with a valid release date. A version without one is
// discarded by any age filter, so it can't be told apart from a version still cooling down.
func datedVersions(versions []string, publishDates map[string]string) []string {
	dated := []string{}
	for _, v := range versions {
		if _, err := time.Parse(time.RFC3339, publishDates[v]); err == nil {
			dated = append(dated, v)
		}
	}
	return dated
}
