// Package upgrade is the one place where a chain of the framework lists its
// software upgrades.
//
// A chain keeps a Registry, adds one Upgrade per release that changes state,
// and calls Register and StoreLoader once while building the app. Modules of
// the framework can ship their own upgrades the same way, so a chain does not
// have to know their internals.
package upgrade

import (
	"context"
	"fmt"
	"sort"

	"github.com/cosmos/cosmos-sdk/baseapp"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"golang.org/x/mod/semver"
)

// Handler migrates state when an upgrade runs. It has the same signature as
// the handler type of the Cosmos SDK upgrade module.
type Handler = upgradetypes.UpgradeHandler

// Upgrade is one named software upgrade.
type Upgrade struct {
	// Name is a semantic version with a leading "v", such as "v1.2.0". It is
	// the name used in the governance proposal that schedules the upgrade.
	Name string
	// Handler runs the migrations. Use Migrate for the common case.
	Handler Handler
	// Store lists store keys added, renamed or deleted by this upgrade. It
	// is nil when the upgrade does not change the set of stores.
	Store *storetypes.StoreUpgrades
}

// Keeper is the part of the Cosmos SDK upgrade keeper that the registry
// needs. *upgradekeeper.Keeper satisfies it, and tests can fake it.
type Keeper interface {
	SetUpgradeHandler(name string, handler upgradetypes.UpgradeHandler)
	ReadUpgradeInfoFromDisk() (upgradetypes.Plan, error)
	IsSkipHeight(height int64) bool
}

// Registry holds the upgrades of one chain.
type Registry struct {
	byName map[string]Upgrade
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{byName: map[string]Upgrade{}}
}

// Add registers an upgrade. The name must be a valid semantic version with a
// leading "v" and unique, and the handler must be set.
func (r *Registry) Add(u Upgrade) error {
	if !semver.IsValid(u.Name) {
		return fmt.Errorf("upgrade: name %q must be a semantic version such as v1.2.0", u.Name)
	}
	if u.Handler == nil {
		return fmt.Errorf("upgrade: %s has no handler", u.Name)
	}
	if _, dup := r.byName[u.Name]; dup {
		return fmt.Errorf("upgrade: %s is already registered", u.Name)
	}
	r.byName[u.Name] = u
	return nil
}

// MustAdd is Add that panics, for use in package level setup code where a
// bad upgrade must stop the binary from starting.
func (r *Registry) MustAdd(u Upgrade) {
	if err := r.Add(u); err != nil {
		panic(err)
	}
}

// Get returns an upgrade by name.
func (r *Registry) Get(name string) (Upgrade, bool) {
	u, ok := r.byName[name]
	return u, ok
}

// Names returns the registered names from the oldest version to the newest.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.byName))
	for n := range r.byName {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return semver.Compare(names[i], names[j]) < 0 })
	return names
}

// Latest returns the newest registered name, or "" when there is none.
func (r *Registry) Latest() string {
	names := r.Names()
	if len(names) == 0 {
		return ""
	}
	return names[len(names)-1]
}

// Register installs every handler on the upgrade keeper. Call it while
// building the app, after the keeper is created.
func (r *Registry) Register(k Keeper) {
	for _, name := range r.Names() {
		k.SetUpgradeHandler(name, r.byName[name].Handler)
	}
}

// StoreLoader returns the store loader the app must use when the node starts
// at the height of a scheduled upgrade that changes stores. The bool is false
// when nothing special is needed and the default loader should stay.
//
// Typical use while building the app:
//
//	if loader, ok, err := registry.StoreLoader(app.UpgradeKeeper); err != nil {
//		panic(err)
//	} else if ok {
//		app.SetStoreLoader(loader)
//	}
func (r *Registry) StoreLoader(k Keeper) (baseapp.StoreLoader, bool, error) {
	info, err := k.ReadUpgradeInfoFromDisk()
	if err != nil {
		return nil, false, fmt.Errorf("upgrade: cannot read upgrade info: %w", err)
	}
	if info.Name == "" || k.IsSkipHeight(info.Height) {
		return nil, false, nil
	}
	u, ok := r.byName[info.Name]
	if !ok || u.Store == nil {
		return nil, false, nil
	}
	return upgradetypes.UpgradeStoreLoader(info.Height, u.Store), true, nil
}

// Migrate returns the usual handler: run the migrations of every module whose
// consensus version changed. Use it for upgrades that only need that.
func Migrate(mm *module.Manager, cfg module.Configurator) Handler {
	return func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		return mm.RunMigrations(ctx, cfg, fromVM)
	}
}
