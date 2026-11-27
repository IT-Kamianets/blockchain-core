// Package denom defines how modules name the extra coins they create.
//
// The native coin of a chain has a plain denom such as "udemo". Coins that
// users create through the token module are named
//
//	factory/<creator address>/<subdenom>
//
// so that two creators can never take the same name and everyone can see who
// created a coin from its denom alone.
package denom

import (
	"fmt"
	"regexp"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// Prefix is the first path element of every factory denom.
const Prefix = "factory"

// Limits of the parts, chosen so a full denom always passes the SDK limit of
// 128 characters: "factory/" (8) + creator (up to 75) + "/" (1) + subdenom (44).
// 75 is the longest bech32 address: a 16 character prefix with a 32 byte key.
const (
	MaxSubdenomLength = 44
	MaxCreatorLength  = 75
)

var subdenomRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{2,43}$`)

// Factory returns the denom of the coin that creator named subdenom.
func Factory(creator, subdenom string) (string, error) {
	if err := ValidateCreator(creator); err != nil {
		return "", err
	}
	if err := ValidateSubdenom(subdenom); err != nil {
		return "", err
	}
	d := strings.Join([]string{Prefix, creator, subdenom}, "/")
	if err := sdk.ValidateDenom(d); err != nil {
		return "", fmt.Errorf("denom: %w", err)
	}
	return d, nil
}

// Parse splits a factory denom into its creator and subdenom.
func Parse(d string) (creator, subdenom string, err error) {
	parts := strings.Split(d, "/")
	if len(parts) != 3 || parts[0] != Prefix {
		return "", "", fmt.Errorf("denom: %q is not a factory denom, expected %s/<creator>/<subdenom>", d, Prefix)
	}
	if err := ValidateCreator(parts[1]); err != nil {
		return "", "", err
	}
	if err := ValidateSubdenom(parts[2]); err != nil {
		return "", "", err
	}
	return parts[1], parts[2], nil
}

// IsFactory reports whether d is a well formed factory denom.
func IsFactory(d string) bool {
	_, _, err := Parse(d)
	return err == nil
}

// ValidateSubdenom checks the name part: 3 to 44 letters and digits,
// starting with a letter. Separators are not allowed because they would make
// the denom ambiguous.
func ValidateSubdenom(s string) error {
	if !subdenomRe.MatchString(s) {
		return fmt.Errorf("denom: subdenom %q must be 3 to %d letters or digits starting with a letter", s, MaxSubdenomLength)
	}
	return nil
}

// ValidateCreator checks the creator part. It does not decode the address,
// because the prefix depends on the chain; callers check the address with
// their own prefix. It only makes sure the part cannot break the denom.
func ValidateCreator(s string) error {
	if s == "" {
		return fmt.Errorf("denom: creator is empty")
	}
	if len(s) > MaxCreatorLength {
		return fmt.Errorf("denom: creator is longer than %d characters", MaxCreatorLength)
	}
	if strings.ContainsAny(s, "/ \t\n") {
		return fmt.Errorf("denom: creator %q contains a separator", s)
	}
	return nil
}
