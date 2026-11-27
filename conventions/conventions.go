// Package conventions holds the naming rules every module of the framework
// follows, so that modules written at different times behave alike and
// clients can rely on the same event and attribute names everywhere.
package conventions

import (
	"fmt"
	"regexp"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
)

var (
	moduleNameRe = regexp.MustCompile(`^[a-z][a-z0-9]{1,31}$`)
	snakeRe      = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
)

// Common event attribute keys. Use these instead of inventing new spellings
// for the same thing.
const (
	AttributeKeyModule    = "module"
	AttributeKeyCreator   = "creator"
	AttributeKeyAdmin     = "admin"
	AttributeKeyNewAdmin  = "new_admin"
	AttributeKeySender    = "sender"
	AttributeKeyRecipient = "recipient"
	AttributeKeyDenom     = "denom"
	AttributeKeyAmount    = "amount"
	AttributeKeyID        = "id"
)

// ValidateModuleName checks a module name: 2 to 32 lower case letters or
// digits, starting with a letter. The name is also the store key, the
// message route prefix and the CLI command, so it has no separators.
func ValidateModuleName(name string) error {
	if !moduleNameRe.MatchString(name) {
		return fmt.Errorf("conventions: module name %q must be 2 to 32 lower case letters or digits starting with a letter", name)
	}
	return nil
}

// EventType returns the event type for something that happened in a module,
// written "<module>_<action>" in snake case, for example "token_minted".
// It fails when the module name or the action does not follow the rules.
func EventType(module, action string) (string, error) {
	if err := ValidateModuleName(module); err != nil {
		return "", err
	}
	if !snakeRe.MatchString(action) {
		return "", fmt.Errorf("conventions: event action %q must be snake case, for example \"minted\" or \"admin_changed\"", action)
	}
	return module + "_" + action, nil
}

// MustEventType is EventType that panics, for package level constants.
func MustEventType(module, action string) string {
	t, err := EventType(module, action)
	if err != nil {
		panic(err)
	}
	return t
}

// GovAuthority returns the address that may change module parameters: the
// account of the governance module. Modules compare the signer of
// their update-params message with it. The string uses the bech32 prefix
// that is configured when the function is called.
func GovAuthority() string {
	return authtypes.NewModuleAddress(govtypes.ModuleName).String()
}
