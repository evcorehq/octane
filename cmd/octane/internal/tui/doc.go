// SPDX-License-Identifier: MIT

// Package tui is the terminal interface of octane (ADR 0033). It lists the
// stories, filters and runs them, and shows their steps and OCPP messages.
//
// The interface is a view on package runner. The filters are those of
// [runner.Filter], a run goes through the same function as "octane run", and
// the results are those that the runner reports. The interface decides
// nothing, and shows the command that does the same.
//
// The screen has numbered panes, as lazygit. The side panes choose the story
// that the other panes show. The keys of vim, the arrows and the mouse all
// work.
//
// [Model] is a Bubble Tea model. Its Update takes one message, and a run goes
// on in a command, so the screen never waits for a story.
package tui
