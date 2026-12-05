package aven

const Denom = "uaven"
const MaxAmount uint64 = 1_000_000_000_000_000

type Account struct {
	ID       string     `json:"id"`
	Owner    Credential `json:"owner"`
	Version  uint64     `json:"version"`
	Sequence uint64     `json:"sequence"`
	Balance  uint64     `json:"balance"`
}

// Policy budgets include fees; windows are aligned to CreatedAt, not wall-clock midnight.
type Policy struct {
	ID            string     `json:"id"`
	Agent         Credential `json:"agent"`
	Recipients    []string   `json:"recipients"`
	Budget        uint64     `json:"budget"`
	PerPayment    uint64     `json:"per_payment"`
	FeeBudget     uint64     `json:"fee_budget"`
	PeriodSeconds int64      `json:"period_seconds"`
	ExpiresAt     int64      `json:"expires_at"`
	CreatedAt     int64      `json:"created_at"`
	Window        int64      `json:"window"`
	Spent         uint64     `json:"spent"`
	FeesSpent     uint64     `json:"fees_spent"`
	Revoked       bool       `json:"revoked"`
}

type Transaction struct {
	ChainID       string      `json:"chain_id"`
	AccountID     string      `json:"account_id"`
	Version       uint64      `json:"version"`
	Sequence      uint64      `json:"sequence"`
	ExpiresAt     int64       `json:"expires_at"`
	Kind          string      `json:"kind"`
	PolicyID      string      `json:"policy_id,omitempty"`
	Recipient     string      `json:"recipient,omitempty"`
	Amount        uint64      `json:"amount,omitempty"`
	Fee           uint64      `json:"fee,omitempty"`
	Policy        *Policy     `json:"policy,omitempty"`
	NewCredential *Credential `json:"new_credential,omitempty"`
	NewKeyProof   []byte      `json:"new_key_proof,omitempty"`
	Signature     []byte      `json:"signature,omitempty"`
}

type GenesisAccount struct {
	ID      string     `json:"id"`
	Owner   Credential `json:"owner"`
	Balance uint64     `json:"balance"`
}
