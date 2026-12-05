package aven

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	app                    *Local
	owner, agent, merchant *Signer
}

func setup(t *testing.T) fixture {
	t.Helper()
	app, err := NewLocal("aven-test-1", time.Unix(1_800_000_000, 0))
	if err != nil {
		t.Fatal(err)
	}
	owner, err := NewSigner(Ed25519)
	if err != nil {
		t.Fatal(err)
	}
	agent, err := NewSigner(MLDSA65)
	if err != nil {
		t.Fatal(err)
	}
	merchant, err := NewSigner(MLDSA65)
	if err != nil {
		t.Fatal(err)
	}
	err = app.Keeper.InitGenesis(app.Context, []GenesisAccount{{ID: "alice", Owner: owner.Credential, Balance: 1000}, {ID: "compute", Owner: merchant.Credential}, {ID: "other", Owner: merchant.Credential}})
	if err != nil {
		t.Fatal(err)
	}
	return fixture{app, owner, agent, merchant}
}
func (f fixture) tx(t *testing.T, kind string) Transaction {
	t.Helper()
	tx, err := f.app.Transaction("alice", kind)
	if err != nil {
		t.Fatal(err)
	}
	return tx
}
func (f fixture) sign(t *testing.T, s *Signer, tx Transaction) Transaction {
	t.Helper()
	tx, err := s.SignTransaction(tx)
	if err != nil {
		t.Fatal(err)
	}
	return tx
}
func (f fixture) apply(t *testing.T, s *Signer, tx Transaction) {
	t.Helper()
	if err := f.app.Keeper.Apply(f.app.Context, f.sign(t, s, tx)); err != nil {
		t.Fatal(err)
	}
}
func (f fixture) delegate(t *testing.T) {
	tx := f.tx(t, "delegate")
	tx.Policy = &Policy{ID: "agent", Agent: f.agent.Credential, Recipients: []string{"compute"}, Budget: 60, PerPayment: 30, FeeBudget: 3, PeriodSeconds: 60, ExpiresAt: f.app.Context.BlockTime().Unix() + 600}
	f.apply(t, f.owner, tx)
}
func (f fixture) payment(t *testing.T, amount, fee uint64) Transaction {
	tx := f.tx(t, "transfer")
	tx.PolicyID = "agent"
	tx.Recipient = "compute"
	tx.Amount = amount
	tx.Fee = fee
	return tx
}
func (f fixture) snapshot(t *testing.T) []byte {
	t.Helper()
	var all []any
	for _, id := range []string{"alice", "compute", "other"} {
		a, err := f.app.Keeper.Account(f.app.Context, id)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, a)
	}
	if p, err := f.app.Keeper.Policy(f.app.Context, "alice", "agent"); err == nil {
		all = append(all, p)
	}
	all = append(all, f.app.Keeper.Fees(f.app.Context))
	b, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func (f fixture) reject(t *testing.T, tx Transaction, want string) {
	t.Helper()
	before := f.snapshot(t)
	err := f.app.Keeper.Apply(f.app.Context, tx)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want rejection %q, got %v", want, err)
	}
	if !bytes.Equal(before, f.snapshot(t)) {
		t.Fatal("rejection mutated state")
	}
}

func TestSignedPaymentsAndReplay(t *testing.T) {
	f := setup(t)
	f.delegate(t)
	tx := f.sign(t, f.agent, f.payment(t, 20, 1))
	if err := f.app.Keeper.Apply(f.app.Context, tx); err != nil {
		t.Fatal(err)
	}
	a, _ := f.app.Keeper.Account(f.app.Context, "alice")
	b, _ := f.app.Keeper.Account(f.app.Context, "compute")
	if a.Balance != 979 || b.Balance != 20 || f.app.Keeper.Fees(f.app.Context) != 1 {
		t.Fatal("balance conservation failed")
	}
	f.reject(t, tx, "sequence")
	tx = f.sign(t, f.agent, f.payment(t, 1, 0))
	tx.Amount = 2
	f.reject(t, tx, "signature")
	tx = f.payment(t, 1, 0)
	tx.ChainID = "other-chain"
	f.reject(t, f.sign(t, f.agent, tx), "wrong chain")
}
func TestAgentLimits(t *testing.T) {
	cases := []struct {
		name   string
		change func(*Transaction)
		want   string
	}{
		{"per payment", func(tx *Transaction) { tx.Amount = 31 }, "per-payment"},
		{"recipient", func(tx *Transaction) { tx.Recipient = "other" }, "recipient"},
		{"fee", func(tx *Transaction) { tx.Fee = 4 }, "fee budget"},
		{"expired transaction", func(tx *Transaction) { tx.ExpiresAt = 1 }, "expired"},
		{"admin", func(tx *Transaction) { tx.Kind = "rotate" }, "administer"},
		{"overflow", func(tx *Transaction) { tx.Amount = ^uint64(0) }, "amount exceeds"},
		{"self payment", func(tx *Transaction) { tx.Recipient = "alice" }, "invalid transfer"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := setup(t)
			f.delegate(t)
			tx := f.payment(t, 10, 1)
			tc.change(&tx)
			f.reject(t, f.sign(t, f.agent, tx), tc.want)
		})
	}
}
func TestBudgetWindowsAndSequentialSpending(t *testing.T) {
	f := setup(t)
	f.delegate(t)
	f.apply(t, f.agent, f.payment(t, 29, 1))
	f.apply(t, f.agent, f.payment(t, 29, 1))
	f.reject(t, f.sign(t, f.agent, f.payment(t, 1, 0)), "period budget")
	f.app.Advance(60)
	f.apply(t, f.agent, f.payment(t, 20, 1))
	p, _ := f.app.Keeper.Policy(f.app.Context, "alice", "agent")
	if p.Spent != 21 || p.FeesSpent != 1 || p.Window != 1 {
		t.Fatal("window accounting")
	}
	f.app.Advance(540)
	f.reject(t, f.sign(t, f.agent, f.payment(t, 1, 0)), "inactive")
}
func TestRevocation(t *testing.T) {
	f := setup(t)
	f.delegate(t)
	tx := f.tx(t, "revoke")
	tx.Recipient = "agent"
	f.apply(t, f.owner, tx)
	f.reject(t, f.sign(t, f.agent, f.payment(t, 1, 0)), "inactive")
}
func TestRotationProofOldKeysDowngradeAndAgentInvalidation(t *testing.T) {
	f := setup(t)
	f.delegate(t)
	next, err := NewSigner(MLDSA65)
	if err != nil {
		t.Fatal(err)
	}
	stale := f.sign(t, f.owner, f.tx(t, "transfer"))
	tx := f.tx(t, "rotate")
	tx.NewCredential = &next.Credential
	f.reject(t, f.sign(t, f.owner, tx), "new-key proof")
	tx, err = SignRotation(f.owner, next, f.tx(t, "rotate"))
	if err != nil {
		t.Fatal(err)
	}
	if err = f.app.Keeper.Apply(f.app.Context, tx); err != nil {
		t.Fatal(err)
	}
	a, _ := f.app.Keeper.Account(f.app.Context, "alice")
	if a.ID != "alice" || a.Version != 2 || a.Owner.Algorithm != MLDSA65 {
		t.Fatal("rotation failed")
	}
	f.reject(t, stale, "version")
	direct := f.tx(t, "transfer")
	direct.Recipient = "compute"
	direct.Amount = 5
	f.reject(t, f.sign(t, f.owner, direct), "signature")
	f.apply(t, next, direct)
	f.reject(t, f.sign(t, f.agent, f.payment(t, 1, 0)), "inactive")
	downgrade, err := SignRotation(next, f.owner, f.tx(t, "rotate"))
	if err != nil {
		t.Fatal(err)
	}
	f.reject(t, downgrade, "downgrade")
}
func TestSharedSequencePreventsDoubleSpending(t *testing.T) {
	f := setup(t)
	f.delegate(t)
	first := f.sign(t, f.agent, f.payment(t, 25, 0))
	second := f.payment(t, 25, 0)
	second.Amount = 26
	second = f.sign(t, f.agent, second)
	if err := f.app.Keeper.Apply(f.app.Context, first); err != nil {
		t.Fatal(err)
	}
	f.reject(t, second, "sequence")
}
func TestGenesisAndSupply(t *testing.T) {
	f := setup(t)
	if err := f.app.Keeper.InitGenesis(f.app.Context, nil); err == nil {
		t.Fatal("reinitialization accepted")
	}
	tx := f.tx(t, "transfer")
	tx.Amount = 1000
	tx.Fee = 1
	tx.Recipient = "compute"
	f.reject(t, f.sign(t, f.owner, tx), "insufficient balance")
	app, err := NewLocal("test", time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	err = app.Keeper.InitGenesis(app.Context, []GenesisAccount{{ID: "alice", Owner: f.owner.Credential, Balance: 1}, {ID: "alice", Owner: f.owner.Credential, Balance: 1}})
	if err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err = app.Keeper.Account(app.Context, "alice"); err == nil {
		t.Fatal("failed genesis leaked state")
	}
}
func TestSignatureSchemes(t *testing.T) {
	for _, alg := range []string{Ed25519, MLDSA65} {
		t.Run(alg, func(t *testing.T) {
			s, err := NewSigner(alg)
			if err != nil {
				t.Fatal(err)
			}
			sig, err := s.Sign([]byte("message"))
			if err != nil {
				t.Fatal(err)
			}
			if !Verify(s.Credential, []byte("message"), sig) {
				t.Fatal("signature rejected")
			}
			if Verify(s.Credential, []byte("tamper"), sig) {
				t.Fatal("tampering accepted")
			}
			if Verify(s.Credential, []byte("message"), []byte{1}) {
				t.Fatal("malformed signature accepted")
			}
		})
	}
}
func TestIAVLCommitAndReload(t *testing.T) {
	f := setup(t)
	tx := f.tx(t, "transfer")
	tx.Recipient = "compute"
	tx.Amount = 10
	f.apply(t, f.owner, tx)
	id := f.app.Store.Commit()
	if id.Version != 1 || len(id.Hash) == 0 {
		t.Fatal("missing SDK commit")
	}
	if err := f.app.Store.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	a, err := f.app.Keeper.Account(f.app.Context, "compute")
	if err != nil || a.Balance != 10 {
		t.Fatalf("reload: %+v %v", a, err)
	}
}

func TestDeterministicExecutionAcrossStores(t *testing.T) {
	f := setup(t)
	second, err := NewLocal(f.app.Context.ChainID(), f.app.Context.BlockTime())
	if err != nil {
		t.Fatal(err)
	}
	genesis := []GenesisAccount{{ID: "alice", Owner: f.owner.Credential, Balance: 1000}, {ID: "compute", Owner: f.merchant.Credential}, {ID: "other", Owner: f.merchant.Credential}}
	if err = second.Keeper.InitGenesis(second.Context, genesis); err != nil {
		t.Fatal(err)
	}
	tx := f.tx(t, "transfer")
	tx.Recipient = "compute"
	tx.Amount = 12
	tx.Fee = 1
	tx = f.sign(t, f.owner, tx)
	if err = f.app.Keeper.Apply(f.app.Context, tx); err != nil {
		t.Fatal(err)
	}
	if err = second.Keeper.Apply(second.Context, tx); err != nil {
		t.Fatal(err)
	}
	a, b := f.app.Store.Commit(), second.Store.Commit()
	if !bytes.Equal(a.Hash, b.Hash) {
		t.Fatalf("identical execution produced different state roots: %X != %X", a.Hash, b.Hash)
	}
}
