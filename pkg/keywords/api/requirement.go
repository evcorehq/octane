// SPDX-License-Identifier: MIT

package api

// RequirementError is the error of a keyword that knows which requirement the
// CSMS broke, for example that an answer repeats the message id. The report
// names this requirement in place of the one of the step (ADR 0042).
type RequirementError struct {
	// Requirement is a reference to the specification of the OCPP version,
	// such as "A00.FR.508" or "Part 4 section 4.1.4".
	Requirement string

	// Err says what is wrong.
	Err error
}

// Error returns the text of Err.
func (e *RequirementError) Error() string {
	return e.Err.Error()
}

// Unwrap returns Err.
func (e *RequirementError) Unwrap() error {
	return e.Err
}

// BrokenRequirements returns the requirement of each [RequirementError] in the
// tree of err, in the order of the tree.
func BrokenRequirements(err error) []string {
	if broken, ok := err.(*RequirementError); ok { //nolint:errorlint // this function walks the tree itself
		return []string{broken.Requirement}
	}

	var requirements []string

	switch wrapper := err.(type) { //nolint:errorlint // as above
	case interface{ Unwrap() error }:
		return BrokenRequirements(wrapper.Unwrap())
	case interface{ Unwrap() []error }:
		for _, one := range wrapper.Unwrap() {
			requirements = append(requirements, BrokenRequirements(one)...)
		}
	default:
	}

	return requirements
}

// MissingStepError says that a step has nothing to check, because an earlier
// step did not do its work: for example it waits for the answer to a message
// that no step could send. Such a step says nothing about its requirement.
type MissingStepError string

// Error returns the text of e.
func (e MissingStepError) Error() string {
	return string(e)
}
