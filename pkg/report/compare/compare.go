// SPDX-License-Identifier: MIT

package compare

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// ErrSameRun is returned by [Compare] for two reports of one run, which always
// match. A directory of reports stands for its last run.
var ErrSameRun = errors.New("the two reports are of the same run")

// Options changes what Compare treats as a free value.
type Options struct {
	// IgnoreFields names more payload fields whose value is free, on top of
	// interval. Naming transactionId turns off its first-use check. Compare checks that such a field is
	// present in both payloads, not its value. A name matches the field at
	// any depth.
	IgnoreFields []string
}

// Difference is one way in which the other report differs from the base
// report.
type Difference struct {
	// Story is the story as "<testId>/<scopeKey>".
	Story string
	// Frame is the position of the frame in the story's trace, from 1.
	// It is 0 when the difference is not about one frame.
	Frame int
	// Message says what differs, naming the base and the other value.
	Message string
}

// String returns the difference as one line, for example
// "boot_notification/CP01: frame 2: CALLRESULT BootNotification:
// payload.status is "Accepted" in base, "Rejected" in other".
func (d Difference) String() string {
	if d.Frame == 0 {
		return d.Story + ": " + d.Message
	}

	return fmt.Sprintf("%s: frame %d: %s", d.Story, d.Frame, d.Message)
}

// Compare compares two octane.json reports and returns every difference,
// sorted by story. It returns no difference when the reports match. It
// returns an error when a report is not a valid octane.json report.
//
// For each story, Compare reports the first frame that differs and then
// stops comparing that story's frames, because every frame after a missing
// or extra frame would differ too.
func Compare(base, other []byte, opts Options) ([]Difference, error) {
	baseReport, err := parseReport("base", base)
	if err != nil {
		return nil, err
	}

	otherReport, err := parseReport("other", other)
	if err != nil {
		return nil, err
	}

	if baseReport.RunID != "" && baseReport.RunID == otherReport.RunID {
		return nil, fmt.Errorf("%w: %s", ErrSameRun, baseReport.RunID)
	}

	free := freeFields(opts)
	otherStories := map[string]story{}

	for _, st := range otherReport.Stories {
		otherStories[st.key()] = st
	}

	var diffs []Difference

	for _, baseStory := range baseReport.Stories {
		key := baseStory.key()

		otherStory, ok := otherStories[key]
		if !ok {
			diffs = append(diffs, Difference{Story: key, Message: "story is only in base"})

			continue
		}

		delete(otherStories, key)

		diffs = append(diffs, compareStory(baseStory, otherStory, free)...)
	}

	for key := range otherStories {
		diffs = append(diffs, Difference{Story: key, Message: "story is only in other"})
	}

	slices.SortStableFunc(diffs, func(a, b Difference) int {
		return cmp.Or(cmp.Compare(a.Story, b.Story), cmp.Compare(a.Frame, b.Frame))
	})

	return diffs, nil
}

// freeFields returns the set of free payload field names.
func freeFields(opts Options) map[string]bool {
	free := map[string]bool{}

	for _, name := range defaultFreeFields {
		free[name] = true
	}

	for _, name := range opts.IgnoreFields {
		free[name] = true
	}

	return free
}

// compareStory returns the differences between one story in both reports.
func compareStory(base, other story, free map[string]bool) []Difference {
	key := base.key()

	var diffs []Difference

	if base.Status != other.Status {
		diffs = append(diffs, Difference{
			Story:   key,
			Message: fmt.Sprintf("status is %s in base, %s in other", base.Status, other.Status),
		})
	}

	switch {
	case !base.hasTrace() && !other.hasTrace():
		return diffs
	case !other.hasTrace():
		return append(diffs, Difference{Story: key, Message: "trace is only in base"})
	case !base.hasTrace():
		return append(diffs, Difference{Story: key, Message: "trace is only in other"})
	}

	return append(diffs, compareTraces(base, other, free)...)
}

// compareTraces returns the first frame that differs between two traces of
// the same story, and a difference in frame count when all shared frames
// match.
func compareTraces(base, other story, free map[string]bool) []Difference {
	key := base.key()
	baseFrames := newNormalizer(base.OCPPVersion, free).frames(base.Trace.Frames)
	otherFrames := newNormalizer(other.OCPPVersion, free).frames(other.Trace.Frames)

	shared := min(len(baseFrames), len(otherFrames))

	for idx := range shared {
		if diff := diffFrames(baseFrames[idx], otherFrames[idx]); diff != "" {
			return []Difference{{Story: key, Frame: idx + 1, Message: diff}}
		}
	}

	if len(baseFrames) != len(otherFrames) {
		return []Difference{{
			Story: key,
			Message: fmt.Sprintf(
				"trace has %d frames in base, %d in other",
				len(baseFrames),
				len(otherFrames),
			),
		}}
	}

	return nil
}
