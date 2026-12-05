# Aven

## Digital money with durable ownership and adaptable security

Technical research white paper · Version 0.4 · Research draft · 5 December 2026

**Status:** experimental digital-currency proposal with a local Cosmos SDK authorization prototype. No production network, token offering, independent security audit, or measured network-performance claim. Aven and AVEN are provisional names.

## Abstract

Digital currencies depend on confidence that ownership cannot be forged and monetary rules cannot be arbitrarily changed. Advances in AI-assisted cryptanalysis and quantum computing create distinct challenges for the cryptographic mechanisms supporting that confidence. A currency intended to endure must address how its security can evolve without undermining its holders' rights.

We propose Aven, an experimental digital currency designed to preserve trustworthy ownership under changing technological conditions. Aven investigates persistent accounts with replaceable cryptographic credentials, explicit migration procedures, and governance constraints on changes affecting access to funds. Its objective is to explore a credible alternative to existing cryptocurrency designs by making security adaptation a foundational property.

A local Cosmos SDK prototype demonstrates signed transfers, credential rotation, and restricted delegation, including payments by automated agents. These mechanisms provide initial implementation evidence; they do not establish the security or economic viability of a complete currency.

This paper specifies the experimental authorization protocol, examines its assumptions and failure cases, and identifies the consensus, monetary, governance, and operational work required. Aven does not claim permanent cryptographic immunity or guaranteed adoption. It asks whether digital money can adapt its protection while preserving the continuity and legitimacy of ownership.

## 1. Problem, scope, and contribution

### 1.1 The problem

A digital currency needs holders to trust that recorded balances belong to the people entitled to spend them, payments settle according to known rules, and the monetary system cannot quietly change its obligations. Those expectations may need to endure for decades. The software, credentials, algorithms, and institutions protecting them may change repeatedly over the same period.

Aven's original problem is therefore monetary as well as technical: how can a digital currency preserve trustworthy ownership while the technology protecting that ownership evolves? A secure transaction today is insufficient if replacing tomorrow's weakened algorithm requires holders to surrender control, accept an undisclosed monetary change, or depend on an administrator's discretionary reassignment of balances.

AI-assisted cryptanalysis, attacks on implementations and signing environments, and a sufficiently capable quantum computer represent different threat paths. Aven considers how such developments could change the cost or feasibility of attacks; it does not assume that every form of cryptography is vulnerable in the same way, that a practical break of a major cryptocurrency has been demonstrated, or that a date for such a break is known. Its rationale must remain valid without depending on a particular market panic.

The central challenge has three parts. First, ownership protection must be replaceable while account identity and recorded quantities remain coherent. Second, the surrounding network and client infrastructure must migrate without leaving weaker authority paths behind. Third, the authority to coordinate a security change must be constrained so that adaptation does not become an avenue for confiscation, concealed issuance, or arbitrary changes to holders' access.

Persistent accounts and owner-authorized credential changes address part of this challenge. They do not by themselves establish secure consensus, credible monetary policy, purchasing power, or adoption. The currency proposal must connect these mechanisms to enforceable rules and evidence across the system.

Automated payments are a secondary use case within that currency. An owner may choose to let an assistant transact under bounded authority; an ordinary holder must also be able to hold, transfer, and migrate credentials without using an AI agent. Delegation is useful when it preserves that ownership boundary, rather than defining Aven's reason for existence.

### 1.2 Contribution and non-goals

Aven proposes security adaptation as a foundational requirement for digital money. The research contribution being investigated is an explicit relationship between continuing ownership, replaceable authorization, verifiable settlement, and constrained upgrade authority. The question is whether these can form a credible currency design with a practical migration path under changing cryptographic assumptions.

The local implementation investigates a narrower part of that proposal: stable account identifiers, algorithm-labelled owner credentials, owner-authorized rotation with new-key proof, and deterministic payment rules. Optional delegated permissions provide an additional authority path against which migration and revocation can be tested. Their implementation is supporting evidence, not proof that the wider monetary design is complete.

Novelty is not established by naming this combination. Existing cryptocurrencies can upgrade, and smart accounts already provide related mechanisms. Aven must show a material improvement in migration safety, operational feasibility, ownership guarantees, or system-wide coordination relative to credible alternatives. A different token name or an isolated post-quantum signature library is insufficient.

The implemented profile is a native-unit payment ledger. Purchasing-power stability, reserve backing, merchant delivery, concealed transaction histories, and arbitrary smart-contract execution are outside that profile. Aven does not invent a signature scheme, replace consensus with AI judgement, or promise recovery after every possible compromise. General-purpose execution, bridges, privacy extensions, and reserve-backed assets require separate specifications. These limits bound the present experiment while the broader currency requirements remain subjects of the paper.

### 1.3 Reading the specification

The founding objective, proposed currency architecture, and implemented authorization experiment are different levels of the project. Sections describing source behaviour specify the experiment; they do not reduce the currency's purpose to whichever feature was easiest to prototype.

**Implemented** describes behaviour present in the pinned local prototype. **Proposed** describes an engineering direction that has not been integrated into a running network. **Open** identifies a decision or claim that requires further research. These labels prevent an application-level demonstration from being mistaken for a launch-ready blockchain.

Where this paper states that the experimental profile MUST accept or reject an operation, the statement is a conformance requirement for that profile. It is not a claim that a production standard has been completed. The code remains the evidence for implementation behaviour; discrepancies must be reported and resolved before a network specification is frozen.

### 1.4 Currency requirements and success criteria

The primary success criterion is continuity of legitimate ownership through a justified change of security technology. A transition should preserve the entitlement represented by an account and make any effect on spending access explicit. Continuity of a recorded quantity does not promise continuity of market price or purchasing power.

| Currency requirement | Evidence required before a deployment claim |
| --- | --- |
| Ownership continuity | Authorized migration preserves account identity and recorded balances except for explicitly authorized fees or specified monetary operations. |
| Effective adaptation | Accounts, validators, client proofs, software distribution, and any recovery path complete a tested migration without an overlooked weaker route. |
| Predictable monetary rules | Public issuance, allocation, fee, and reward rules; no hidden supply changes inside a security upgrade. |
| Constrained upgrade authority | Disclosed activation powers and holder effects, independently reproducible transitions, and explicit treatment of dormant accounts. |
| Usable settlement | Ordinary holders can transfer and verify committed outcomes without delegating to an agent. |
| Sustainable operation | Evidence that participation and fees can support security under low demand and adverse conditions. |
| Voluntary acceptance | Practical reasons for recipients to accept Aven, beyond expectations of resale or the project's own token promotion. |

Aven cannot claim to replace an established currency solely by satisfying a signature benchmark. The research must connect technical resilience with these monetary, operational, and adoption requirements. Where evidence is missing, the corresponding claim remains open.

## 2. Relationship to existing work

### 2.1 Bitcoin

Bitcoin's original paper makes double-spending prevention central, specifies a proof-of-work ordering mechanism, and analyzes an attacker catching up with the honest chain. Its lesson for Aven is to state the mechanism and assumptions behind each claimed guarantee. Aven does not reuse Bitcoin's UTXO ownership model or its proof-of-work security argument. It must separately establish account authorization and the security of its selected ordering system. [Bitcoin white paper](https://bitcoin.org/bitcoin.pdf)

### 2.2 Ethereum and smart accounts

Ethereum's founding paper describes programmable state transitions and applications. Aven deliberately begins with a smaller execution surface: transfers and a fixed set of account-administration operations. That choice trades application flexibility for a narrower authorization model to analyze. It is an engineering choice, not proof that restricted execution is always safer. [Ethereum white paper](https://ethereum.org/whitepaper/)

Account abstraction is important prior art. ERC-4337 describes smart-account validation through UserOperations, bundlers, and an EntryPoint. Aven must compare its capabilities against an implementation using that infrastructure, including verification cost, replay handling, deployment effort, and settlement dependencies. A separate chain is justified only if the resulting benefits outweigh operating an independent security system. [ERC-4337 specification](https://eips.ethereum.org/EIPS/eip-4337)

### 2.3 Solana and performance arguments

Solana's founding paper explains a verifiable ordering mechanism and analyzes architectural performance limits under stated conditions. Aven does not adopt Proof of History. Its corresponding obligation is to explain where bytes, signature verification, storage writes, and validator communication impose limits. Calculated bounds must be distinguished from measured performance. [Solana white paper](https://solana.com/solana-whitepaper.pdf)

### 2.4 What would distinguish Aven

The intended distinction is the quality of Aven's ownership-preserving adaptation process across the currency, including the constraints on who may change its rules. The research must compare an explicit migration lifecycle, dormant-account policy, client verification path, and monetary-change boundary against existing upgradeable systems. Optional agent permissions are one test of residual authority, not the defining comparison.

Evidence would include owner-only transfers and migration, independently reproducible state transitions, affordable upgrades under realistic workloads, and a demonstration that the new network and its authority structure do not introduce larger risks than they solve. Delegation exposure should also be quantified wherever that feature is enabled. If equivalent guarantees are available on an existing network with lower total risk and cost, that is a substantive result for the currency proposal.

## 3. System model and trust boundaries

### 3.1 Participants

The primary participants are holders, recipients, and the operators and clients that establish and verify settlement. A holder controls an owner credential for administering an account and directly authorizing payments. A wallet helps the holder inspect balances, verify network and monetary context, and authorize transfers or credential changes. In the proposed network, validators order operations and execute the same state machine; non-validating nodes may relay or query that state.

An optional agent controls a separate credential whose authority is limited by an owner-created policy. Its client translates an assistant's request into a signed payment. The core ownership and settlement model does not require the holder to appoint an agent.

A signature authenticates a credential's approval of bytes. It does not prove that the human understood those bytes or that a purchase is sensible. Wallet review and secure signing environments are therefore part of the practical security boundary even though their interfaces are not consensus rules. Software maintainers and upgrade participants affect the rules holders are asked to adopt; their authority and its limits must also be visible.

### 3.2 Architecture and current boundary

![Aven architecture: proposed owner and optional agent clients submit signed requests to a proposed Cosmos SDK application and CometBFT network. The implemented local keeper validates authorization and either updates SDK/IAVL state or rejects without changing keeper state.](../assets/architecture.svg)

**Implemented:** a local harness supplies a chain identifier, block time, account genesis, and signed operations directly to the keeper. The keeper uses SDK cached state and IAVL storage. There is no BaseApp transaction-routing module, public RPC, persistent node process, or running validator set.

**Proposed:** owners can hold funds, submit direct payments, and replace credentials without creating any delegation. Owner clients and optional agent clients submit transactions through a standard SDK application; CometBFT establishes order; the application checks authorization at execution; committed state is exposed through queries and verifiable receipts. An indexer may improve search, but its results must not become an alternative source of ownership authority.

### 3.3 Adversary and assumptions

The primary threat scenarios are forged ownership authorization, compromise of signing environments, failure or capture of settlement authority, and misuse of migration or monetary-rule changes. The adversary may submit arbitrary transactions, observe public data, reorder requests when acting as a proposer, and attempt replay or resource exhaustion. It may compromise some owner devices or validators and may attempt to persuade operators to adopt a harmful upgrade. Separate scenarios consider a practical break of a signing algorithm and failure of the consensus fault threshold.

Where owners enable delegation, the adversary may also control an agent or its tools and try to exceed its authority. Where recovery is introduced, guardian compromise and collusion become additional threat paths. Those optional paths must be included in the applicable security profile rather than treated as independent product details.

Local authorization arguments assume correctly implemented signature verification, uncompromised credentials relevant to the argument, deterministic execution, and valid contextual inputs. Network settlement additionally requires authenticated consensus, appropriate validator distribution, availability, and client verification. Monetary predictability depends on defined issuance and change authority. The local harness establishes neither network nor monetary-governance assumptions.

Block time is supplied by the execution context, not a local clock consulted inside the keeper. The proposed network must specify acceptable timestamps, monotonic progression, and clock-manipulation limits. A validator-controlled time jump can affect allowance resets and expiry even when payment signatures remain valid.

### 3.4 Objectives

The principal objective is trustworthy ownership and settlement across changes in security technology. Application-level requirements include balance integrity, owner-authorized credential changes, rejection of stale requests, and deterministic state transitions. Optional delegation adds confinement and bounded spending requirements; it must not weaken the owner's continuing authority.

| Layer | Required assurance | What the prototype establishes |
| --- | --- | --- |
| Ownership authorization | Only an authorized route can spend or replace credentials under its stated assumptions. | Local signature and state-transition checks. |
| Settlement | Participants agree on a verifiable committed history. | No running consensus network or client proof path. |
| Security transition | Every relevant trust path migrates under explicit rules. | Local owner rotation and revocation of existing policies only. |
| Monetary integrity | Supply and allocation changes follow disclosed rules. | Genesis-only test units and a local conservation invariant. |
| Governance | Upgrade authority and its effects on holders are constrained and inspectable. | No implemented governance or activation process. |

Availability, censorship resistance, purchasing power, adoption, and device security require evidence beyond local authorization checks. An unforgeable signature alone does not ensure inclusion, a valuable asset, or merchant performance.

## 4. State model and notation

### 4.1 Global state

The experimental state consists of an account map A, policy map P, collected-fee amount F, and genesis-initialized marker I. Execution receives context C containing a chain identifier and block timestamp t. The context also has a block height, but the current keeper does not use height in authorization decisions.

```text
S = (A, P, F, I)
C = (chain_id, block_height, t)
Apply(S, C, tx) -> (S', accepted) or (S, rejected)
```

All monetary quantities are non-negative uint64 integers in uaven. The prototype uses an additional bound M = 10^15 on initial total supply and individual monetary inputs. This is an experimental arithmetic limit, not a proposed AVEN supply schedule or a statement about decimal precision.

### 4.2 Account record

This record represents an ordinary holder independently of the optional policy map. Direct ownership and credential replacement do not require any agent registration.

| Field | Meaning and experimental rule |
| --- | --- |
| id | Stable account identifier; provisioned at genesis. |
| owner | Algorithm name and public-key bytes. |
| version | Authorization version; initially 1; increases on accepted rotation. |
| sequence | Shared replay counter; initially 0; increases on every accepted operation. |
| balance | Available native-unit amount. |

Genesis identifiers match the regular expression below. The entire identifier is part of the account-map key; it is not derived from the current public key. An ownership update therefore does not require renaming the account. Human-readable genesis identifiers are convenient test names, not a specified public registration or naming system.

```text
^[a-z][a-z0-9-]{0,63}$
```

There is no ordinary account-creation operation in this profile. A public network would need to define identifier allocation, collision handling, creation fees, anti-squatting measures, and any privacy consequences before opening registration.

### 4.3 Policy record

Policies extend an existing owner-controlled account with optional spending authority. An empty set of policies is a valid and important operating case.

| Field | Meaning |
| --- | --- |
| id | Unique policy identifier within an account; never reused in the prototype. |
| agent | Agent algorithm and public key. |
| recipients | Between 1 and 32 existing recipient identifiers. |
| budget | Maximum amount plus fees charged in a period. |
| per_payment | Maximum principal amount of one payment. |
| fee_budget | Maximum cumulative fees in the same period. |
| period_seconds | Positive window duration, at most 31,536,000 seconds. |
| expires_at | Timestamp after which spending is invalid. |
| created_at | Acceptance time of the delegation, assigned by execution. |
| window | Index of the current recorded expenditure window. |
| spent | Principal plus fees recorded in that window. |
| fees_spent | Fees recorded in that window. |
| revoked | Whether the policy has been deactivated. |

The owner supplies the limits and agent identity. Execution overwrites creation time, recorded window, counters, and revocation flag. A caller cannot initialize a delegation with manipulated accounting history. The prototype does not deduplicate recipients; duplicate entries do not expand spending authority but still consume the 32-entry limit.

### 4.4 Storage layout

```text
account/<account_id>             -> Account JSON
policy/<account_id>/<policy_id>  -> Policy JSON
fees                            -> uint64 JSON
initialized                     -> marker
```

The identifier alphabet excludes slashes, avoiding ambiguity in these prefixes. JSON is an implementation representation, not a finalized cross-language consensus encoding. IAVL commits produce an authenticated state root in the harness, but proof-serving APIs and a light-client verification path have not been built.

## 5. Transactions, signatures, and replay protection

### 5.1 Transaction envelope

| Field | Meaning |
| --- | --- |
| chain_id | Context identifier to which this request is bound. |
| account_id | Account whose authority and funds are used. |
| version | Expected current authorization version. |
| sequence | Expected current account counter. |
| expires_at | Transaction expiry, separate from policy expiry. |
| kind | transfer, delegate, revoke, or rotate. |
| policy_id | Non-empty only when selecting agent authority. |
| recipient | Transfer destination; also the experimental revocation target field. |
| amount, fee | Principal and fee in integer uaven. |
| policy | Policy parameters for delegation. |
| new_credential | Replacement credential for rotation. |
| new_key_proof | Signature by the replacement credential. |
| signature | Signature by the current owner or selected agent. |

This envelope intentionally reflects the existing code, including the overloaded recipient field used to revoke a policy. A production schema should replace that overloading with operation-specific messages. Optional and unknown fields also need strict decoding rules before public submission is supported.

### 5.2 Signing representation

The prototype clears both signature fields, marshals the fixed Go Transaction structure, and prefixes the result with a domain label. The new-key proof uses a different prefix over those same transaction signing bytes. The labels below contain an actual terminating zero byte, written as an escape for readability.

```text
body(tx) = GoJSON(tx with signature=nil and new_key_proof=nil)
D_tx     = "aven/transaction/v1\x00"
D_new    = "aven/new-key-proof/v1\x00"
m_tx     = D_tx || body(tx)
m_new    = D_new || m_tx
sigma    = Sign(current_authority, m_tx)
proof    = Sign(replacement_key, m_new)
```

The body includes the replacement public key for a rotation. The owner signature does not cover the bytes of the attached new-key proof, but it does bind the key and requested transition. The proof must independently verify against that same body. Substituting a different key changes the body and invalidates authorization.

Domain separation prevents a payment signature from being interpreted as a new-key proof under the same verification operation. It does not compensate for unsafe primitives or a wallet that signs attacker-chosen content without meaningful review.

Go's JSON encoder serializes byte slices as base64 and omits fields marked omitempty when empty. These details matter to reproducing the current bytes. The absence of maps and floating-point values simplifies the implementation but does not make this a portable canonical encoding. Before networking, Aven must select a deterministic wire format, reject ambiguous encodings and unsupported fields, bound decoded sizes, and publish cross-language test vectors. A production transaction identifier and its handling of randomized signatures remain open.

### 5.3 Replay checks

A request MUST match the execution chain identifier, current account version, and current sequence, and MUST have expires_at greater than the execution timestamp. Successful execution increments the sequence exactly once. Rotation also increments the version. Counters at the uint64 maximum reject operations that would overflow them.

Two requests carrying the same sequence may both be well-signed, but they cannot both be accepted in one serial state history: the first accepted request increments the stored sequence. A replay after that point fails. Chain identifiers only distinguish contexts when deployments actually use distinct identifiers; copying state into a fork with the same identifier can preserve replay possibilities until state diverges. Deployment and fork-domain policy must address that case.

Owners and agents share one sequence. This simplifies analysis but creates contention between independent clients. A production design may introduce scoped counters, provided it preserves account-wide administrative revocation semantics. That change would require new analysis rather than a silent optimization.

## 6. State-transition rules

### 6.1 Common validation and atomicity

The keeper opens an SDK cache, evaluates the operation, and writes the cache only on success. Validation checks the chain, expiry, monetary bounds, account existence, version, sequence, selected authority, signature, and fee affordability before completing operation-specific work.

```text
Execute(S, C, tx):
    cached = CopyOnWrite(S)
    validate context, account, version, sequence, authority, signature
    apply operation to cached, including provisional fee deduction
    reject any failed operation or arithmetic condition
    add accepted fee to cached fee pool
    increment account sequence
    publish cached writes
```

A rejection does not deduct fees, change counters, or consume a sequence in this keeper. This property does not automatically extend to future BaseApp ante-handlers or mempool rules. A network specification must explicitly define gas charging and failure fees; the current local behaviour is not a promise of free failed transactions on a deployed chain.

### 6.2 Genesis

Genesis initialization is allowed once. It validates account names and credential lengths, rejects duplicate identifiers, and bounds aggregate initial balances by M. Validation runs inside a cache so a later invalid genesis entry does not leave earlier entries installed. Each account begins with version 1 and sequence 0. Genesis is the only implemented source of units.

The trusted genesis configuration decides who initially holds funds. This is an allocation trust assumption, not decentralization achieved through cryptography. Launch distribution, account registration after genesis, and economic issuance are separate unresolved decisions.

### 6.3 Owner transfer

An owner transfer uses an empty policy_id and a valid current-owner signature. The recipient MUST exist and differ from the sender; amount MUST be positive. The sender must cover amount plus fee, the recipient must remain within the monetary bound, and all common checks must pass. No delegation record is consulted or charged.

```text
sender.balance'    = sender.balance - amount - fee
recipient.balance' = recipient.balance + amount
F'                 = F + fee
sender.sequence'   = sender.sequence + 1
```

The prototype rejects unexpected policy, replacement-credential, and new-key-proof fields on transfers. Self-transfers are rejected to keep the state transition unambiguous in the initial profile.

### 6.4 Create a delegation

Only the current owner may create a policy. The operation has no transfer amount or recipient. The policy identifier MUST be unused for that account, including identifiers of revoked policies. The budget is positive and at most M; the per-payment ceiling is positive and no greater than the budget; the fee budget is no greater than the budget. The period is within the stated bound and expiry must be in the future.

Every recipient must already exist, and the agent credential must use a supported algorithm and public-key length. Execution sets created_at to t, window to zero, spent and fees_spent to zero, and revoked to false. The owner pays any transaction fee, but creating a policy does not reserve funds. Multiple policies can therefore promise allowances exceeding the available balance; actual transfers still require available funds.

### 6.5 Agent transfer

A non-empty policy_id selects the corresponding agent credential. In that case kind MUST be transfer. The policy must exist, not be revoked, and have a policy expiry strictly later than t. The signature must verify under the agent credential. All transfer and common checks continue to apply.

Let c be policy creation time, P its duration, B its budget, L its per-payment ceiling, Q its fee ceiling, and e its expiry. For a valid monotonic context with c <= t < e, the applicable fixed-window index is:

```text
w(t) = floor((t - c) / P)
```

If this differs from the stored window, expenditure counters reset for the new window. Let x be the principal and f the fee; s and q denote the current-window counters. Acceptance requires:

```text
x <= L
x + f <= B - s
f <= Q - q
sender.balance >= x + f
recipient is in the policy allowlist
```

On acceptance, s increases by x + f and q by f. Counters and balances update in the same cache, so a failed balance check or rejected fee cannot partially consume the allowance. The implementation uses bounded inputs and subtraction-based comparisons to avoid unsigned overflow in budget checks.

### 6.6 Revocation

Only an owner-authorized operation may revoke a policy. In the experimental envelope, recipient names the policy to deactivate and policy_id remains empty. Revocation sets revoked to true; it does not delete history, refund prior payments, or reset the identifier for reuse. Repeating revocation is accepted if all checks pass and can consume another sequence and fee.

Revocation has no retrospective effect. If a valid agent payment executes first, it remains accepted; if revocation executes first, the later agent request fails. Neither a wallet click nor a mempool acknowledgement establishes which operation has been ordered.

### 6.7 Owner credential rotation

This operation is the implemented experiment most directly connected to Aven's founding goal: replacing ownership protection while preserving the account relationship and recorded funds. It covers account authorization only; the wider network transition is specified as a separate research requirement in Section 8.

Rotation requires both the current owner's valid signature and a valid replacement-key proof bound to the transaction. The new algorithm must be supported. An ML-DSA-65 owner cannot rotate back to Ed25519 in this profile; Ed25519-to-Ed25519, Ed25519-to-ML-DSA-65, and ML-DSA-65-to-ML-DSA-65 changes are supported.

Acceptance installs the new credential, increments version and sequence, charges the authorized fee, and marks every policy for that account revoked. The identifier and recipient relationships do not change. Previously signed transactions fail version checks; a freshly signed transaction using the old owner key fails signature verification.

A version increase alone would not deactivate an old agent. Because versions are public, that agent could otherwise sign a fresh request with the new version. Explicit policy invalidation closes that path. The current implementation scans all policies for the account, making rotation cost proportional to policy history. This is acceptable only in the bounded local experiment. A production design needs a policy-count bound or epoch-based invalidation with equivalent semantics.

## 7. Worked execution traces

### 7.1 Owner-only payment and migration

An ordinary holder must benefit from security adaptation without using an assistant. Consider an independent scenario beginning with Alice at balance 1,000, version 1, sequence 0, and no policies. She rotates from Ed25519 to ML-DSA-65 with a zero administrative fee, then pays a recipient 25 uaven with fee 1 using the new credential.

| Step | Outcome | Alice | Recipient | Fees | Version | Sequence |
| --- | --- | --- | --- | --- | --- | --- |
| Genesis, no agent policies | Initialized | 1000 | 0 | 0 | 1 | 0 |
| Owner authorizes migration and proves new key | Accepted | 1000 | 0 | 0 | 2 | 1 |
| Old owner key attempts a fresh direct transfer | Rejected: signature | 1000 | 0 | 0 | 2 | 1 |
| New owner pays 25, fee 1 | Accepted | 974 | 25 | 1 | 2 | 2 |

This is a worked application of the specified rules, distinct from the existing executable demo below. It illustrates the desired account-level continuity: the identifier remains the same, migration does not itself create or remove units apart from an authorized fee, and direct payments continue under the replacement credential. It does not establish a network-wide migration or preservation of market value.

### 7.2 Optional agent payment and migration

The executable demo begins with Alice holding 1,000 uaven, a computing provider holding zero, and an empty fee pool. Alice initially uses Ed25519; the agent and replacement owner use ML-DSA-65. The policy permits only the provider, with B = 100, P = 60 seconds, L = 30, Q = 5, and expiry 600 seconds after creation. Administrative fees in this trace are zero.

| Step | Outcome | Alice | Provider | Fees | Version | Sequence |
| --- | --- | --- | --- | --- | --- | --- |
| Genesis | Accepted | 1000 | 0 | 0 | 1 | 0 |
| Create policy | Accepted | 1000 | 0 | 0 | 1 | 1 |
| Agent pays 20, fee 1 | Accepted | 979 | 20 | 1 | 1 | 2 |
| Replay same signed payment | Rejected: sequence | 979 | 20 | 1 | 1 | 2 |
| Agent requests 31 | Rejected: payment ceiling | 979 | 20 | 1 | 1 | 2 |
| Rotate owner to ML-DSA-65 | Accepted; policies revoked | 979 | 20 | 1 | 2 | 3 |
| Old agent signs a fresh request | Rejected: policy revoked | 979 | 20 | 1 | 2 | 3 |
| New owner pays 10 directly | Accepted | 969 | 30 | 1 | 2 | 4 |

The sum of account balances and collected fees remains 1,000. The per-window policy expenditure after the first payment is 21, not 20, because fees are included. The final direct owner payment does not use a delegation budget. The demo commits this state to IAVL; a commit hash varies across runs because fresh random credentials are generated.

### 7.3 Exhaustion and period reset

A separate test uses B = 60, L = 30, Q = 3, and P = 60. Two payments of 29 with fee 1 consume 30 each. A subsequent one-unit payment is rejected even with zero fee. Once the supplied block time advances by 60 seconds, a payment of 20 with fee 1 succeeds and the new-window counters become spent = 21 and fees_spent = 1.

Unused capacity does not accumulate. A policy with little activity in one window has the same next-window ceiling as a policy that exhausted its budget. Window resets are evaluated when a payment executes; they do not require a separate periodic transaction.

### 7.4 Concurrent payment and revocation

Suppose an agent payment and an owner revocation both use sequence 8. If the payment executes first, it increments the account to 9 and the signed revocation becomes stale. The owner must refresh and sign another revocation. If revocation executes first, the policy becomes inactive and the agent request is invalid.

This mechanism prevents both operations from spending the same sequence but does not prioritize owner intervention. An adversarial agent with sufficient allowance can create contention. A future design must evaluate independent control counters, revocation priority, or a separately authorized emergency path. None should be represented as already implemented, and any change must preserve replay safety under adversarial ordering.

## 8. Cryptographic profile and migration

### 8.1 Algorithm roles

The account-level experiment tests whether an owner can replace a legacy credential without moving balances to a newly named account. The prototype supports Ed25519 for that migration scenario and ML-DSA-65 for post-quantum application-signature experiments. The latter uses CIRCL v1.6.1. Public credentials include an algorithm label, and verification checks the expected key length before invoking the implementation. Unsupported labels are rejected.

NIST specifies ML-DSA in FIPS 204 and the hash-based SLH-DSA in FIPS 205. These are digital-signature standards. They do not provide merchant delivery, account recovery, consensus distribution, or a currency's economic backing. ML-KEM performs a different role in establishing shared secrets and is not the transaction-signature mechanism described here. [NIST post-quantum standards](https://csrc.nist.gov/projects/post-quantum-cryptography)

### 8.2 Size and implementation costs

| Signature profile | Public key bytes | Signature bytes | Prototype role |
| --- | --- | --- | --- |
| Ed25519 | 32 | 64 | Legacy owner and rotation comparison. |
| ML-DSA-65 | 1952 | 3309 | Agent and replacement-owner signatures. |

These are raw scheme sizes from the pinned implementations, not measured transaction sizes. JSON base64 representation expands a byte string of length n to 4 × ceil(n / 3) characters. A 3,309-byte signature therefore occupies 4,412 base64 characters, excluding its JSON field and surrounding transaction. A 1,952-byte public key occupies 2,604 characters. The corresponding encoded Ed25519 signature uses 88 characters. [Pinned CIRCL implementation](https://github.com/cloudflare/circl/blob/v1.6.1/sign/mldsa/mldsa65/dilithium.go)

A rotation carries a replacement public key and a new-key proof as well as current-owner authorization. Its bandwidth and verification cost therefore differ from an ordinary payment. The new-key proof also signs a domain-prefixed transaction body; the implementation does not supply an aggregate-signature optimization. Storage, propagation, cache pressure, and verification time must be measured independently of these arithmetic byte counts.

### 8.3 Planned algorithm retirement

The proposed lifecycle is supported, deprecated for new credentials, migration-only where justified, and retired. Each transition would need a public specification, test vectors, compatible software, announced activation rules, and a policy for dormant accounts. Software release dates alone cannot safely determine ownership changes.

The production algorithm registry must define allowed parameter sets, permitted transition edges, and the authority that changes them. A numeric security score attached to an algorithm would be insufficient: two schemes may fail under different assumptions and implementation conditions. If multiple schemes are combined, all-of versus any-of authorization must be explicit. A fallback that accepts either signature may preserve the weakest route.

### 8.4 Currency-wide migration lifecycle

Owner rotation is one transition within a larger change to the currency's security. A candidate network lifecycle separates preparation, deployment, holder migration, restriction of weakened routes, and post-transition verification. It requires a record of what is being changed, how it affects holders, and who can activate it.

| Phase | Intended action | Holder and verification requirement |
| --- | --- | --- |
| Assess | Identify affected schemes and every use of them. | Publish scope, uncertainty, and affected ownership, consensus, recovery, and client paths. |
| Prepare | Specify replacement rules and compatible clients. | Provide verifiable code, vectors, costs, and advance notice before a transition is required. |
| Enable | Allow reviewed replacement credentials and network support. | Holders can identify the applicable version and verify what they authorize. |
| Migrate | Update accounts and all other affected trust paths. | Reconcile account identities, balances, supply, and independently reproduced commitments. |
| Restrict | Apply an explicitly adopted retirement policy. | Disclose effects on non-migrating holders; no implied authority to seize their funds. |
| Verify | Check the resulting operating system and remove obsolete paths as specified. | Demonstrate continued settlement, access, and compatibility under the adopted policy. |

This lifecycle is proposed, not implemented. In particular, the prototype's account version is not a network-wide algorithm activation mechanism. Each transition needs defined authority, failure handling, and evidence about dormant accounts. No security transition should silently amend issuance or substitute a new owner. Any intended change in monetary rules requires its own disclosed process.

A migration record should identify source and target rule versions, affected state, activation conditions, an aggregate-supply reconciliation, client and validator compatibility, and the treatment of requests spanning the transition. A successful demonstration requires ordinary holders to verify post-transition ownership and settlement, not merely a successful transaction signed with the replacement scheme.

### 8.5 What migration cannot guarantee

If an attacker can already forge the active owner signature, it may authorize its own replacement key and supply a valid proof for that key. The proof establishes possession of the proposed key, not continuity with the legitimate person. Advance migration or a pre-existing independent recovery policy may help; neither permits guaranteed rescue after an arbitrary compromise.

An ML-DSA owner can currently authorize an Ed25519 agent. That delegated route remains dependent on the classical scheme, although its spending is restricted. Preventing owner-algorithm downgrade is therefore not equivalent to requiring every active authorization route to be post-quantum. A production profile must decide whether to forbid weaker delegated and recovery credentials.

Validator votes, light-client proofs, node identity, software updates, device firmware, and recovery signatures also need scrutiny. A successful ML-DSA payment in this harness is evidence only about that application-verification path.

## 9. Ownership integrity and security properties

### 9.1 Conditional local invariants

Ownership continuity requires both preserved quantities and correctly bounded authority. The following are informal arguments about the specified state machine, not machine-checked proofs or a proof of a deployed network. They assume correct implementation, valid contexts, safe arithmetic, and the credential assumptions identified in each statement.

**Conservation.** Let T be the initial sum of balances. With no issuance or withdrawal from the demonstrative fee pool, every accepted operation preserves:

```text
sum(account.balance for all accounts) + F = T
```

A transfer subtracts x + f from its sender, adds x to the recipient, and adds f to the pool. Administration subtracts only f and adds it to the pool. A rejected operation publishes no writes. Induction over accepted operations gives the stated equality. This argument would need revision if staking rewards, burns, reserve accounts, or failed-operation fees were introduced.

**Replay exclusion.** Once an operation at sequence q is accepted, the next state expects q + 1. The same signed request cannot be accepted again in that state history. This does not claim exclusion across forks that intentionally share both domain and state.

**Post-rotation exclusion.** Old-version requests fail the version check. Fresh requests signed by the old owner fail against the replacement credential. Fresh old-agent requests fail because all existing policies were revoked. These conclusions assume the new credential is not compromised and the selected scheme remains secure.

**Delegated confinement.** If the owner key is uncompromised and no other administrative path is added, possession of an agent key alone cannot create a delegation, revoke a policy, or rotate ownership. A non-empty policy_id is explicitly restricted to transfer. Omitting that identifier selects owner verification instead, which the agent cannot satisfy under the signature assumption.

### 9.2 Optional delegation: spending bound within one window

For one active policy, each accepted payment satisfies s + x + f <= B. Starting with s = 0, the total charged principal plus fees in that window cannot exceed B. The total fees also cannot exceed Q. Principal per operation cannot exceed L. These are accounting limits, not guarantees that B is affordable or that spending within B is beneficial.

Multiple policies have independent budgets and share the account balance. The maximum combined authorized exposure is not the largest individual budget. An owner should consider the sum of active allowances and any direct owner transactions. The prototype has no account-wide rolling exposure cap or reservation system.

### 9.3 Optional delegation: boundary bursts and lifetime exposure

Fixed windows are not rolling rate limits. An agent can spend nearly B immediately before a boundary and nearly B just after it, subject to balance, expiry, fee, and per-payment constraints. A short observation interval may therefore contain almost 2B of charges without violating either window's ceiling.

For a horizon [t0, t1) during which one policy is active, let W be the number of its fixed windows intersecting that horizon. With sufficient funds and no tighter constraint, B × W is an upper bound on that policy's charges. W is at most floor((t1 - t0) / P) + 2, a deliberately loose boundary-safe bound. Remainder of the current-window budget and account affordability can make actual exposure smaller. Other inflows may replenish the account, so the opening balance alone is not always a lifetime bound.

A future rolling-window, token-bucket, escrowed allowance, or lifetime-budget design could reduce specific exposures but would require different state and rules. The current policy has no lifetime cap beyond expiry, funds, and its per-window constraints.

### 9.4 Optional delegation: revocation latency and race exposure

The relevant revocation point is ordered execution, not UI intent. Before that point, the agent can attempt every still-valid payment its policy permits. Validator censorship, network outage, sequence contention, or an owner's unavailable signer can extend that period. A hard wall-clock loss bound cannot be claimed without assumptions about inclusion, clock accuracy, and the time needed to obtain owner authorization.

A wallet should display the remaining allowance, policy expiry, and pending revocation explicitly. It should not describe a submitted revocation as already effective. Reducing policy duration and allowance can reduce exposure but also increases administrative work and may interrupt legitimate automation.

### 9.5 Threat matrix

| Threat | Mechanism in scope | Residual risk or missing work |
| --- | --- | --- |
| Signature algorithm failure | Owner-authorized rotation and proposed system-wide migration. | A sudden break may precede migration; consensus, recovery, or client paths may remain vulnerable. |
| Stolen owner key | No sufficient protection after unrestricted owner compromise in this profile. | The attacker can transfer, delegate, or rotate; secure devices and any recovery policy need separate design. |
| Compromised settlement authority | Proposed consensus thresholds and client verification. | No running network establishes these assumptions; a local valid signature does not establish finality. |
| Harmful upgrade or hidden monetary change | Proposed explicit transition rules, holder-impact disclosure, and supply reconciliation. | Governance, activation constraints, and independent verification are not implemented. |
| Exclusion of dormant holders during retirement | Explicit migration notice and a required dormant-account policy. | No implemented policy guarantees access after a scheme is retired; non-migration does not establish consent to reassignment. |
| Old-key replay | Network, version, sequence, and expiry binding. | Fork-domain reuse and client encoding mistakes remain concerns. |
| Malicious time or ordering | Proposed consensus and timestamp rules. | The harness does not establish those guarantees. |
| Denial of service | Local bounded numeric fields and recipient count. | No complete gas, transaction-size, policy-history, or verification-work limits. |
| Prompt injection or stolen optional agent key | Recipient, amount, fee, and time restrictions plus revocation. | Permitted spending can still be wasted; valid requests can race revocation. |
| Guardian collusion, if recovery is adopted | Recovery not implemented. | A future guardian design creates an explicit seizure authority. |
| Malicious indexer or RPC | Proposed independently verifiable receipts. | No proof-serving client path currently exists. |

## 10. Consensus and network integration

### 10.1 Proposed foundation

The currency requires an agreed history of ownership and monetary operations, including during security upgrades. The ordering layer must preserve that history while its own credentials and client proofs can evolve. Account-level agility cannot substitute for this settlement requirement.

Aven's proposed research network uses a Cosmos SDK application with CometBFT for ordering and finality. The local harness pins SDK v0.50.14 and associated dependencies for reproducibility. That pin is not a recommendation to deploy an old release or a claim that its dependency tree has passed a current security review. No CometBFT node is started by the prototype.

The application needs standard message types, serialization, signature integration, module registration, genesis handling, persistent stores, queries, events, and resource accounting. Its behaviour must remain consistent across mempool simulation and execution, while recognizing that a request valid at admission may become invalid after an earlier operation changes state.

### 10.2 Consensus assumptions

The referenced CometBFT protocol proceeds through proposal, prevote, precommit, and commit, using voting power rather than a count of machines. Its security model requires fewer than one-third Byzantine voting power for the intended safety guarantees, with synchrony and honest participation conditions needed for progress. A commit uses more than two-thirds voting power. [CometBFT consensus specification](https://github.com/cometbft/cometbft/blob/v0.38.12/spec/consensus/consensus.md)

Two sets each exceeding two-thirds must overlap by more than one-third. That arithmetic motivates quorum reasoning but is not, by itself, the full safety proof: locking, round transitions, authenticated votes, and validator-set changes also matter. Aven does not replace those details with a new consensus claim.

A deterministic account sequence prevents duplicate spending within an agreed history. Consensus is still required to establish which history the participants accept. Valid signature checks on two isolated forks do not resolve a network partition.

### 10.3 Settlement, partitions, and verification

A future wallet must distinguish prepared, submitted, included-but-failed, and committed-success outcomes under the selected application's semantics. A recipient should rely on a verified committed result, not a local preflight or a node's unverified promise. An SDK state root alone is not a complete receipt: the client also needs the relevant commitment, proof, and a trusted way to authenticate the validator history.

A partition may halt progress rather than safely allowing both sides to finalize competing payments. Operational procedures must define restart behaviour, validator-key protection, trusted checkpoints, and recovery from software faults. Operators must avoid signing conflicting votes during migration or disaster recovery. No reset procedure should silently rewrite finalized balances.

### 10.4 Validator migration and stake

An account's owner key and a validator's consensus key have different roles. Replacing the first does not update the second. Post-quantum validator changes can affect vote size, network limits, signer hardware, genesis encoding, light clients, and evidence verification. Those changes require a separate compatibility and security plan.

The proposed economic direction is proof of stake, but the prototype has no validator admission or staking module. Stake distribution, voting concentration, unbonding, equivocation evidence, downtime handling, long-range attack protection, and parameter governance must be specified. A local test network with a few controlled validators would demonstrate integration, not economic decentralization.

## 11. Resource limits and performance model

### 11.1 Work per operation

Security adaptation must be affordable for holders and operators. If replacement signatures or migration operations cannot be processed under realistic resource limits, a nominal upgrade path may fail precisely when the currency needs it. Ordinary direct payments and owner rotation are therefore primary workloads; delegated spending is an additional workload where enabled.

A normal transfer verifies one authorization signature, reads account and possibly policy records, updates a small number of records, and modifies the fee pool. Recipient checks scan at most 32 entries. Rotation verifies current-owner authorization and replacement-key proof, then scans the account's policy history. The latter is currently unbounded by policy count.

| Operation | Signature verifications | Additional scaling concern |
| --- | --- | --- |
| Owner transfer | 1 | Account and fee-pool writes. |
| Agent transfer | 1 | Allowlist scan and policy accounting. |
| Delegate | 1 | Recipient existence checks and new policy storage. |
| Revoke | 1 | Policy lookup and write. |
| Rotate | 2 | Work proportional to stored policies for the account. |

These counts describe the application path, not total work across the network. Replicated execution, consensus votes, peer propagation, proofs, and database maintenance add costs. Current tests do not establish sustainable throughput under any production workload.

### 11.2 Capacity constraints

Let B_block be the allowed transaction bytes per block and b_tx the mean encoded transaction size for a specified workload. Ignoring other limits gives an optimistic transaction-count ceiling floor(B_block / b_tx). Let T_exec be the execution-time budget and tau_tx a measured per-transaction execution cost under that same workload. A second optimistic ceiling is floor(T_exec / tau_tx).

```text
N_block <= min(floor(B_block / b_tx), floor(T_exec / tau_tx))
```

This expression is an analytical upper bound, not a TPS result. Storage latency, block-propagation time, vote verification, hardware variation, and contention can lower attainable capacity. Different workload mixes change both b_tx and tau_tx. A benchmark consisting only of owner transfers cannot establish rotation or agent-payment capacity.

### 11.3 Gas and state growth

A production cost model should charge for encoded bytes, signature verification by algorithm and parameter set, reads, writes, and persistent policy storage. A conceptual model is:

```text
work(tx) = base + c_bytes * encoded_bytes
                 + sum(c_verify[algorithm] for signatures verified)
                 + c_read * reads + c_write * writes
```

Coefficients must come from reproducible measurements and conservative operational margins. They are not specified fee prices. Limits must be applied before expensive decoding or signature work where possible. Transaction bytes, public-key bytes, supported algorithms, policy count, lifetime, and per-block verification workload need explicit ceilings.

The prototype allows zero fees and keeps every policy identifier permanently used. Neither is a sufficient spam or storage policy. Pruning must preserve replay and revocation semantics: deleting a revoked policy must not make its identifier available for an old signature to recreate unexpectedly. An epoch-based identifier space, tombstones, or bounded history could be evaluated.

### 11.4 Mempool behaviour

Preflight validation may reject obvious invalid requests, but its results are provisional. A balance can change before inclusion; another operation can consume a sequence or revoke a policy. Nodes need admission limits and revalidation rules to avoid spending unbounded resources on transactions that cannot execute. Owner control requests may need a distinct inclusion policy, but that cannot bypass signature or ordering rules.

## 12. Asset economics and security funding

### 12.1 Why a native asset is being considered

AVEN is the proposed unit of an experimental digital currency. Its monetary case must explain why people would voluntarily hold it, accept it in payment, and trust its rules across changes in security technology. Fees and validator stake are possible functions within that system; demand for those functions alone does not establish a useful currency or durable purchasing power.

Ownership confidence and monetary confidence are related but distinct. Cryptographic migration can help preserve who is entitled to spend recorded units. It cannot alone determine what those units buy, prevent discretionary dilution, or make recipients accept them. Aven therefore needs an explicit issuance policy, transparent allocation, sustainable settlement security, and a credible process for monetary-rule changes alongside its technical migration design.

The current direction is an independently priced asset with no promised reserve backing, redemption peg, yield, or appreciation. The choice of an independent currency must still be justified against building the ownership mechanisms on an existing network or using them with an established asset. The research should evaluate migration guarantees, operator incentives, adoption costs, and concentration risks in each route.

For an independent proof-of-stake network, native fees could allocate execution resources and stake could establish economic consequences for validator misconduct. Those operational roles are parts of the proposed monetary system, not its founding purpose. A supply schedule or token launch should follow a coherent currency and security model rather than serve as a substitute for one.

### 12.2 Supply-policy alternatives

| Policy | Potential benefit | Main unresolved cost |
| --- | --- | --- |
| Fixed issuance ceiling | Predictable maximum dilution. | Fees or reserves must fund long-term security when issuance ends. |
| Continuing issuance | Ongoing nominal reward source. | Holder dilution and uncertain real security value. |
| Treasury-funded bootstrap | Explicit early funding budget. | Finite runway and authority over treasury spending. |

No numerical supply, allocation percentage, or reward schedule is adopted in this draft. Predictability must cover both the rule itself and who has authority to change it. A security migration must reconcile outstanding quantities and separately disclose any proposed issuance or allocation change; migrating a key is not holder consent to such a change. The local M bound is not a tokenomics decision. A complete launch specification must disclose genesis allocation, vesting, governance influence, treasury control, issuance transitions, and conditions under which monetary rules may change.

### 12.3 Security-budget model

Let R_f be fees paid per period, R_i newly issued units allocated to validators, and R_t any treasury subsidy. Gross validator compensation is R_f + R_i + R_t. At exchange value p, its purchasing-power value is p times that total. Validator costs include compute, storage, networking, secure signing, monitoring, and operational risk.

```text
gross_reward_units = R_f + R_i + R_t
net_operating_value = p * gross_reward_units - operating_costs
```

Positive operating value can help participation but does not prove security. Operators may concentrate under common control, accept bribes, or have correlated failures. Issuance increases a nominal budget while diluting holders; price declines can reduce real compensation and the market value of stake simultaneously. The prototype's collected-fee pool does not implement any of these reward flows.

Attack cost cannot simply be declared equal to market capitalization or total stake value. Relevant factors include obtainable voting power, liquidity, borrowing, key compromise, validator collusion, recoverable slashable amounts, and external profit opportunities. Safety failure and censorship also have different thresholds and consequences. A launch decision requires scenario analysis rather than a single headline ratio.

### 12.4 Payment usability and volatility

A useful payment currency needs intelligible units, verifiable settlement, workable transaction costs, and reasons for counterparties to accept payment. These requirements apply to ordinary holders and merchants before any agent integration. The proposed wallet should distinguish balances and settlement guarantees from estimates of market value. None of the current code establishes purchasing-power stability or adoption.

A native-unit allowance, if an owner enables one, limits units spent rather than fiat purchasing power. A 100-AVEN policy can represent a very different economic exposure after a price change. Fiat-denominated restrictions would introduce price feeds, freshness requirements, manipulation risks, and conversion rules; these are outside the current profile.

Aven's monetary evaluation should consider direct payments, long-held balances, costs of required security updates, and operation during periods of low demand. Where holders must pay migration fees, their ability to migrate small balances requires explicit analysis. Security adaptation that economically strands holders would fail an important part of the currency's purpose even if the replacement signature verifies correctly.

A future stable-value asset would retain separate issuer, custody, redemption, and external-chain risks. Accepting it does not automatically transfer its economic guarantees to AVEN. Whether Aven's monetary direction should change would require an explicit design decision rather than a silent claim of stability.

## 13. Recovery and emergency operations

### 13.1 Credential loss versus compromise

Continuity of legitimate ownership depends on identifying what remains trustworthy during an incident. Recovery is relevant to the currency because loss of access and unauthorized seizure can both defeat that continuity, even when balances remain in the ledger. Aven must disclose the authority and limitations of each access-restoration route.

Loss means the owner cannot sign; compromise means an attacker can sign. These require different responses. Adding a guardian route can help with loss while creating an alternate seizure route. A device replacement workflow that assumes the current key is available is rotation, not recovery after complete key loss.

No guardian recovery is implemented. Its proposed design should use a pre-authorized policy rather than an administrator deciding ownership after the fact. Guardian keys, thresholds, challenge periods, and restrictions must be visible to the owner before they become effective.

### 13.2 Candidate recovery state machine

A candidate for analysis is: normal, recovery-requested, challenge-period, and replacement-activated. Guardians meeting the stored threshold would request installation of a specified credential with new-key proof. A delay would allow inspection and a defined challenge action. Activation would change the authorization version and invalidate agents, with a precise rule for transactions during the delay.

Several choices remain open. If the current owner can always cancel, a thief with that key may block recovery indefinitely. If guardians can override the owner, colluding guardians may seize an uncompromised account. Freezing outgoing payments reduces immediate theft but enables denial of service through malicious recovery initiation. The threshold alone does not resolve these conflicts.

Recovery credentials need independent security assumptions and migration procedures. A post-quantum owner with a vulnerable guardian route is still exposed through that route. Recovery should not be advertised as risk-free insurance or enabled without explicit consent.

### 13.3 Emergency algorithm failure

The desired response preserves legitimate ownership and verifiable monetary state while reducing exposure. Replacing an algorithm, restoring settlement, and deciding which accounts may spend are different actions with different authority requirements. An emergency response must state which of these actions it actually performs and what rights or access may be affected.

A response plan should identify affected credentials, relevant transaction domains, exposure of validator and client infrastructure, available replacement schemes, and whether honest owners still have an independent means of authorization. It should document what operators may suspend, who can propose a software change, and how the resulting state is verified.

The experimental profile contains no administrator freeze or rescue key. Adding emergency powers would change the trust model and require a new specification. If an algorithm has already failed, a migration signed only by that algorithm cannot reliably distinguish owner and attacker. Dormant balances must not be silently reassigned under an asserted security emergency.

## 14. Governance and protocol upgrades

### 14.1 Separate technical and economic authority

Security that can evolve is credible only when the power to change it is also bounded. Holders need to know who can propose, approve, and activate changes, and whether those powers can alter spending access, ownership, or supply. The same migration machinery that enables resilience could otherwise undermine the trust Aven is intended to earn.

An account's ownership rules, a validator's consensus rules, and the community's software-adoption process are distinct. A governance vote should not be described as owner authorization. An algorithm registry update may alter which spending routes remain valid, so its effects on existing accounts must be analyzed explicitly.

The proposed upgrade process requires a public specification, compatibility analysis, implementation review, test-network exercise, activation conditions, and an incident plan. Whether activation is coordinated by stake voting, operator agreement, or another mechanism remains open. Any mechanism has capture and availability risks.

### 14.2 Upgrade correctness

For an agreed migration height h, the transition should define how every pre-upgrade record becomes a post-upgrade record, including balances, versions, sequences, active policies, revoked identifiers, and pending operations. Operators must independently reproduce the resulting state root on an agreed input snapshot. Replaying a signed request across the upgrade must not unexpectedly enlarge its authority.

Changes to signing bytes, budget semantics, period alignment, or failure fees are protocol changes. They cannot be treated merely as a wallet release. A new interpretation must use an explicit version or activation boundary, and clients need a way to discover the applicable rules before signing.

### 14.3 Dormant accounts and dissent

Algorithm retirement creates a real conflict: continued acceptance may expose old balances, while suspension may make unresponsive owners unable to spend. Migration windows and advance notice reduce operational risk but do not eliminate that trade-off. This draft adopts no confiscation or redistribution policy for dormant accounts.

A sufficiently coordinated community can fork the software, and users may disagree about which history or rules to recognize. The paper cannot promise to remove that social choice. Its obligation is to make the specified powers and consequences inspectable rather than obscure them behind the word decentralized.

## 15. Holder wallet, settlement, and optional agent integration

### 15.1 Proposed application views

The primary holder journey is to establish control of an account, inspect balances and applicable rules, make direct payments, verify settlement, and replace credentials when necessary. The interface must make account-level rotation distinguishable from a completed network-wide security migration. A holder should be able to complete that journey without creating an agent policy.

The proposed Wallet view presents account identity, balances, and direct payment review. Security presents current owner credentials, supported transition choices, required actions, and the effects of pending changes on access and permissions. Activity distinguishes committed payments and ownership changes from pending requests and locally rejected attempts. Where adopted monetary rules are exposed, the wallet should link them to the applicable network and version rather than imply an interface can guarantee purchasing power.

AI agents is an optional permissions view showing recipients, allowance periods, expenditure, expiry, and revocation status. Its function is to extend the currency's payment utility under retained owner control. It does not replace ordinary ownership or define the reason to hold the asset.

[Explore the companion app concept](../app-blueprint.html). It is an explanatory browser simulation, not a connected wallet. It focuses on delegated-payment and rotation scenarios, does not generate signatures or communicate with the Go keeper, and uses a fixed budget window without a live timer. It is not a complete design for the holder journey or monetary disclosures described here. Interface appearance is not a normative protocol component.

### 15.2 Signing and client responsibilities

A wallet should show the exact account, network, recipient, amount, fee, operation, and administrative consequences before obtaining owner approval. An agent client's signing service should receive structured payment requests and independently enforce policy checks as defence in depth. Its local judgement cannot override the on-chain policy, and the AI model itself need not possess the private key.

Private credentials should remain in an appropriate protected environment. Public validators need verification material and signed requests, not private keys. Browser key management, backup, hardware support, and secure software distribution remain unimplemented; an attractive interface would not establish their security.

### 15.3 Receipt and query requirements

A proposed query service should expose account and policy state at an identified height, supported algorithms and rule versions, and the outcome of an operation. A receipt must identify its transaction, execution result, block context, and verifiable connection to committed state. The proof format and client trust initialization have not been selected.

An indexer may record failed submissions that never become on-chain records, but it must label that distinction. Off-chain merchant invoices and delivery attestations should be kept separate from claims about payment finality. Consumer disputes and refunds are commercial or application processes unless a future protocol explicitly introduces escrow.

## 16. Privacy and interoperability

The initial ledger is transparent. Account identifiers, public credentials, destinations, and policy patterns can expose relationships and routines. Persistent identities improve continuity but may increase linkability. Publishing an approved merchant list can reveal business activity even before a payment occurs. A public network should minimize unnecessary metadata without claiming anonymity it does not provide.

Privacy extensions require separate consideration of their cryptographic assumptions, proof-generation costs, and interaction with policy enforcement. A hidden recipient cannot simply be checked against a public allowlist without a specified mechanism. Similarly, key rotation does not erase historical public data.

Bridges, wrapped assets, and external price or identity services introduce additional authority and availability dependencies. Interoperability must specify what is authenticated, by whom, and under which consensus or custody assumptions. A post-quantum signature on Aven cannot strengthen a vulnerable external bridge or a dishonest asset issuer. These integrations are deferred.

## 17. Implementation and reproducibility

### 17.1 Pinned research artifact

The artifact tests mechanisms for the currency's ownership layer. It does not establish a monetary system merely because it records units called uaven. The relevant evidence is whether its operations enforce the documented authority and continuity properties; settlement, governance, and monetary claims require their own artifacts.

The documented application behaviour is pinned to [prototype commit 8fdb903](https://github.com/Osalumense/aven-research/tree/8fdb903/prototype). Its module uses Cosmos SDK v0.50.14, store v1.1.1, CometBFT types v0.38.12, and CIRCL v1.6.1. CometBFT types in dependencies do not mean consensus is running. The application stores state in a memory-backed SDK multistore.

| Source component | Responsibility |
| --- | --- |
| aven/types.go | Account, policy, transaction, and genesis records. |
| aven/crypto.go | Signing, verification, domain labels, and replacement-key proof. |
| aven/keeper.go | Validation and cached state transitions. |
| aven/local.go | Supplied context, in-memory SDK store, and test harness. |
| aven/keeper_test.go | Integration and rejection checks. |
| cmd/aven-demo/main.go | End-to-end worked trace. |

From the prototype directory, a supported local Go setup can reproduce the tests and demonstration with the following commands. First-run dependency downloads and compilation may be substantial. A successful demonstration exits with zero; it does not start a network or retain state after exit.

```sh
go test ./...
go test -race ./...
go run ./cmd/aven-demo
```

### 17.2 Existing evidence and its limits

Local tests and the demo passed on macOS, and GitHub Actions passed race-enabled tests and the demo on Linux during prototype development. These observations establish a tested artifact under those environments. They are not a benchmark, independent audit, or guarantee that future edits preserve behaviour.

| Test area | Evidence exercised |
| --- | --- |
| Signed payments and replay | Accepted transfer, conserved units, stale sequence, tampering, wrong network. |
| Policy constraints | Recipient, principal, fee, expiry, administrative rejection, numeric bounds, self-transfer. |
| Window accounting | Exact exhaustion, rejected extra spend, reset, eventual policy expiry. |
| Revocation | Owner deactivation followed by agent rejection. |
| Rotation | New-key proof, version increase, old-owner rejection, old-agent rejection, downgrade rejection. |
| Genesis and isolation | Reinitialization rejection and atomic handling of invalid genesis. |
| Signature schemes | Valid, tampered, and malformed signatures for both supported algorithms. |
| SDK storage | IAVL commit and reload within the harness. |
| Deterministic execution | Same supplied history produces matching roots across two local stores. |

The concurrency check orders two requests carrying the same sequence; it is not a distributed-load or network-race experiment. The reload check uses the harness's in-memory database; it does not demonstrate process-restart durability. The deterministic-root test uses the same keys and transactions within one test, not independently implemented cross-language clients.

### 17.3 Required evaluation programme

A publication-quality evaluation should fix the source revision, compiler, dependency lock, hardware, operating system, database configuration, signature scheme, workload, and network conditions. It should publish the generator, inputs, repetitions, warm-up method, and distributions rather than only a favourable mean.

| Experiment | Measurements | Acceptance question |
| --- | --- | --- |
| Signature microbenchmarks | Sign/verify latency distributions, memory, key and signature sizes. | Are target signing devices and validators practical? |
| Keeper workload | Execution cost, allocations, writes, rejection cost. | Can valid and adversarial requests be bounded? |
| Policy-history growth | Rotation work versus policy count. | Is invalidation affordable under worst-case history? |
| Encoding interoperability | Independent clients and byte-for-byte vectors. | Do all clients sign the same intended operation? |
| Multi-validator network | Finality latency, ordinary-payment throughput, propagation, vote traffic, and continued verification during transitions. | Can holders settle and verify payments under the stated assumptions? |
| Fault injection | Partitions, unavailable validators, clock limits, corrupt inputs, restarts. | Which guarantees hold and how does recovery proceed? |
| Algorithm migration | Mixed clients, owner-only account updates, validators, client proofs, dormant holders, policy invalidation, and supply reconciliation. | Does the complete transition preserve ownership and verifiable monetary state? |
| Monetary and adoption analysis | Issuance authority, allocations, validator incentives, costs borne by holders, and acceptance use cases. | Is the currency proposition credible beyond the authorization prototype? |
| Security review | Protocol findings, code findings, remediation evidence. | Are claimed boundaries independently supported? |

No TPS, mobile-signing latency, recovery success rate, or attack-resistance measurement is supplied by this draft. The byte counts in Section 8 are exact representation arithmetic; capacity expressions in Section 11 are models. Keeping those categories distinct prevents a proposed benchmark from being presented as a result.

## 18. Development gates and unresolved decisions

### 18.1 Gates

The first gate is a currency-level requirements and threat specification: what ownership and monetary properties Aven promises, which parties can change them, and why an independent currency is justified against credible alternatives. This must identify the full set of cryptographic and institutional trust paths rather than only the owner-signature library.

The second gate is a precise application specification with deterministic wire encoding, machine-readable positive and negative vectors, and independently reviewed state transitions for direct payments and credential replacement. Delegation is evaluated as an optional extension, including any residual authority after an owner change.

The third gate is a BaseApp application with persistence, bounded resource accounting, verifiable queries and receipts, and a holder-facing test wallet, integrated with a multi-validator network. Documented fault thresholds, clocks, key management, and restart procedures must support ordinary settlement.

The fourth gate is a complete security-transition exercise covering holders without agents, any enabled agent policies, validators, client proofs, supported software, dormant accounts, migration costs, and reconciliation of monetary state. The fifth is independent security, governance, and economic review, including allocation authority, voluntary acceptance, and security funding under low demand. A mainnet proposal should follow these results and identify remaining deviations; a calendar date is not a substitute for passing a gate.

### 18.2 Decision register

| Decision | Current position | Evidence needed |
| --- | --- | --- |
| Currency proposition and independent chain | Cosmos-based ownership experiment; no mainnet commitment. | Evidence of useful monetary adoption and an advantage over credible existing-platform alternatives. |
| Account registration | Genesis only. | Public identifier, fee, anti-spam, and collision specification. |
| Wire format and transaction identifier | Experimental Go JSON. | Portable encoding, size bounds, and cross-client vectors. |
| Replay architecture | One shared account sequence. | Analysis of owner intervention and multi-agent contention. |
| Policy invalidation | Scan and revoke all policies on rotation. | Bounded-history or epoch design with equivalent safety. |
| Production signature suite | ML-DSA-65 experiment; legacy Ed25519 supported. | Device benchmarks, implementation review, alternate-scheme strategy. |
| Validator cryptography | Not integrated. | Compatible consensus, evidence, and client-proof implementation. |
| Recovery | No implemented route. | Explicit authority, cancellation, delay, and conflict analysis. |
| Monetary rules | No adopted supply or reward schedule. | Disclosed issuance and amendment authority, allocations, vesting, voluntary-acceptance case, and stress analysis. |
| Governance and dormant balances | No implemented activation or confiscation power. | Clearly bounded transition authority, holder-impact rules, monetary-state reconciliation, and dormant-account treatment. |

The presence of unresolved entries is not a claim that the design is launch-ready. Each entry identifies work that cannot be replaced by a longer narrative. The next revision should close decisions with artifacts, measurements, and independent review rather than silently turning proposals into asserted facts.

## 19. Conclusion

Aven began with a currency question: can digital money remain worthy of its holders' trust when advances in AI and computing change the assumptions protecting ownership? Its objective is a credible digital currency whose security can evolve while legitimate ownership, verifiable settlement, and disclosed monetary rules remain coherent.

The current prototype addresses only part of that objective. It demonstrates owner-authorized credential replacement, direct payments, replay checks, and optional bounded delegation in a local state machine. These mechanisms provide useful evidence about account-level authority. They do not establish network-wide post-quantum security, purchasing power, adoption, or trustworthy governance. Agent payments are a possible use of the currency rather than its founding purpose.

The next work must connect local authorization to complete security transitions, independently verifiable settlement, constrained upgrade powers, and a defensible monetary model. Aven should be judged by whether holders can continue to own, verify, and use their money under those changes, including when they never delegate to an agent. The proposal remains conditional on that evidence; the name of a new asset or the length of its specification cannot supply it.

## References and revision history

[Bitcoin: A Peer-to-Peer Electronic Cash System](https://bitcoin.org/bitcoin.pdf).

[Ethereum founding white paper](https://ethereum.org/whitepaper/). The original proposal is historical and does not describe every feature of today's Ethereum.

[Solana: A New Architecture for a High Performance Blockchain](https://solana.com/solana-whitepaper.pdf). Its analysis is not an Aven benchmark.

[ERC-4337 specification](https://eips.ethereum.org/EIPS/eip-4337).

[CometBFT v0.38.12 consensus specification](https://github.com/cometbft/cometbft/blob/v0.38.12/spec/consensus/consensus.md).

[NIST post-quantum cryptography programme](https://csrc.nist.gov/projects/post-quantum-cryptography).

[CIRCL v1.6.1 ML-DSA-65 implementation](https://github.com/cloudflare/circl/blob/v1.6.1/sign/mldsa/mldsa65/dilithium.go).

[Aven prototype and reproduction instructions at commit 8fdb903](https://github.com/Osalumense/aven-research/tree/8fdb903/prototype).

[Companion app concept](../app-blueprint.html). Explanatory simulation only.

[Archived version 0.2](archive/whitepaper-v0.2.md). Version 0.1 introduced the concept. Version 0.2 added architecture and application flows. Version 0.3 replaces the short concept treatment with explicit application-state rules, worked traces, local security arguments, resource and economic models, integration assumptions, and an evaluation programme. Version 0.4 aligns the full paper with the founding currency objective. It revises the problem statement, contribution, success criteria, trust model, examples, migration lifecycle, monetary discussion, holder experience, evaluation, development gates, and conclusion. It retains the technical prototype rules and treats agent payments as an optional capability. No cited organization endorses Aven, and publication of this research draft does not announce a network or token launch.
