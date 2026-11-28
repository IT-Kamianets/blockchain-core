package upgrade

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"cosmossdk.io/log/v2"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

func noop(context.Context, upgradetypes.Plan, module.VersionMap) (module.VersionMap, error) {
	return nil, nil
}

type fakeKeeper struct {
	handlers map[string]bool
	info     upgradetypes.Plan
	infoErr  error
	skip     map[int64]bool
}

func (f *fakeKeeper) SetUpgradeHandler(name string, _ upgradetypes.UpgradeHandler) {
	if f.handlers == nil {
		f.handlers = map[string]bool{}
	}
	f.handlers[name] = true
}
func (f *fakeKeeper) ReadUpgradeInfoFromDisk() (upgradetypes.Plan, error) { return f.info, f.infoErr }
func (f *fakeKeeper) IsSkipHeight(h int64) bool                           { return f.skip[h] }

func TestAddValidates(t *testing.T) {
	r := NewRegistry()
	for _, bad := range []string{"", "1.0.0", "v1.x", "latest", "v1.0.0.0"} {
		if err := r.Add(Upgrade{Name: bad, Handler: noop}); err == nil {
			t.Errorf("name %q must be rejected", bad)
		}
	}
	if err := r.Add(Upgrade{Name: "v1.0.0"}); err == nil {
		t.Error("missing handler must be rejected")
	}
	if err := r.Add(Upgrade{Name: "v1.0.0", Handler: noop}); err != nil {
		t.Fatal(err)
	}
	if err := r.Add(Upgrade{Name: "v1.0.0", Handler: noop}); err == nil {
		t.Error("duplicate must be rejected")
	}
	if err := r.Add(Upgrade{Name: "v2", Handler: noop}); err != nil {
		t.Errorf("short semver v2 must be accepted: %v", err)
	}
}

func TestMustAddPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustAdd must panic on a bad upgrade")
		}
	}()
	NewRegistry().MustAdd(Upgrade{Name: "bad", Handler: noop})
}

func TestNamesAreOrderedBySemver(t *testing.T) {
	r := NewRegistry()
	for _, n := range []string{"v1.10.0", "v1.2.0", "v2.0.0", "v1.9.5"} {
		r.MustAdd(Upgrade{Name: n, Handler: noop})
	}
	want := []string{"v1.2.0", "v1.9.5", "v1.10.0", "v2.0.0"}
	if got := r.Names(); !reflect.DeepEqual(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
	if r.Latest() != "v2.0.0" {
		t.Errorf("Latest = %q", r.Latest())
	}
	if NewRegistry().Latest() != "" {
		t.Error("empty registry has no latest")
	}
	if _, ok := r.Get("v1.2.0"); !ok {
		t.Error("Get failed")
	}
	if _, ok := r.Get("v9"); ok {
		t.Error("Get found a missing upgrade")
	}
}

func TestRegister(t *testing.T) {
	r := NewRegistry()
	r.MustAdd(Upgrade{Name: "v1.0.0", Handler: noop})
	r.MustAdd(Upgrade{Name: "v1.1.0", Handler: noop})
	k := &fakeKeeper{}
	r.Register(k)
	if !k.handlers["v1.0.0"] || !k.handlers["v1.1.0"] || len(k.handlers) != 2 {
		t.Errorf("handlers = %v", k.handlers)
	}
}

func TestStoreLoader(t *testing.T) {
	stores := &storetypes.StoreUpgrades{Added: []string{"token"}}
	r := NewRegistry()
	r.MustAdd(Upgrade{Name: "v1.1.0", Handler: noop, Store: stores})
	r.MustAdd(Upgrade{Name: "v1.2.0", Handler: noop})

	cases := []struct {
		name string
		k    *fakeKeeper
		want bool
		err  bool
	}{
		{"no pending upgrade", &fakeKeeper{}, false, false},
		{"pending with stores", &fakeKeeper{info: upgradetypes.Plan{Name: "v1.1.0", Height: 100}}, true, false},
		{"pending without stores", &fakeKeeper{info: upgradetypes.Plan{Name: "v1.2.0", Height: 100}}, false, false},
		{"unknown name", &fakeKeeper{info: upgradetypes.Plan{Name: "v9.0.0", Height: 100}}, false, false},
		{"skipped height", &fakeKeeper{info: upgradetypes.Plan{Name: "v1.1.0", Height: 100}, skip: map[int64]bool{100: true}}, false, false},
		{"read error", &fakeKeeper{infoErr: errors.New("disk")}, false, true},
	}
	for _, c := range cases {
		loader, ok, err := r.StoreLoader(c.k)
		if (err != nil) != c.err {
			t.Errorf("%s: err = %v", c.name, err)
		}
		if ok != c.want {
			t.Errorf("%s: ok = %v, want %v", c.name, ok, c.want)
		}
		if ok && loader == nil {
			t.Errorf("%s: loader is nil", c.name)
		}
	}
}

func TestMigrateRunsWithoutModules(t *testing.T) {
	mm := module.NewManager()
	cfg := module.NewConfigurator(nil, nil, nil)
	h := Migrate(mm, cfg)
	ctx := sdk.Context{}.WithContext(context.Background()).WithLogger(log.NewNopLogger())
	vm, err := h(ctx, upgradetypes.Plan{Name: "v1.0.0"}, module.VersionMap{})
	if err != nil {
		t.Fatal(err)
	}
	if len(vm) != 0 {
		t.Errorf("unexpected version map %v", vm)
	}
}
