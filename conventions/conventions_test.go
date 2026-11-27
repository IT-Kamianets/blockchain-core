package conventions

import (
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestValidateModuleName(t *testing.T) {
	for _, ok := range []string{"token", "ab", "identity", "ibc2", strings.Repeat("a", 32)} {
		if err := ValidateModuleName(ok); err != nil {
			t.Errorf("%q rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "a", "Token", "my_module", "my-module", "1token", strings.Repeat("a", 33), "to ken"} {
		if err := ValidateModuleName(bad); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestEventType(t *testing.T) {
	got, err := EventType("token", "admin_changed")
	if err != nil || got != "token_admin_changed" {
		t.Fatalf("EventType = %q, %v", got, err)
	}
	for _, action := range []string{"", "Minted", "_minted", "minted_", "mint__ed", "mint-ed", "1minted"} {
		if _, err := EventType("token", action); err == nil {
			t.Errorf("action %q must be rejected", action)
		}
	}
	if _, err := EventType("Bad", "minted"); err == nil {
		t.Error("bad module must be rejected")
	}
}

func TestMustEventType(t *testing.T) {
	if MustEventType("token", "minted") != "token_minted" {
		t.Error("unexpected event type")
	}
	defer func() {
		if recover() == nil {
			t.Error("MustEventType must panic on bad input")
		}
	}()
	MustEventType("token", "Bad Action")
}

func TestGovAuthority(t *testing.T) {
	cfg := sdk.GetConfig()
	a := GovAuthority()
	if !strings.HasPrefix(a, cfg.GetBech32AccountAddrPrefix()+"1") {
		t.Errorf("authority %q does not use the configured prefix", a)
	}
	if a != GovAuthority() {
		t.Error("authority must be stable")
	}
}
