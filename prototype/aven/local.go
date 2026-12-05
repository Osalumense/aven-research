package aven

import (
	"cosmossdk.io/log"
	"cosmossdk.io/store"
	"cosmossdk.io/store/metrics"
	storetypes "cosmossdk.io/store/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"time"
)

// Local is an in-process SDK application harness, not a consensus node.
// Time is supplied as block time by the caller, never read by the keeper.
type Local struct {
	Context sdk.Context
	Keeper  Keeper
	Store   store.CommitMultiStore
}

func NewLocal(chainID string, blockTime time.Time) (*Local, error) {
	db := dbm.NewMemDB()
	cms := store.NewCommitMultiStore(db, log.NewNopLogger(), metrics.NewNoOpMetrics())
	key := storetypes.NewKVStoreKey("aven")
	cms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	if err := cms.LoadLatestVersion(); err != nil {
		return nil, err
	}
	ctx := sdk.NewContext(cms, cmtproto.Header{ChainID: chainID, Height: 1, Time: blockTime}, false, log.NewNopLogger())
	return &Local{Context: ctx, Keeper: NewKeeper(key), Store: cms}, nil
}

func (l *Local) Advance(seconds int64) {
	l.Context = l.Context.WithBlockTime(l.Context.BlockTime().Add(time.Duration(seconds) * time.Second)).WithBlockHeight(l.Context.BlockHeight() + 1)
}

func (l *Local) Transaction(account, kind string) (Transaction, error) {
	a, err := l.Keeper.Account(l.Context, account)
	if err != nil {
		return Transaction{}, err
	}
	return Transaction{ChainID: l.Context.ChainID(), AccountID: account, Version: a.Version, Sequence: a.Sequence, ExpiresAt: l.Context.BlockTime().Unix() + 300, Kind: kind}, nil
}
