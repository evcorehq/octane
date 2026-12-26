// SPDX-License-Identifier: MIT

package score

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// The OCPP versions that a score knows.
const (
	ocpp16  = "1.6"
	ocpp201 = "2.0.1"
	ocpp21  = "2.1"
)

// Names of areas that more than one table has, or none.
const (
	areaCore            = "Core"
	areaFirmware        = "Firmware"
	areaLocalList       = "Local list"
	areaReservation     = "Reservation"
	areaSmartCharging   = "Smart charging"
	areaTransport       = "Transport"
	areaSignedFirmware  = "Signed firmware"
	areaCertificates    = "Certificates"
	areaSecurityLog     = "Security log"
	areaStationSecurity = "Station security"
)

// ErrSpecRef is returned for a story whose Spec-Ref names no section or use
// case that belongs to an area.
var ErrSpecRef = errors.New("the Spec-Ref names no known section or use case")

// specPattern matches the first section or use case of a Spec-Ref: the letter
// of a block, a number, and the use case that follows a section.
var specPattern = regexp.MustCompile(`\s[-§]\s?([A-S]?) ?(\d+(?:\.\d+)*)(?: ([A-Z]\d\d)\b)?`)

// blocks holds the functional blocks of OCPP 2.0.1 and 2.1 Part 2.
var blocks = map[string]string{
	"A": "Security",
	"B": "Provisioning",
	"C": "Authorization",
	"D": areaLocalList,
	"E": "Transactions",
	"F": "Remote control",
	"G": "Availability",
	"H": areaReservation,
	"I": "Tariff and cost",
	"J": "Meter values",
	"K": areaSmartCharging,
	"L": areaFirmware,
	"M": areaCertificates,
	"N": "Diagnostics",
	"O": "Display message",
	"P": "Data transfer",
	"Q": "Bidirectional power transfer",
	"R": "DER control",
	"S": "Battery swapping",
}

// basicUseCases holds the use cases of the basic implementation of OCPP 2.0.1
// and 2.1.
var basicUseCases = strings.Fields(`
	B01 B02 B03 B04 B05 B06 B07 B11 B12
	C01 C02 C04
	E01 E02 E03 E05 E06 E07 E08 E09 E10 E11 E12 E13
	G01 G03 G04 G05
	J02 N07 P01 P02
`)

// profiles holds the feature profile of each section of OCPP 1.6 that is not
// in the Core profile.
var profiles = map[string]string{
	"4.4":  areaFirmware,
	"4.5":  areaFirmware,
	"5.1":  areaReservation,
	"5.5":  areaSmartCharging,
	"5.7":  areaSmartCharging,
	"5.9":  areaFirmware,
	"5.10": areaLocalList,
	"5.13": areaReservation,
	"5.15": areaLocalList,
	"5.16": areaSmartCharging,
	"5.17": "Remote trigger",
	"5.19": areaFirmware,
}

// whitepaper holds the area of each section of the OCPP 1.6 Security
// Whitepaper that is not about the security of the station itself.
var whitepaper = map[string]string{
	"5.3":  areaCertificates,
	"5.7":  areaCertificates,
	"5.11": areaCertificates,
	"5.9":  areaSecurityLog,
	"5.13": areaSecurityLog,
	"5.19": areaSignedFirmware,
	"5.21": areaSignedFirmware,
}

// useCase is what a Spec-Ref names.
type useCase struct {
	area      string
	name      string
	essential bool
}

// AreaName returns the name of the area that the Spec-Ref of a story belongs to,
// such as "Smart charging". It is empty when the Spec-Ref names no known section
// or use case.
func AreaName(version, specRef string) string {
	named, err := classify(version, specRef)
	if err != nil {
		return ""
	}

	return named.area
}

// classify returns the use case that the Spec-Ref of a story names first.
func classify(version, specRef string) (useCase, error) {
	match := specPattern.FindStringSubmatch(specRef)
	if match == nil {
		return useCase{}, fmt.Errorf("%w: %q", ErrSpecRef, specRef)
	}

	block, number, named := match[1], match[2], match[3]

	switch version {
	case ocpp16:
		return classify16(specRef, block, number, named)
	case ocpp201, ocpp21:
		return classify2(specRef, block, number)
	default:
		return useCase{}, fmt.Errorf("%w: %q of OCPP %q", ErrSpecRef, specRef, version)
	}
}

// classify16 returns the use case of a section of OCPP 1.6 or of its Security
// Whitepaper.
func classify16(specRef, block, section, named string) (useCase, error) {
	switch {
	case strings.Contains(specRef, "Whitepaper"):
		return classifyWhitepaper(section, named), nil
	case block == "":
		return classifyProfile(section), nil
	default:
		return useCase{}, fmt.Errorf("%w: %q", ErrSpecRef, specRef)
	}
}

// classify2 returns the use case of a block of OCPP 2.0.1 or 2.1.
func classify2(specRef, block, number string) (useCase, error) {
	switch {
	case strings.Contains(specRef, "Part 4"):
		return useCase{area: areaTransport, name: number, essential: true}, nil
	case blocks[block] != "":
		name := block + number

		return useCase{area: blocks[block], name: name, essential: slices.Contains(basicUseCases, name)}, nil
	default:
		return useCase{}, fmt.Errorf("%w: %q", ErrSpecRef, specRef)
	}
}

// classifyProfile returns the use case of a section of OCPP 1.6.
func classifyProfile(section string) useCase {
	if profile, ok := profiles[section]; ok {
		return useCase{area: profile, name: section}
	}

	return useCase{area: areaCore, name: section, essential: true}
}

// classifyWhitepaper returns the use case of a section of the Security
// Whitepaper. Some sections hold more than one use case, which then has a name.
func classifyWhitepaper(section, named string) useCase {
	name := section
	if named != "" {
		name = named
	}

	if area, ok := whitepaper[section]; ok {
		return useCase{area: area, name: name}
	}

	return useCase{area: areaStationSecurity, name: name}
}
