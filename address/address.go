// Package address handles the bech32 address prefix of a chain.
//
// Every chain picks one account prefix, for example "demo", and the other
// prefixes are derived from it the way Cosmos SDK does: "demovaloper" for
// validator operators, "demovalcons" for consensus keys, and a "pub" form of
// each for public keys.
package address

import (
	"fmt"
	"regexp"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
)

// The prefix leaves room for the longest suffix, "valconspub", inside the
// bech32 human readable part limit.
var prefixRe = regexp.MustCompile(`^[a-z][a-z0-9]{1,15}$`)

// reserved are prefixes that belong to other well known chains. Using them
// would make addresses look like they live on another network.
var reserved = map[string]bool{
	"cosmos": true, "osmo": true, "juno": true, "stars": true, "akash": true,
	"terra": true, "kava": true, "secret": true, "bc": true, "tb": true,
}

// Prefix is the account prefix of a chain.
type Prefix string

// Validate checks that the prefix is a usable bech32 prefix of a new chain.
func (p Prefix) Validate() error {
	if !prefixRe.MatchString(string(p)) {
		return fmt.Errorf("address: prefix %q must be 2 to 16 lower case letters or digits starting with a letter", string(p))
	}
	if reserved[string(p)] {
		return fmt.Errorf("address: prefix %q belongs to another network, choose your own", string(p))
	}
	return nil
}

// Account is the prefix of account addresses, for example "demo".
func (p Prefix) Account() string { return string(p) }

// AccountPub is the prefix of account public keys.
func (p Prefix) AccountPub() string { return string(p) + "pub" }

// ValidatorOperator is the prefix of validator operator addresses.
func (p Prefix) ValidatorOperator() string { return string(p) + "valoper" }

// ValidatorOperatorPub is the prefix of validator operator public keys.
func (p Prefix) ValidatorOperatorPub() string { return string(p) + "valoperpub" }

// ValidatorConsensus is the prefix of consensus addresses.
func (p Prefix) ValidatorConsensus() string { return string(p) + "valcons" }

// ValidatorConsensusPub is the prefix of consensus public keys.
func (p Prefix) ValidatorConsensusPub() string { return string(p) + "valconspub" }

// Apply sets all six prefixes on an SDK config. It returns an error instead
// of panicking when the config was already sealed.
func (p Prefix) Apply(cfg *sdk.Config) (err error) {
	if err := p.Validate(); err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("address: cannot set prefix %q: %v", string(p), r)
		}
	}()
	cfg.SetBech32PrefixForAccount(p.Account(), p.AccountPub())
	cfg.SetBech32PrefixForValidator(p.ValidatorOperator(), p.ValidatorOperatorPub())
	cfg.SetBech32PrefixForConsensusNode(p.ValidatorConsensus(), p.ValidatorConsensusPub())
	return nil
}

// Check verifies that addr is a well formed account address with this prefix.
func (p Prefix) Check(addr string) error {
	hrp, _, err := bech32.DecodeAndConvert(addr)
	if err != nil {
		return fmt.Errorf("address: %q is not a valid bech32 address: %w", addr, err)
	}
	if hrp != p.Account() {
		return fmt.Errorf("address: %q has prefix %q, want %q", addr, hrp, p.Account())
	}
	return nil
}

// Convert re-encodes an address with another prefix. The underlying bytes do
// not change, so the same key owns the address on both chains.
func Convert(addr string, to Prefix) (string, error) {
	_, raw, err := bech32.DecodeAndConvert(addr)
	if err != nil {
		return "", fmt.Errorf("address: %q is not a valid bech32 address: %w", addr, err)
	}
	// Only the format is checked here: showing an address with the prefix of
	// another network is a legitimate use even though no new chain may pick it.
	if !prefixRe.MatchString(string(to)) {
		return "", fmt.Errorf("address: prefix %q must be 2 to 16 lower case letters or digits starting with a letter", string(to))
	}
	return bech32.ConvertAndEncode(to.Account(), raw)
}
