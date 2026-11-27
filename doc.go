// Package core is the shared base of the IT Kamianets Chain Framework.
//
// It contains no chain logic. It holds the rules every chain and module of
// the framework agrees on, split into small packages:
//
//   - compat: the supported versions of Cosmos SDK, CometBFT, IBC, Ignite and Go.
//   - address: the bech32 address prefix of a chain and the prefixes derived from it.
//   - coin: the native coin metadata and conversion between display and base units.
//   - denom: how modules name the coins they create.
//   - conventions: module names, event types, attribute keys and the governance authority.
//   - upgrade: a registry of software upgrades for a chain.
package core
