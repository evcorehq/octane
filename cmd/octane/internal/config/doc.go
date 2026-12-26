// SPDX-License-Identifier: MIT

// Package config loads the configuration of the octane CLI from three
// sources, in ascending priority order:
//
//  1. Built-in defaults ([Default]).
//  2. An octane.yml file on disk ([Load]).
//  3. Environment variables ([ApplyEnv]).
//
// Callers call [Load], pass the result to [ApplyEnv], and then let the
// command-line flags override it.
package config
