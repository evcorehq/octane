// SPDX-License-Identifier: MIT

package runner

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/evcorehq/octane/pkg/story/ast"
)

// ErrNoStorySelected is returned when the paths, the OCPP version and the
// [Filter] of a run leave no story.
var ErrNoStorySelected = errors.New("no story found")

// ErrDuplicateStory is the error of a run whose story files declare one id
// twice.
var ErrDuplicateStory = errors.New("two story files have the same id")

// ErrUnknownPrerequisite is the error of a run whose stories depend on a story
// that is not in the folders of the run.
var ErrUnknownPrerequisite = errors.New("a story depends on an id that no story has")

// sectionPattern matches the number of a section or a use case of a
// specification, such as "5.13" or "K01", and the letter of a block.
var sectionPattern = regexp.MustCompile(`^([A-Za-z]|[A-Za-z]?\d+(\.\d+)*)$`)

// Filter selects stories (ADR 0033). A story must match every field that is
// set. The zero value selects every story.
type Filter struct {
	// IDs holds story ids. "*" stands for any text. A story matches when it
	// has one of them.
	IDs []string

	// Tags holds tags. A story matches when it has all of them.
	Tags []string

	// Specs holds sections or use cases, such as "5.13" or "K01", the letter
	// of a block, such as "K", or other text. A section also stands for its
	// subsections. A story matches when its Spec-Ref names one of them.
	Specs []string

	// Words holds words. A story matches when all of them are in its name,
	// id, tags, Spec-Ref or path. Case does not count.
	Words []string
}

// IsZero reports whether f selects every story.
func (f Filter) IsZero() bool {
	return len(f.IDs)+len(f.Tags)+len(f.Specs)+len(f.Words) == 0
}

// Match reports whether f selects a story. An id with a broken pattern
// matches nothing; [Select] and [Run] return an error for it.
func (f Filter) Match(storyAST *ast.Story) bool {
	meta := storyAST.Meta

	return f.matchID(meta.ID) &&
		matchAll(f.Tags, func(tag string) bool { return hasTag(meta.Tags, tag) }) &&
		f.matchSpec(meta.SpecRef) &&
		f.matchWords(storyAST)
}

// validate returns an error for an id that is no valid pattern.
func (f Filter) validate() error {
	for _, id := range f.IDs {
		_, err := path.Match(id, "")
		if err != nil {
			return fmt.Errorf("story id %q: %w", id, err)
		}
	}

	return nil
}

// matchID reports whether id is one of f.IDs.
func (f Filter) matchID(id string) bool {
	return len(f.IDs) == 0 || slices.ContainsFunc(f.IDs, func(pattern string) bool {
		matched, err := path.Match(pattern, id)

		return err == nil && matched
	})
}

// matchSpec reports whether the Spec-Ref of a story names one of f.Specs.
func (f Filter) matchSpec(specRef *string) bool {
	if len(f.Specs) == 0 {
		return true
	}

	return specRef != nil && slices.ContainsFunc(f.Specs, func(spec string) bool {
		return namesSpec(*specRef, spec)
	})
}

// matchWords reports whether the texts of a story hold all of f.Words.
func (f Filter) matchWords(storyAST *ast.Story) bool {
	if len(f.Words) == 0 {
		return true
	}

	texts := append([]string{storyAST.Meta.Name, storyAST.Meta.ID, storyAST.Path}, storyAST.Meta.Tags...)
	if storyAST.Meta.SpecRef != nil {
		texts = append(texts, *storyAST.Meta.SpecRef)
	}

	text := strings.ToLower(strings.Join(texts, "\n"))

	return matchAll(f.Words, func(word string) bool {
		return strings.Contains(text, strings.ToLower(word))
	})
}

// matchAll reports whether match is true for every element of wanted.
func matchAll(wanted []string, match func(string) bool) bool {
	return !slices.ContainsFunc(wanted, func(one string) bool { return !match(one) })
}

// hasTag reports whether tags has tag. Case does not count.
func hasTag(tags []string, tag string) bool {
	return slices.ContainsFunc(tags, func(one string) bool { return strings.EqualFold(one, tag) })
}

// namesSpec reports whether specRef names a section, a use case or a block,
// or else has the text spec.
func namesSpec(specRef, spec string) bool {
	if !sectionPattern.MatchString(spec) {
		return strings.Contains(strings.ToLower(specRef), strings.ToLower(spec))
	}

	return slices.ContainsFunc(strings.Fields(specRef), func(word string) bool {
		return inSection(strings.ToLower(strings.Trim(word, "-,;§")), strings.ToLower(spec))
	})
}

// inSection reports whether word is the section spec, a subsection of it, or
// a use case of the block spec.
func inSection(word, spec string) bool {
	rest, found := strings.CutPrefix(word, spec)
	if !found {
		return false
	}

	isBlock := spec[len(spec)-1] > '9'

	return rest == "" || rest[0] == '.' || (isBlock && rest[0] <= '9')
}
