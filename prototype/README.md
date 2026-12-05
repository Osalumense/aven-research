# Aven Cosmos SDK prototype

An executable, in-process prototype of the white paper's authorization rules. It uses **Cosmos SDK v0.50.14**, SDK contexts, cached transactions, and the IAVL commit multistore. It signs real transactions with Ed25519 and CIRCL's ML-DSA-65 implementation.

**This is an SDK-backed keeper and local application harness, not a complete Cosmos chain.** It does not start CometBFT, expose a public RPC, or implement a standard protobuf transaction service. All balances are valueless test units. No private keys are written to disk.

## Run

Install Go 1.23 or later, then from this directory:

```sh
go run ./cmd/aven-demo
go test ./...
go test -race ./...
```

The first run downloads Cosmos SDK dependencies and compiles them; it can take several minutes. The demo creates a fresh in-memory store each run. Its signatures and resulting commit hash vary because credentials are generated randomly. A successful demo exits with status zero.

Expected final balances:

```text
alice=969, compute=30, fee pool=1 uaven; version=2, sequence=4
```

One `uaven` is the smallest prototype unit. No AVEN exchange rate or mainnet denomination precision is established.

## Implemented

- Genesis-only account creation and bounded initial supply.
- Persistent account identifiers independent of signing credentials.
- Owner transfers and owner-authorized delegation/revocation.
- ML-DSA-65 agent payments with recipient allowlists.
- Per-payment limits; fixed, creation-aligned budget windows.
- Fees counted inside the spending budget, with a separate fee sub-limit.
- Signature, network, authorization-version, sequence, and expiry validation.
- Owner credential rotation with proof of possession of the new key.
- Ed25519 to ML-DSA-65 migration; prohibited return to Ed25519.
- Automatic revocation of all prior agent policies on rotation.
- SDK cache isolation: rejected transactions have no state effects.
- IAVL state commit and reload test.

The agent and owner share an account sequence. This intentionally serializes transactions: simultaneous submissions using the same sequence cannot both succeed. A network implementation needs wallet-side retry and coordination or independently scoped replay counters.

## Code map

| Path | Purpose |
| --- | --- |
| `aven/types.go` | Experimental account, policy, and transaction types |
| `aven/crypto.go` | Signature generation, verification, domain separation, new-key proof |
| `aven/keeper.go` | SDK state transitions and authorization enforcement |
| `aven/local.go` | In-process SDK/IAVL application harness |
| `aven/keeper_test.go` | Integration and adversarial checks |
| `cmd/aven-demo/main.go` | Scripted end-to-end demonstration |

## Policy semantics

`Budget` covers payment amounts **plus fees**. `PerPayment` bounds the amount sent to the recipient. `FeeBudget` bounds cumulative fees in the same window. Budget windows start at policy creation and reset every `PeriodSeconds`, using SDK block time. At expiry, a policy is invalid. All recipients must exist at genesis in this version. Policy IDs cannot be reused after revocation.

`PolicyID` identifies the agent signing a transfer. For owner revocation, `Recipient` identifies the policy to revoke; this is a deliberately small experimental schema and should become a dedicated protobuf field in a full module.

Fees accumulate in a separate keeper fee pool to demonstrate conservation; they do not pay validators. Fees may be zero, and this prototype has no production gas or spam policy.

## Important limits

- SDK v0.50.14 is a reproducible prototype baseline, **not a production dependency recommendation**. Review current supported releases and security advisories before extending toward deployment.
- No staking, validator admission, consensus-key migration, governance, recovery, bridges, privacy system, or upgrade activation mechanism.
- Ed25519 is used to demonstrate migration from a classical scheme. Its availability means this prototype is not uniformly post-quantum secure.
- ML-DSA support here is application authorization; it establishes no claim about consensus or the security of an entire chain.
- Accounts are provisioned at genesis only. State is in memory; restart resets it.
- JSON signing uses fixed Go structs without maps or floats. A network protocol needs a specified cross-language encoding, strict decoding, byte limits, protobuf services, and compatibility tests.
- No production gas/resource accounting. Rotation scans the account's policies; a production implementation needs bounded work or version-indexed policy invalidation.
- Optional recovery and dormant-account algorithm retirement remain unimplemented.
- No independent security audit. Never place real assets or production keys in this prototype.

## Next step toward a node

1. Specify protobuf messages and queries, codecs, and signer handling.
2. Register the keeper as an SDK module in a BaseApp application with genesis and transaction routing.
3. Add gas, size bounds, events, queries, key management, and persistent database configuration.
4. Connect a pinned CometBFT release and launch a local multi-validator testnet.
5. Independently evaluate validator cryptography; wallet signatures do not secure consensus.
6. Benchmark and audit before adding staking economics or a public deployment.

This scope lets us validate Aven's distinctive rules before investing in operating a separate network.
