// Package fqdn validates fully qualified domain name entries.
package fqdn

import (
	"net"
	"strings"
	"unicode"

	"golang.org/x/net/idna"

	"github.com/Luzifer/named-blacklist/pkg/helpers"
)

const (
	maxDomainNameLength  = 253
	maxDomainLabelLength = 63
)

// IsValidEntry checks the domain names against a validation subset in
// order to find entries not being domains
func IsValidEntry(input string) bool {
	if !isValidForPlainASCIICheck(input) {
		// The character check can reject valid internationalized names.
		// Apply the IDNA lookup rules to those entries.
		_, err := idna.Lookup.ToASCII(input)
		return err == nil
	}

	lower := strings.ToLower(strings.TrimSpace(input))
	if !strings.HasPrefix(lower, "xn--") && !strings.Contains(lower, ".xn--") {
		return true
	}

	// A label beginning with xn-- can pass the character check even when its
	// encoded contents are invalid. Validate the original name with the same
	// conversion used by the renderer so a bad entry is skipped by the provider
	// before it can abort template rendering.
	_, err := helpers.DomainToPunycode(input)
	return err == nil
}

func isValidForPlainASCIICheck(input string) bool {
	input = strings.TrimSpace(input)

	// Reject empty or obviously bogus
	if input == "" || len(input) > maxDomainNameLength {
		return false
	}

	// Must not be an IP address
	if net.ParseIP(input) != nil {
		return false
	}

	// Remove optional trailing dot
	input = strings.TrimSuffix(input, ".")

	labels := strings.Split(input, ".")
	if len(labels) < 2 {
		return false
	}

	for _, label := range labels {
		if len(label) < 1 || len(label) > maxDomainLabelLength {
			return false
		}

		for _, r := range label {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
				continue
			}
			return false
		}
	}

	return true
}
