package main

import (
	"fmt"
	"github.com/Osalumense/aven-research/prototype/aven"
	"os"
	"time"
)

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func main() {
	fmt.Println("Aven Cosmos SDK prototype — in-process test assets only")
	app, err := aven.NewLocal("aven-local-1", time.Unix(1_800_000_000, 0))
	must(err)
	owner, err := aven.NewSigner(aven.Ed25519)
	must(err)
	next, err := aven.NewSigner(aven.MLDSA65)
	must(err)
	agent, err := aven.NewSigner(aven.MLDSA65)
	must(err)
	merchant, err := aven.NewSigner(aven.MLDSA65)
	must(err)
	must(app.Keeper.InitGenesis(app.Context, []aven.GenesisAccount{{ID: "alice", Owner: owner.Credential, Balance: 1000}, {ID: "compute", Owner: merchant.Credential}}))
	fmt.Println("Created alice (1000 uaven) and compute (0 uaven).")
	tx, err := app.Transaction("alice", "delegate")
	must(err)
	tx.Policy = &aven.Policy{ID: "assistant", Agent: agent.Credential, Recipients: []string{"compute"}, Budget: 100, PerPayment: 30, FeeBudget: 5, PeriodSeconds: 60, ExpiresAt: app.Context.BlockTime().Unix() + 600}
	tx, err = owner.SignTransaction(tx)
	must(err)
	must(app.Keeper.Apply(app.Context, tx))
	fmt.Println("Owner authorized assistant: 100 uaven/60 seconds, 30 per payment, 5 in fees.")
	payment, err := app.Transaction("alice", "transfer")
	must(err)
	payment.PolicyID = "assistant"
	payment.Recipient = "compute"
	payment.Amount = 20
	payment.Fee = 1
	payment, err = agent.SignTransaction(payment)
	must(err)
	must(app.Keeper.Apply(app.Context, payment))
	fmt.Println("PASS: ML-DSA agent paid compute 20 uaven plus 1 fee.")
	if err = app.Keeper.Apply(app.Context, payment); err == nil {
		must(fmt.Errorf("replay unexpectedly accepted"))
	}
	fmt.Println("PASS: replay rejected:", err)
	blocked, err := app.Transaction("alice", "transfer")
	must(err)
	blocked.PolicyID = "assistant"
	blocked.Recipient = "compute"
	blocked.Amount = 31
	blocked, err = agent.SignTransaction(blocked)
	must(err)
	if err = app.Keeper.Apply(app.Context, blocked); err == nil {
		must(fmt.Errorf("overspend unexpectedly accepted"))
	}
	fmt.Println("PASS: excessive payment rejected:", err)
	rotation, err := app.Transaction("alice", "rotate")
	must(err)
	rotation, err = aven.SignRotation(owner, next, rotation)
	must(err)
	must(app.Keeper.Apply(app.Context, rotation))
	fmt.Println("PASS: alice rotated Ed25519 to ML-DSA-65; account ID preserved and delegations revoked.")
	stale, err := app.Transaction("alice", "transfer")
	must(err)
	stale.PolicyID = "assistant"
	stale.Recipient = "compute"
	stale.Amount = 1
	stale, err = agent.SignTransaction(stale)
	must(err)
	if err = app.Keeper.Apply(app.Context, stale); err == nil {
		must(fmt.Errorf("revoked agent unexpectedly accepted"))
	}
	fmt.Println("PASS: pre-rotation agent rejected:", err)
	direct, err := app.Transaction("alice", "transfer")
	must(err)
	direct.Recipient = "compute"
	direct.Amount = 10
	direct, err = next.SignTransaction(direct)
	must(err)
	must(app.Keeper.Apply(app.Context, direct))
	alice, err := app.Keeper.Account(app.Context, "alice")
	must(err)
	compute, err := app.Keeper.Account(app.Context, "compute")
	must(err)
	id := app.Store.Commit()
	fmt.Printf("Final: alice=%d, compute=%d, fee pool=%d uaven; version=%d, sequence=%d\n", alice.Balance, compute.Balance, app.Keeper.Fees(app.Context), alice.Version, alice.Sequence)
	fmt.Printf("SDK IAVL commit: version=%d hash=%X\n", id.Version, id.Hash)
	fmt.Println("No validator network, mainnet token, or post-quantum consensus is implemented.")
}
