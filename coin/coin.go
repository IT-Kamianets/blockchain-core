// Package coin describes the native coin of a chain: its base and display
// denominations, symbol and decimals, and converts amounts between them.
//
// One display unit equals 10^Exponent base units. For example a chain whose
// coin is "demo" with exponent 6 stores amounts in "udemo" (micro demo):
// 1 demo = 1,000,000 udemo.
package coin

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// MaxExponent is the largest supported number of decimals.
const MaxExponent = 18

var symbolRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,11}$`)

// siPrefixes maps an exponent to the conventional prefix of the base denom.
var siPrefixes = map[uint32]string{
	3:  "m",
	6:  "u",
	9:  "n",
	12: "p",
	15: "f",
	18: "a",
}

// Metadata is the description of a coin.
type Metadata struct {
	// Name is the human readable name, for example "Demo Coin".
	Name string `json:"name" yaml:"name"`
	// Symbol is the ticker, 2 to 12 upper case letters or digits.
	Symbol string `json:"symbol" yaml:"symbol"`
	// Description is optional free text.
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
	// Base is the smallest unit stored on chain, for example "udemo".
	Base string `json:"base" yaml:"base"`
	// Display is the unit people read, for example "demo".
	Display string `json:"display" yaml:"display"`
	// Exponent is how many decimals Display has over Base.
	Exponent uint32 `json:"exponent" yaml:"exponent"`
}

// New builds metadata for a coin and derives the base denom from the display
// denom with the conventional SI prefix: exponent 6 gives "u" (udemo), 9 gives
// "n", 18 gives "a" and so on. Exponent 0 uses the display denom as the base.
func New(name, symbol, display string, exponent uint32) (Metadata, error) {
	base := display
	if exponent != 0 {
		p, ok := siPrefixes[exponent]
		if !ok {
			return Metadata{}, fmt.Errorf("coin: no conventional base prefix for exponent %d, set Base explicitly", exponent)
		}
		base = p + display
	}
	m := Metadata{Name: name, Symbol: symbol, Display: display, Base: base, Exponent: exponent}
	return m, m.Validate()
}

// Validate checks the metadata.
func (m Metadata) Validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return errors.New("coin: name is empty")
	}
	if !symbolRe.MatchString(m.Symbol) {
		return fmt.Errorf("coin: symbol %q must be 2 to 12 upper case letters or digits starting with a letter", m.Symbol)
	}
	if err := sdk.ValidateDenom(m.Base); err != nil {
		return fmt.Errorf("coin: base denom: %w", err)
	}
	if err := sdk.ValidateDenom(m.Display); err != nil {
		return fmt.Errorf("coin: display denom: %w", err)
	}
	if m.Exponent > MaxExponent {
		return fmt.Errorf("coin: exponent %d is larger than %d", m.Exponent, MaxExponent)
	}
	if m.Exponent == 0 && m.Base != m.Display {
		return fmt.Errorf("coin: exponent 0 requires base and display to be equal, got %q and %q", m.Base, m.Display)
	}
	if m.Exponent > 0 && m.Base == m.Display {
		return fmt.Errorf("coin: base and display are both %q but exponent is %d", m.Base, m.Exponent)
	}
	return nil
}

// Bank returns the metadata in the form the bank module stores in genesis.
func (m Metadata) Bank() banktypes.Metadata {
	units := []*banktypes.DenomUnit{{Denom: m.Base, Exponent: 0}}
	if m.Exponent > 0 {
		units = append(units, &banktypes.DenomUnit{Denom: m.Display, Exponent: m.Exponent})
	}
	return banktypes.Metadata{
		Description: m.Description,
		DenomUnits:  units,
		Base:        m.Base,
		Display:     m.Display,
		Name:        m.Name,
		Symbol:      m.Symbol,
	}
}

// FromBank reads metadata back from a bank module record.
func FromBank(b banktypes.Metadata) (Metadata, error) {
	var exp uint32
	for _, u := range b.DenomUnits {
		if u.Denom == b.Display {
			exp = u.Exponent
		}
	}
	m := Metadata{
		Name: b.Name, Symbol: b.Symbol, Description: b.Description,
		Base: b.Base, Display: b.Display, Exponent: exp,
	}
	return m, m.Validate()
}

// Coin returns an amount of base units as an sdk.Coin of this denom.
func (m Metadata) Coin(amount sdkmath.Int) sdk.Coin {
	return sdk.NewCoin(m.Base, amount)
}

// ToBase converts a decimal display amount such as "1.5" into base units.
// It fails when the amount has more decimals than the coin supports, so no
// value is ever silently rounded.
func (m Metadata) ToBase(display string) (sdkmath.Int, error) {
	d, err := sdkmath.LegacyNewDecFromStr(strings.TrimSpace(display))
	if err != nil {
		return sdkmath.Int{}, fmt.Errorf("coin: invalid amount %q: %w", display, err)
	}
	if d.IsNegative() {
		return sdkmath.Int{}, fmt.Errorf("coin: amount %q is negative", display)
	}
	scaled := d.Mul(sdkmath.LegacyNewDecFromInt(pow10(m.Exponent)))
	if !scaled.IsInteger() {
		return sdkmath.Int{}, fmt.Errorf("coin: amount %q has more than %d decimals", display, m.Exponent)
	}
	return scaled.TruncateInt(), nil
}

// ToDisplay formats an amount of base units as a decimal display amount,
// without trailing zeros: 1500000 with exponent 6 gives "1.5".
func (m Metadata) ToDisplay(amount sdkmath.Int) string {
	if m.Exponent == 0 {
		return amount.String()
	}
	neg := amount.IsNegative()
	digits := amount.Abs().String()
	if len(digits) <= int(m.Exponent) {
		digits = strings.Repeat("0", int(m.Exponent)-len(digits)+1) + digits
	}
	cut := len(digits) - int(m.Exponent)
	whole, frac := digits[:cut], strings.TrimRight(digits[cut:], "0")
	out := whole
	if frac != "" {
		out += "." + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

func pow10(n uint32) sdkmath.Int {
	return sdkmath.NewIntFromBigInt(new(big.Int).Exp(big.NewInt(10), new(big.Int).SetUint64(uint64(n)), nil))
}
