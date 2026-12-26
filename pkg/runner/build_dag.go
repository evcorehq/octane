// SPDX-License-Identifier: MIT

package runner

import (
	"errors"
	"fmt"

	"github.com/evcorehq/octane/pkg/runner/internal/dag"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// storyNode is the internal representation of a single DAG node
// before results are collected. It pairs the original AST with the
// scope-specific execution key used for cache isolation.
type storyNode struct {
	// story is the parsed .story AST.
	story *ast.Story

	// scopeKey is the scope-specific identifier for this node.
	// For per-station scope it is the station handle ("CP01");
	// for per-run scope it is the run ID; for global scope it is
	// the empty string.
	scopeKey string

	// nodeID is the unique DAG node identifier combining the story
	// ID and scope key: "<story_id>/<scope_key>" or simply
	// "<story_id>" when scopeKey is empty.
	nodeID string
}

// makeNodeID builds the canonical DAG node identifier for a story
// and its scope key. The format is "<storyID>/<scopeKey>" when
// scopeKey is non-empty, or simply "<storyID>" for global scope.
func makeNodeID(storyID, scopeKey string) string {
	if scopeKey == "" {
		return storyID
	}

	return storyID + "/" + scopeKey
}

// ErrCycle is returned by [Run] when the dependency graph contains
// a cycle. The underlying *dag.CycleError carries the offending edges.
// Callers may use errors.As to extract edge details:
//
//	var cycle *dag.CycleError
//	if errors.As(err, &cycle) { ... }
var ErrCycle = errors.New("runner: dependency cycle detected")

// storyIndex maps story ID to its parsed AST for O(1) prerequisite
// lookup.
type storyIndex map[string]*ast.Story

// buildDAGResult is the output of buildDAG.
type buildDAGResult struct {
	// graph is the constructed dependency graph.
	graph *dag.Graph

	// nodes is a slice of storyNode values in the same insertion
	// order as the DAG nodes. Used by the traversal layer.
	nodes []storyNode

	// index maps nodeID → position in nodes for O(1) lookup.
	index map[string]int

	// stories holds the stories of the nodes.
	stories storyIndex
}

// buildDAG constructs the dependency DAG from the provided stories.
//
// Each story is expanded into one node per station that its Meta section
// declares. A prerequisite is expanded instead into the scopes that its
// dependents ask for: the station of the dependent, the run, or one global
// node.
//
// buildDAG returns ErrCycle (wrapping *dag.CycleError) when a cycle
// is detected during edge insertion.
func buildDAG(stories []*ast.Story, runID string) (*buildDAGResult, error) {
	result := &buildDAGResult{
		graph:   dag.New(),
		index:   make(map[string]int, len(stories)),
		stories: make(storyIndex, len(stories)),
	}

	for _, storyAST := range stories {
		result.stories[storyAST.Meta.ID] = storyAST
	}

	prerequisites := prerequisiteIDs(stories)

	for _, storyAST := range stories {
		if prerequisites[storyAST.Meta.ID] {
			continue
		}

		for _, station := range stationHandles(storyAST) {
			result.addNode(storyAST, station)
		}
	}

	for _, storyAST := range stories {
		if len(storyAST.Meta.Depends) == 0 {
			continue
		}

		for _, station := range stationHandles(storyAST) {
			err := result.addDependencies(storyAST, station, runID)
			if err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

// prerequisiteIDs returns the ids that the stories depend on.
func prerequisiteIDs(stories []*ast.Story) map[string]bool {
	ids := make(map[string]bool)

	for _, storyAST := range stories {
		for _, dep := range storyAST.Meta.Depends {
			ids[dep.ID] = true
		}
	}

	return ids
}

// stationHandles returns the handles of the stations that a story declares,
// one at least: "CP01", "CP02", …
func stationHandles(storyAST *ast.Story) []string {
	handles := make([]string, max(storyAST.Meta.Stations, 1))
	for idx := range handles {
		handles[idx] = fmt.Sprintf("CP%02d", idx+1)
	}

	return handles
}

// addNode adds the node of a story in one scope, unless it exists, and returns
// its id.
func (r *buildDAGResult) addNode(storyAST *ast.Story, scopeKey string) string {
	nodeID := makeNodeID(storyAST.Meta.ID, scopeKey)

	if _, exists := r.index[nodeID]; !exists {
		r.graph.AddNode(dag.Node{ID: nodeID})
		r.index[nodeID] = len(r.nodes)
		r.nodes = append(r.nodes, storyNode{story: storyAST, scopeKey: scopeKey, nodeID: nodeID})
	}

	return nodeID
}

// addDependencies adds the node of a story for one station, the nodes of its
// prerequisites, and the edges between them. A prerequisite that is not in the
// loaded set is ignored.
func (r *buildDAGResult) addDependencies(storyAST *ast.Story, station, runID string) error {
	dependent := r.addNode(storyAST, station)

	for _, dep := range storyAST.Meta.Depends {
		prerequisite, ok := r.stories[dep.ID]
		if !ok {
			continue
		}

		var scopeKey string

		switch dep.Scope {
		case ast.ScopePerStation:
			scopeKey = station
		case ast.ScopePerRun:
			scopeKey = runID
		case ast.ScopeGlobal:
		default:
			continue
		}

		err := r.graph.AddEdge(dag.Edge{From: r.addNode(prerequisite, scopeKey), To: dependent})
		if err != nil {
			return fmt.Errorf("%w: %w", ErrCycle, err)
		}
	}

	return nil
}
