# blockchain-core

Shared conventions for every chain and module of the
[IT Kamianets Chain Framework](https://chain.itkamianets.com): address
prefixes, native coin metadata, upgrade registration and the supported
Cosmos SDK versions.

It has no chain logic of its own. Chains and modules import it so that they
all agree on the same rules.

```
go get github.com/IT-Kamianets/blockchain-core
```

## Supported versions

Every module and chain of the framework is built and tested against this stack.

| Component  | Tested with    | Supported line |
|------------|----------------|----------------|
| Cosmos SDK | v0.55.1        | v0.55.x        |
| CometBFT   | v0.40.0        | v0.40.x        |
| ibc-go     | v11.2.0        | v11.2.x        |
| Ignite CLI | v30.0.0-rc.2   | v30.0.x        |
| Go         | 1.27.4         | 1.27.x         |

The same table is available in code as `compat.Matrix`, and
`compat.Check(compat.CosmosSDK, "v0.55.3")` tells a module whether it runs on a
supported version.

Since v0.2.0 the framework is on Cosmos SDK v0.55. v0.1.0 was the last release
on v0.53. Cosmos SDK v0.54 moved `cosmossdk.io/x/upgrade` to
`github.com/cosmos/cosmos-sdk/x/upgrade`, the store to
`github.com/cosmos/cosmos-sdk/store/v2` and the logger to `cosmossdk.io/log/v2`;
code that imports `blockchain-core` uses those paths too.

### The `replace` block

Cosmos SDK v0.55 needs a few `replace` directives in the `go.mod` of the
program that is built, which Go does not pass on from libraries. Ignite adds
them to every chain it scaffolds; a module that has its own tests needs them too:

```
replace (
	github.com/bytedance/sonic => github.com/bytedance/sonic v1.15.4
	github.com/syndtr/goleveldb => github.com/syndtr/goleveldb v1.0.1-0.20210819022825-2ae1ddf74ef7
)
```

The `sonic` line is for Go 1.27. A chain that keeps buf as a Go tool
dependency, as Ignite does, may also need to align the OpenTelemetry log
modules: `go get go.opentelemetry.io/otel/sdk/log@latest` and the log exporters
it lists, then `go mod tidy`.

## Packages

### `address`

The account prefix of a chain and the five prefixes derived from it.

```go
p := address.Prefix("demo")
if err := p.Validate(); err != nil { /* not a usable prefix */ }

p.ValidatorOperator() // "demovaloper"
p.ValidatorConsensus() // "demovalcons"

err := p.Apply(sdk.GetConfig()) // sets all six prefixes, returns an error if sealed

p.Check("demo1...")                    // right prefix and valid bech32?
other, _ := address.Convert(addr, "osmo") // same key, another prefix
```

A prefix is 2 to 16 lower case letters or digits starting with a letter.
Prefixes of other well known networks (such as `cosmos`) are refused for new chains.

### `coin`

The native coin: one display unit equals 10^exponent base units.

```go
m, _ := coin.New("Demo Coin", "DEMO", "demo", 6) // base denom "udemo"

base, _ := m.ToBase("1.5")        // 1500000
m.ToDisplay(base)                  // "1.5"
m.Bank()                           // bank module genesis metadata
coin.FromBank(bankMetadata)        // and back
```

`New` derives the base denom with the usual SI prefix (3 `m`, 6 `u`, 9 `n`,
12 `p`, 15 `f`, 18 `a`). `ToBase` refuses an amount with more decimals than the
coin has, so nothing is ever rounded silently.

### `denom`

How modules name the coins users create: `factory/<creator>/<subdenom>`.

```go
d, _ := denom.Factory(creatorAddr, "gold") // factory/demo1.../gold
creator, sub, _ := denom.Parse(d)
```

A subdenom is 3 to 44 letters or digits starting with a letter. A full denom
always fits the Cosmos SDK limit of 128 characters.

### `conventions`

```go
conventions.ValidateModuleName("token")          // 2-32 lower case letters/digits
conventions.EventType("token", "admin_changed")  // "token_admin_changed"
conventions.AttributeKeyCreator                  // shared attribute names
conventions.GovAuthority()                       // who may change module params
```

### `upgrade`

One registry of software upgrades per chain.

```go
reg := upgrade.NewRegistry()
reg.MustAdd(upgrade.Upgrade{
	Name:    "v1.1.0",
	Handler: upgrade.Migrate(app.ModuleManager, app.Configurator()),
	Store:   &storetypes.StoreUpgrades{Added: []string{"token"}}, // optional
})

reg.Register(app.UpgradeKeeper) // installs every handler

if loader, ok, err := reg.StoreLoader(app.UpgradeKeeper); err != nil {
	panic(err)
} else if ok {
	app.SetStoreLoader(loader) // only when the pending upgrade changes stores
}
```

Names must be semantic versions with a leading `v`; `reg.Names()` returns them
oldest first and `reg.Latest()` the newest.

## Development

```
go vet ./...
go test -race -cover ./...
```

## License

MIT
