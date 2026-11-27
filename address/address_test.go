package address

import (
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/bech32"
)

func TestValidate(t *testing.T) {
	for _, ok := range []string{"demo", "ab", "mychain1", "abcdefghijklmnop"} {
		if err := Prefix(ok).Validate(); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "a", "Demo", "1demo", "de-mo", "abcdefghijklmnopq", "demo ", "cosmos", "osmo"} {
		if err := Prefix(bad).Validate(); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestDerivedPrefixes(t *testing.T) {
	p := Prefix("demo")
	got := []string{p.Account(), p.AccountPub(), p.ValidatorOperator(), p.ValidatorOperatorPub(), p.ValidatorConsensus(), p.ValidatorConsensusPub()}
	want := []string{"demo", "demopub", "demovaloper", "demovaloperpub", "demovalcons", "demovalconspub"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("prefix %d = %q, want %q", i, got[i], want[i])
		}
	}
	// The longest allowed prefix must still fit the bech32 limit of 83 chars
	// for the human readable part.
	long := Prefix(strings.Repeat("a", 16))
	if n := len(long.ValidatorConsensusPub()); n > 83 {
		t.Errorf("longest derived prefix is %d chars", n)
	}
}

func TestApply(t *testing.T) {
	cfg := sdk.NewConfig()
	if err := Prefix("demo").Apply(cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.GetBech32AccountAddrPrefix() != "demo" ||
		cfg.GetBech32AccountPubPrefix() != "demopub" ||
		cfg.GetBech32ValidatorAddrPrefix() != "demovaloper" ||
		cfg.GetBech32ValidatorPubPrefix() != "demovaloperpub" ||
		cfg.GetBech32ConsensusAddrPrefix() != "demovalcons" ||
		cfg.GetBech32ConsensusPubPrefix() != "demovalconspub" {
		t.Errorf("config not fully set: %s %s %s", cfg.GetBech32AccountAddrPrefix(), cfg.GetBech32ValidatorAddrPrefix(), cfg.GetBech32ConsensusAddrPrefix())
	}
}

func TestApplyRejectsInvalidAndSealed(t *testing.T) {
	if err := Prefix("Bad").Apply(sdk.NewConfig()); err == nil {
		t.Error("invalid prefix must fail")
	}
	cfg := sdk.NewConfig()
	cfg.Seal()
	if err := Prefix("demo").Apply(cfg); err == nil {
		t.Error("sealed config must return an error, not panic")
	}
}

func makeAddr(t *testing.T, hrp string) string {
	t.Helper()
	a, err := bech32.ConvertAndEncode(hrp, []byte("01234567890123456789"))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestCheck(t *testing.T) {
	addr := makeAddr(t, "demo")
	if err := Prefix("demo").Check(addr); err != nil {
		t.Errorf("valid address rejected: %v", err)
	}
	if err := Prefix("other").Check(addr); err == nil {
		t.Error("wrong prefix must fail")
	}
	if err := Prefix("demo").Check("demo1notvalid"); err == nil {
		t.Error("garbage must fail")
	}
}

func TestConvert(t *testing.T) {
	addr := makeAddr(t, "demo")
	out, err := Convert(addr, "other")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "other1") {
		t.Errorf("unexpected result %q", out)
	}
	_, a, _ := bech32.DecodeAndConvert(addr)
	_, b, _ := bech32.DecodeAndConvert(out)
	if string(a) != string(b) {
		t.Error("bytes changed during conversion")
	}
	back, err := Convert(out, "demo")
	if err != nil || back != addr {
		t.Errorf("round trip = %q, %v", back, err)
	}
	if _, err := Convert(addr, "cosmos"); err != nil {
		t.Errorf("converting to a well known prefix must work: %v", err)
	}
	if _, err := Convert(addr, "BAD"); err == nil {
		t.Error("invalid target prefix must fail")
	}
	if _, err := Convert("nonsense", "demo"); err == nil {
		t.Error("invalid source must fail")
	}
}
