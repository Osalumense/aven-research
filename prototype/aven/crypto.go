package aven

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

const Ed25519 = "ed25519"
const MLDSA65 = "ml-dsa-65"

// Credential is public authorization material, never a private key.
type Credential struct {
	Algorithm string `json:"algorithm"`
	PublicKey []byte `json:"public_key"`
}

type Signer struct {
	Credential Credential
	ed         ed25519.PrivateKey
	pq         *mldsa65.PrivateKey
}

func NewSigner(algorithm string) (*Signer, error) {
	s := &Signer{}
	s.Credential.Algorithm = algorithm
	switch algorithm {
	case Ed25519:
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		s.Credential.PublicKey, s.ed = pub, priv
	case MLDSA65:
		pub, priv, err := mldsa65.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		s.Credential.PublicKey, s.pq = pub.Bytes(), priv
	default:
		return nil, fmt.Errorf("unsupported algorithm %q", algorithm)
	}
	return s, nil
}

func (c Credential) Validate() error {
	switch c.Algorithm {
	case Ed25519:
		if len(c.PublicKey) != ed25519.PublicKeySize {
			return fmt.Errorf("invalid Ed25519 key size")
		}
	case MLDSA65:
		if len(c.PublicKey) != mldsa65.PublicKeySize {
			return fmt.Errorf("invalid ML-DSA key size")
		}
	default:
		return fmt.Errorf("unsupported algorithm %q", c.Algorithm)
	}
	return nil
}

func (s *Signer) Sign(message []byte) ([]byte, error) {
	switch s.Credential.Algorithm {
	case Ed25519:
		return ed25519.Sign(s.ed, message), nil
	case MLDSA65:
		sig := make([]byte, mldsa65.SignatureSize)
		if err := mldsa65.SignTo(s.pq, message, nil, true, sig); err != nil {
			return nil, err
		}
		return sig, nil
	default:
		return nil, fmt.Errorf("unsupported signer")
	}
}

func Verify(c Credential, message, signature []byte) bool {
	if c.Validate() != nil {
		return false
	}
	switch c.Algorithm {
	case Ed25519:
		return ed25519.Verify(c.PublicKey, message, signature)
	case MLDSA65:
		var pk mldsa65.PublicKey
		if err := pk.UnmarshalBinary(c.PublicKey); err != nil {
			return false
		}
		return mldsa65.Verify(&pk, message, nil, signature)
	}
	return false
}

// SignBytes uses a fixed Go struct with no maps or floats. This JSON wire format
// is experimental; cross-language canonicalization is required before networking.
func SignBytes(tx Transaction) []byte {
	tx.Signature = nil
	tx.NewKeyProof = nil
	b, err := json.Marshal(tx)
	if err != nil {
		panic(err)
	}
	return append([]byte("aven/transaction/v1\x00"), b...)
}

func ProofBytes(tx Transaction) []byte {
	return append([]byte("aven/new-key-proof/v1\x00"), SignBytes(tx)...)
}

func (s *Signer) SignTransaction(tx Transaction) (Transaction, error) {
	var err error
	tx.Signature, err = s.Sign(SignBytes(tx))
	return tx, err
}

// SignRotation requires both current authorization and proof of the new key.
func SignRotation(owner, next *Signer, tx Transaction) (Transaction, error) {
	tx.NewCredential = &next.Credential
	var err error
	tx.NewKeyProof, err = next.Sign(ProofBytes(tx))
	if err != nil {
		return tx, err
	}
	return owner.SignTransaction(tx)
}
