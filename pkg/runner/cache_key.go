// SPDX-License-Identifier: MIT

package runner

import (
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/evcorehq/octane/pkg/cache"
	"github.com/evcorehq/octane/pkg/story/ast"
)

// buildCacheKey returns the cache key of a story node (ADR 0016). The key
// covers everything the runner knows that can change the result: the
// addresses of the CSMS, the versions, the text of the story and of its
// prerequisites, and the values of the run. It holds no password.
func buildCacheKey(params execParams) (cache.Key, error) {
	storyAST := params.storyNode.story
	cfg := params.cfg

	endpointSHA, err := endpointSHA(cfg)
	if err != nil {
		return cache.Key{}, err
	}

	storySHA, err := storySHA(storyAST, params.storyIdx)
	if err != nil {
		return cache.Key{}, err
	}

	parameterSHA, err := hashJSON([]any{cfg.Parameters, cfg.Values})
	if err != nil {
		return cache.Key{}, err
	}

	return cache.Key{
		TestID:          storyAST.Meta.ID,
		ScopeKey:        cacheScope(params.storyNode, params.runID),
		CSMSEndpointSHA: endpointSHA,
		OctaneVersion:   cfg.OctaneVersion,
		OCPPVersion:     resolveOCPPVersion(storyAST.Meta.Tags, cfg.OCPPVersion),
		StoryContentSHA: storySHA,
		ParameterSHA:    parameterSHA,
	}, nil
}

// cacheScope returns the scope of a cached result: the run for a per-run
// prerequisite, nothing for a global one, and else the scope of the node.
func cacheScope(node storyNode, runID string) string {
	for _, dep := range node.story.Meta.Depends {
		if dep.Scope == ast.ScopePerRun {
			return runID
		}

		if dep.Scope == ast.ScopeGlobal {
			return emptyString
		}
	}

	return node.scopeKey
}

// endpointSHA returns the hash of how the stations reach the CSMS: its
// addresses, the client certificates, and whether operator steps run.
func endpointSHA(cfg Config) (string, error) {
	var certificates [][]byte

	for _, certificate := range []*tls.Certificate{
		cfg.Security.StationCertificate, cfg.Security.ExpiredCertificate, cfg.Security.OtherCertificate,
	} {
		if certificate != nil {
			certificates = slices.Concat(certificates, certificate.Certificate)
		}

		// Two chains must not look like one.
		certificates = append(certificates, nil)
	}

	return hashJSON([]any{
		cfg.CSMSEndpoint,
		cfg.Security.BasicAuthURL,
		cfg.Security.TLSURL,
		cfg.Security.ClientCertificateURL,
		cfg.Security.TLSECDSAURL,
		cfg.Security.ClientCertificateECDSAURL,
		certificates,
		cfg.InsecureSkipVerify,
		cfg.Control != nil,
	})
}

// storySHA returns the hash of a story and of all its prerequisites. The
// path of a file is not part of it, so a cache works in another folder.
func storySHA(storyAST *ast.Story, storyIdx storyIndex) (string, error) {
	stories := slices.Clone(collectPrerequisites([]*ast.Story{storyAST}, storyIdx))

	for index, one := range stories {
		withoutPath := *one
		withoutPath.Path = emptyString
		stories[index] = &withoutPath
	}

	return hashJSON(stories)
}

// hashJSON returns the SHA-256 of value as JSON, in hexadecimal form.
func hashJSON(value any) (string, error) {
	text, err := json.Marshal(value)
	if err != nil {
		return emptyString, fmt.Errorf("runner: hash cache key: %w", err)
	}

	sum := sha256Of(text)

	return hex.EncodeToString(sum[:]), nil
}
