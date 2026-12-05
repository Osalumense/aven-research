package aven

import (
	"encoding/json"
	"fmt"
	"regexp"

	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

var identifier = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

type Keeper struct{ Key *storetypes.KVStoreKey }

func NewKeeper(key *storetypes.KVStoreKey) Keeper { return Keeper{Key: key} }
func accountKey(id string) []byte                 { return []byte("account/" + id) }
func policyKey(account, id string) []byte         { return []byte("policy/" + account + "/" + id) }
func put(ctx sdk.Context, key *storetypes.KVStoreKey, path []byte, value any) {
	b, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	ctx.KVStore(key).Set(path, b)
}
func (k Keeper) Account(ctx sdk.Context, id string) (Account, error) {
	var a Account
	b := ctx.KVStore(k.Key).Get(accountKey(id))
	if b == nil {
		return a, fmt.Errorf("unknown account %q", id)
	}
	err := json.Unmarshal(b, &a)
	return a, err
}
func (k Keeper) Policy(ctx sdk.Context, account, id string) (Policy, error) {
	var p Policy
	b := ctx.KVStore(k.Key).Get(policyKey(account, id))
	if b == nil {
		return p, fmt.Errorf("unknown policy %q", id)
	}
	err := json.Unmarshal(b, &p)
	return p, err
}
func (k Keeper) Fees(ctx sdk.Context) uint64 {
	var n uint64
	b := ctx.KVStore(k.Key).Get([]byte("fees"))
	if b != nil {
		if err := json.Unmarshal(b, &n); err != nil {
			panic(err)
		}
	}
	return n
}

// InitGenesis is the only minting path. CacheContext makes validation atomic.
func (k Keeper) InitGenesis(ctx sdk.Context, accounts []GenesisAccount) error {
	if ctx.KVStore(k.Key).Has([]byte("initialized")) {
		return fmt.Errorf("already initialized")
	}
	cache, write := ctx.CacheContext()
	var total uint64
	for _, g := range accounts {
		if !identifier.MatchString(g.ID) {
			return fmt.Errorf("invalid account ID")
		}
		if err := g.Owner.Validate(); err != nil {
			return err
		}
		if cache.KVStore(k.Key).Has(accountKey(g.ID)) {
			return fmt.Errorf("duplicate account")
		}
		if g.Balance > MaxAmount || total > MaxAmount-g.Balance {
			return fmt.Errorf("genesis supply limit")
		}
		total += g.Balance
		put(cache, k.Key, accountKey(g.ID), Account{ID: g.ID, Owner: g.Owner, Version: 1, Balance: g.Balance})
	}
	cache.KVStore(k.Key).Set([]byte("initialized"), []byte{1})
	write()
	return nil
}

// Apply executes against an isolated Cosmos SDK cache. Rejections never mutate
// balances, replay counters, fees, or delegation budgets.
func (k Keeper) Apply(ctx sdk.Context, tx Transaction) error {
	cache, write := ctx.CacheContext()
	if err := k.apply(cache, tx); err != nil {
		return err
	}
	write()
	return nil
}
func (k Keeper) apply(ctx sdk.Context, tx Transaction) error {
	if tx.ChainID != ctx.ChainID() {
		return fmt.Errorf("wrong chain")
	}
	now := ctx.BlockTime().Unix()
	if tx.ExpiresAt <= now {
		return fmt.Errorf("transaction expired")
	}
	if tx.Amount > MaxAmount || tx.Fee > MaxAmount {
		return fmt.Errorf("amount exceeds limit")
	}
	a, err := k.Account(ctx, tx.AccountID)
	if err != nil {
		return err
	}
	if tx.Version != a.Version {
		return fmt.Errorf("stale authorization version")
	}
	if tx.Sequence != a.Sequence {
		return fmt.Errorf("invalid sequence")
	}
	if a.Sequence == ^uint64(0) {
		return fmt.Errorf("sequence exhausted")
	}
	credential := a.Owner
	var policy Policy
	if tx.PolicyID != "" {
		if tx.Kind != "transfer" {
			return fmt.Errorf("agent cannot administer account")
		}
		policy, err = k.Policy(ctx, a.ID, tx.PolicyID)
		if err != nil {
			return err
		}
		if policy.Revoked || now >= policy.ExpiresAt {
			return fmt.Errorf("policy inactive")
		}
		credential = policy.Agent
	}
	if !Verify(credential, SignBytes(tx), tx.Signature) {
		return fmt.Errorf("invalid signature")
	}
	if a.Balance < tx.Fee {
		return fmt.Errorf("insufficient fee balance")
	}
	a.Balance -= tx.Fee
	switch tx.Kind {
	case "transfer":
		if tx.Policy != nil || tx.NewCredential != nil || len(tx.NewKeyProof) > 0 {
			return fmt.Errorf("unexpected transfer fields")
		}
		if tx.Amount == 0 || tx.Recipient == a.ID {
			return fmt.Errorf("invalid transfer")
		}
		dest, err := k.Account(ctx, tx.Recipient)
		if err != nil {
			return err
		}
		if a.Balance < tx.Amount || dest.Balance > MaxAmount-tx.Amount {
			return fmt.Errorf("insufficient balance or destination overflow")
		}
		if tx.PolicyID != "" {
			allowed := false
			for _, id := range policy.Recipients {
				if id == tx.Recipient {
					allowed = true
				}
			}
			if !allowed {
				return fmt.Errorf("recipient not allowed")
			}
			if tx.Amount > policy.PerPayment {
				return fmt.Errorf("per-payment limit")
			}
			window := (now - policy.CreatedAt) / policy.PeriodSeconds
			if window != policy.Window {
				policy.Window = window
				policy.Spent = 0
				policy.FeesSpent = 0
			}
			cost := tx.Amount + tx.Fee
			if cost > policy.Budget || policy.Spent > policy.Budget-cost {
				return fmt.Errorf("period budget exceeded")
			}
			if tx.Fee > policy.FeeBudget || policy.FeesSpent > policy.FeeBudget-tx.Fee {
				return fmt.Errorf("fee budget exceeded")
			}
			policy.Spent += cost
			policy.FeesSpent += tx.Fee
			put(ctx, k.Key, policyKey(a.ID, policy.ID), policy)
		}
		a.Balance -= tx.Amount
		dest.Balance += tx.Amount
		put(ctx, k.Key, accountKey(dest.ID), dest)
	case "delegate":
		if tx.Policy == nil || tx.Amount != 0 || tx.Recipient != "" || tx.NewCredential != nil || len(tx.NewKeyProof) > 0 {
			return fmt.Errorf("invalid delegation fields")
		}
		p := *tx.Policy
		if !identifier.MatchString(p.ID) || p.ExpiresAt <= now || p.PeriodSeconds <= 0 || p.PeriodSeconds > 31_536_000 || p.Budget == 0 || p.Budget > MaxAmount || p.PerPayment == 0 || p.PerPayment > p.Budget || p.FeeBudget > p.Budget {
			return fmt.Errorf("invalid policy limits")
		}
		if err := p.Agent.Validate(); err != nil {
			return err
		}
		if len(p.Recipients) == 0 || len(p.Recipients) > 32 {
			return fmt.Errorf("invalid recipient count")
		}
		for _, id := range p.Recipients {
			if _, err := k.Account(ctx, id); err != nil {
				return err
			}
		}
		if ctx.KVStore(k.Key).Has(policyKey(a.ID, p.ID)) {
			return fmt.Errorf("policy ID already used")
		}
		p.CreatedAt = now
		p.Window = 0
		p.Spent = 0
		p.FeesSpent = 0
		p.Revoked = false
		put(ctx, k.Key, policyKey(a.ID, p.ID), p)
	case "revoke":
		// PolicyID selects a signing credential; Recipient selects the policy to revoke.
		if tx.Amount != 0 || tx.Policy != nil || tx.NewCredential != nil || len(tx.NewKeyProof) > 0 {
			return fmt.Errorf("invalid revocation fields")
		}
		p, err := k.Policy(ctx, a.ID, tx.Recipient)
		if err != nil {
			return err
		}
		p.Revoked = true
		put(ctx, k.Key, policyKey(a.ID, p.ID), p)
	case "rotate":
		if tx.NewCredential == nil || tx.Policy != nil || tx.Amount != 0 || tx.Recipient != "" {
			return fmt.Errorf("invalid rotation fields")
		}
		if a.Version == ^uint64(0) {
			return fmt.Errorf("version exhausted")
		}
		if err := tx.NewCredential.Validate(); err != nil {
			return err
		}
		if !Verify(*tx.NewCredential, ProofBytes(tx), tx.NewKeyProof) {
			return fmt.Errorf("missing or invalid new-key proof")
		}
		if a.Owner.Algorithm == MLDSA65 && tx.NewCredential.Algorithm != MLDSA65 {
			return fmt.Errorf("algorithm downgrade prohibited")
		}
		a.Owner = *tx.NewCredential
		a.Version++
		// Rotation revokes every delegation. A version bump alone would not stop an
		// agent from signing a fresh transaction using the new public version.
		prefix := []byte("policy/" + a.ID + "/")
		iter := storetypes.KVStorePrefixIterator(ctx.KVStore(k.Key), prefix)
		var policies []Policy
		for ; iter.Valid(); iter.Next() {
			var p Policy
			if err := json.Unmarshal(iter.Value(), &p); err != nil {
				iter.Close()
				return err
			}
			policies = append(policies, p)
		}
		iter.Close()
		for _, p := range policies {
			p.Revoked = true
			put(ctx, k.Key, policyKey(a.ID, p.ID), p)
		}
	default:
		return fmt.Errorf("unknown operation")
	}
	fees := k.Fees(ctx)
	if fees > MaxAmount-tx.Fee {
		return fmt.Errorf("fee pool overflow")
	}
	put(ctx, k.Key, []byte("fees"), fees+tx.Fee)
	a.Sequence++
	put(ctx, k.Key, accountKey(a.ID), a)
	return nil
}
