// SPDX-License-Identifier: MIT

package score

import (
	"errors"
	"fmt"
	"slices"
)

// Certificate lists what a certificate asks of a CSMS. The names and ids mean
// nothing to this package.
type Certificate struct {
	OCPPVersion string `json:"ocppVersion"`
	Name        string `json:"name"`
	Cases       []Case `json:"cases"`
}

// Case is one test case of a certificate.
type Case struct {
	ID        string `json:"id"`
	Mandatory bool   `json:"mandatory"`
	// Stories holds the ids of the stories that prove the case.
	Stories []string `json:"stories"`
}

// CertificateScore says how close a CSMS is to a certificate. It is no
// certificate.
type CertificateScore struct {
	Name string `json:"name"`
	// Mandatory is the number of mandatory cases, and Passed how many passed
	// in every run.
	Mandatory int `json:"mandatory"`
	Passed    int `json:"passed"`
	// Ready is true when every mandatory case passed.
	Ready bool `json:"ready"`
	// Missing holds the ids of the mandatory cases that did not pass.
	Missing []string `json:"missing"`
}

// ErrCertificate is returned for a certificate of an OCPP version that does not
// exist.
var ErrCertificate = errors.New("the certificate has an unknown OCPP version")

// checkCertificates returns an error for a mistyped version. A known version that
// no run has is no mistake: one file can hold the certificates of all versions.
func checkCertificates(certificates []Certificate) error {
	for _, one := range certificates {
		if !slices.Contains(allVersions(), one.OCPPVersion) {
			return fmt.Errorf("%w: %s has %q", ErrCertificate, one.Name, one.OCPPVersion)
		}
	}

	return nil
}

// scoreCertificates returns the score for each certificate of a version.
func scoreCertificates(
	version string,
	stories []tally,
	certificates []Certificate,
) []CertificateScore {
	passed := map[string]bool{}
	for _, story := range stories {
		passed[story.id] = story.allPassed()
	}

	var results []CertificateScore

	for _, certificate := range certificates {
		if certificate.OCPPVersion == version {
			results = append(results, certificate.score(passed))
		}
	}

	return results
}

// score rates the CSMS for one certificate. The map passed holds every
// story that passed in every run.
func (c Certificate) score(passed map[string]bool) CertificateScore {
	result := CertificateScore{Name: c.Name, Missing: []string{}}

	for _, one := range c.Cases {
		if !one.Mandatory {
			continue
		}

		result.Mandatory++

		if one.passes(passed) {
			result.Passed++
		} else {
			result.Missing = append(result.Missing, one.ID)
		}
	}

	result.Ready = result.Mandatory > 0 && result.Passed == result.Mandatory

	return result
}

// passes reports whether every story of the case passed. A case without
// stories is not proven.
func (c Case) passes(passed map[string]bool) bool {
	return len(c.Stories) > 0 && !slices.ContainsFunc(c.Stories, func(id string) bool { return !passed[id] })
}
