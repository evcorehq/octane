// SPDX-License-Identifier: MIT

package runner

import (
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/keywords/api"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// expandVersions makes one story for each OCPP version that a story declares
// (ADR 0030). The one for the first version keeps the id. The others get the
// version after it, for example "station_boot_accepted@2.1".
//
// A prerequisite of a story is the one for the same version, when there is one.
//
// A story that declares no version runs in runVersion, the one of the run.
func expandVersions(stories []*ast.Story, runVersion string) []*ast.Story {
	expanded := make([]*ast.Story, 0, len(stories))
	ids := map[versionedID]string{}

	for _, storyAST := range stories {
		versions := declaredVersions(storyAST.Meta.Tags)
		if len(versions) == 0 {
			expanded = append(expanded, storyAST)

			continue
		}

		for index, version := range versions {
			one := forVersion(storyAST, version)
			if index > 0 {
				one.Meta.ID += "@" + version.String()
			}

			ids[versionedID{id: storyAST.Meta.ID, version: version}] = one.Meta.ID
			expanded = append(expanded, one)
		}
	}

	for _, storyAST := range expanded {
		version, ok := api.ParseOCPPVersion(resolveOCPPVersion(storyAST.Meta.Tags, runVersion))
		if ok {
			storyAST.Meta.Depends = dependsFor(storyAST.Meta.Depends, version, ids)
		}
	}

	return expanded
}

// versionedID names a story and one of the versions that it declares.
type versionedID struct {
	id      string
	version api.OCPPVersion
}

// forVersion returns a copy of storyAST that declares version only.
func forVersion(storyAST *ast.Story, version api.OCPPVersion) *ast.Story {
	one := *storyAST

	one.Meta.Tags = slices.DeleteFunc(slices.Clone(storyAST.Meta.Tags), func(tag string) bool {
		other, ok := versionOfTag(tag)

		return ok && other != version
	})

	return &one
}

// dependsFor returns depends with the ids of the stories for version.
func dependsFor(
	depends []ast.Dependency,
	version api.OCPPVersion,
	ids map[versionedID]string,
) []ast.Dependency {
	depends = slices.Clone(depends)

	for index, dependency := range depends {
		id, ok := ids[versionedID{id: dependency.ID, version: version}]
		if ok {
			depends[index].ID = id
		}
	}

	return depends
}

// filterByOCPPVersion removes the stories whose tags declare another OCPP
// version. A story that declares none runs in any version.
func filterByOCPPVersion(
	stories []*ast.Story,
	version string,
) []*ast.Story {
	return slices.DeleteFunc(slices.Clone(stories), func(storyAST *ast.Story) bool {
		declared, ok := declaredVersion(storyAST.Meta.Tags)

		return ok && declared.String() != version
	})
}

// declaredVersion returns the OCPP version that the tags of a story declare,
// such as "ocpp2.0.1" or "2.0.1", and false when they declare none. After
// [expandVersions] a story declares one version at most.
func declaredVersion(tags []string) (api.OCPPVersion, bool) {
	versions := declaredVersions(tags)
	if len(versions) == 0 {
		return 0, false
	}

	return versions[0], true
}

// declaredVersions returns the OCPP versions that the tags of a story declare,
// in the order of the tags.
func declaredVersions(tags []string) []api.OCPPVersion {
	var versions []api.OCPPVersion

	for _, tag := range tags {
		version, ok := versionOfTag(tag)
		if ok && !slices.Contains(versions, version) {
			versions = append(versions, version)
		}
	}

	return versions
}

// versionOfTag returns the OCPP version that a tag names.
func versionOfTag(tag string) (api.OCPPVersion, bool) {
	return api.ParseOCPPVersion(strings.TrimPrefix(tag, "ocpp"))
}

// resolveOCPPVersion determines the OCPP version string to use for
// keyword resolution: the one that the story's tags declare, or else the
// config's OCPPVersion, or else 1.6.
func resolveOCPPVersion(tags []string, cfgVersion string) string {
	declared, ok := declaredVersion(tags)

	switch {
	case ok:
		return declared.String()
	case cfgVersion != "":
		return cfgVersion
	default:
		return api.OCPP16.String()
	}
}

// parseOCPPVersion converts a version string to api.OCPPVersion. A string
// that names no version of OCTANE gives OCPP 1.6, the default.
func parseOCPPVersion(text string) api.OCPPVersion {
	version, ok := api.ParseOCPPVersion(text)
	if !ok {
		return api.OCPP16
	}

	return version
}
