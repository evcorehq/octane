// SPDX-License-Identifier: MIT

package runner

import (
	"fmt"
	"io/fs"
	"slices"
	"sync"

	"github.com/evcorehq/octane/pkg/score"
	"github.com/evcorehq/octane/pkg/story"
	"github.com/evcorehq/octane/pkg/story/ast"
	"github.com/evcorehq/octane/scenarios"
)

// Catalog returns every story that comes with OCTANE, once for each OCPP version
// that it declares, with the ids that a run gives them. A score counts the ones
// that did not run as 0.
func Catalog() ([]score.Story, error) {
	stories, err := loadCatalog()

	return slices.Clone(stories), err
}

// loadCatalog parses the stories once: they are part of the binary, and each report
// needs them.
var loadCatalog = sync.OnceValues(parseCatalog)

func parseCatalog() ([]score.Story, error) {
	paths, err := fs.Glob(scenarios.Files, "*/*.story")
	if err != nil {
		return nil, fmt.Errorf("list the stories of OCTANE: %w", err)
	}

	parsed := make([]*ast.Story, len(paths))
	for index, path := range paths {
		text, err := scenarios.Files.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read a story of OCTANE: %w", err)
		}

		parsed[index], err = story.Parse(path, text)
		if err != nil {
			return nil, fmt.Errorf("parse a story of OCTANE: %w", err)
		}
	}

	expanded := expandVersions(parsed, "")
	stories := make([]score.Story, len(expanded))

	for index, one := range expanded {
		stories[index] = score.Story{ID: one.Meta.ID, OCPPVersion: resolveOCPPVersion(one.Meta.Tags, "")}
		if one.Meta.SpecRef != nil {
			stories[index].SpecRef = *one.Meta.SpecRef
		}
	}

	return stories, nil
}
