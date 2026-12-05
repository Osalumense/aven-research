# Aven

## Digital cash with evolving authorization and bounded agent payments

Technical research white paper · Version 0.3 · 5 December 2026

**Status:** experimental application protocol with a local Cosmos SDK implementation. No production network, token offering, independent security audit, or measured network-performance claim. Aven and AVEN are provisional names.

## Abstract

A payment account may need to remain usable longer than the signature algorithm that initially protects it. At the same time, an automated assistant needs enough authority to pay for services without acquiring unrestricted control of its owner's funds. These requirements interact: a credential update that preserves old delegated authority may leave an obsolete access path open, while an unrestricted recovery mechanism may replace key loss with a new avenue for account seizure.

Aven investigates an account-based payment state machine that separates stable account identity from replaceable ownership credentials and explicitly constrained agent permissions. The implemented experimental profile supports signed transfers, time-window budgets, recipient restrictions, fee sub-limits, revocation, and credential rotation with proof of the replacement key. Rotation increments an authorization version and revokes existing delegations. A Cosmos SDK keeper executes each operation in an isolated cache and writes accepted changes to SDK/IAVL state.

This paper specifies that profile, derives local invariants, examines spending exposure and revocation races, and describes a proposed Cosmos SDK and CometBFT network architecture. It also identifies the missing consensus, resource-pricing, recovery, economic, and operational decisions required before deployment. Post-quantum application signatures are evaluated as one component of the design, not as evidence that an entire network is quantum resistant. The central claim is a testable integration of authorization mechanisms; neither a new cryptographic primitive nor a new consensus algorithm is claimed.

## 1. Problem, scope, and contribution

### 1.1 The problem

Ownership is an enduring relationship represented by credentials that can be lost, stolen, or rendered unsafe. Binding account identity permanently to one signing key makes replacing that key an application-wide migration problem. A persistent account identifier allows the ownership record to change while balances and counterparties continue to refer to the same account. That convenience is useful only if the rules for changing authority are precise and resistant to abuse.

Automated payments create a second boundary. A model may misunderstand a task, consume malicious content, or be controlled through a compromised tool. Transaction signatures do not distinguish a useful purchase from a costly mistake. A payment system can nevertheless limit which destinations an agent may pay, how much it may spend, how long its permission lasts, and whether it can administer the account. Such restrictions bound financial authority even when the agent's judgement is unreliable.

Aven treats these as linked protocol questions. Updating an owner credential must address the authority of existing agents; delegating payments must not create an alternate ownership route. The design is independent of claims about a particular market decline or a predicted date for a cryptographic breakthrough.

### 1.2 Contribution and non-goals

The proposed contribution is a specified integration of persistent account identity, algorithm-labelled credentials, deterministic spending capabilities, and owner-authorized migration. Novelty is not established by combining these terms. Existing smart accounts and capability systems provide related mechanisms, and a meaningful prior-art comparison is part of the research programme.

The initial system is a native-unit payment ledger. It does not attempt to validate the truth of AI output, guarantee merchant delivery, provide a stable exchange rate, conceal transaction histories, or execute arbitrary smart contracts. It does not invent a signature scheme, replace consensus with AI judgement, or promise recovery after every possible key compromise. General-purpose execution, bridges, privacy extensions, and reserve-backed assets are outside the implemented profile.

### 1.3 Reading the specification

**Implemented** describes behaviour present in the pinned local prototype. **Proposed** describes an engineering direction that has not been integrated into a running network. **Open** identifies a decision or claim that requires further research. These labels prevent an application-level demonstration from being mistaken for a launch-ready blockchain.

Where this paper states that the experimental profile MUST accept or reject an operation, the statement is a conformance requirement for that profile. It is not a claim that a production standard has been completed. The code remains the evidence for implementation behaviour; discrepancies must be reported and resolved before a network specification is frozen.

## 2. Relationship to existing work

### 2.1 Bitcoin

Bitcoin's original paper makes double-spending prevention central, specifies a proof-of-work ordering mechanism, and analyzes an attacker catching up with the honest chain. Its lesson for Aven is to state the mechanism and assumptions behind each claimed guarantee. Aven does not reuse Bitcoin's UTXO ownership model or its proof-of-work security argument. It must separately establish account authorization and the security of its selected ordering system. [Bitcoin white paper](https://bitcoin.org/bitcoin.pdf)

### 2.2 Ethereum and smart accounts

Ethereum's founding paper describes programmable state transitions and applications. Aven deliberately begins with a smaller execution surface: transfers and a fixed set of account-administration operations. That choice trades application flexibility for a narrower authorization model to analyze. It is an engineering choice, not proof that restricted execution is always safer. [Ethereum white paper](https://ethereum.org/whitepaper/)

Account abstraction is important prior art. ERC-4337 describes smart-account validation through UserOperations, bundlers, and an EntryPoint. Aven must compare its capabilities against an implementation using that infrastructure, including verification cost, replay handling, deployment effort, and settlement dependencies. A separate chain is justified only if the resulting benefits outweigh operating an independent security system. [ERC-4337 specification](https://eips.ethereum.org/EIPS/eip-4337)

### 2.3 Solana and performance arguments

Solana's founding paper explains a verifiable ordering mechanism and analyzes architectural performance limits under stated conditions. Aven does not adopt Proof of History. Its corresponding obligation is to explain where bytes, signature verification, storage writes, and validator communication impose limits. Calculated bounds must be distinguished from measured performance. [Solana white paper](https://solana.com/solana-whitepaper.pdf)

### 2.4 What would distinguish Aven

The research question is whether coordinated account migration and explicitly bounded agent authority are materially easier to specify, enforce, and operate as native application rules. Evidence would include independently reproducible transitions, quantified delegation exposure, affordable cryptographic migration, and simpler recovery from operational errors. A custom token name or the presence of a post-quantum library is not evidence of such a contribution.

## 3. System model and trust boundaries

### 3.1 Participants

The owner controls the credential authorized to administer an account. An agent controls a separate credential whose authority is limited by an owner-created policy. A recipient account receives transfers. A wallet helps an owner inspect and authorize operations. An agent client translates an assistant's request into a signed payment. In the proposed network, validators order operations and execute the same state machine; non-validating nodes may relay or query that state.

A signature authenticates a credential's approval of bytes. It does not prove that the human understood those bytes or that an AI-generated purchase is sensible. Wallet review and secure signing environments are therefore part of the practical security boundary even though their interfaces are not consensus rules.

### 3.2 Architecture and current boundary

![Aven architecture: proposed owner and agent clients submit signed requests to a proposed Cosmos SDK application and CometBFT network. The implemented local keeper validates authorization and either updates SDK/IAVL state or rejects without changing keeper state.](../assets/architecture.svg)

**Implemented:** a local harness supplies a chain identifier, block time, account genesis, and signed operations directly to the keeper. The keeper uses SDK cached state and IAVL storage. There is no BaseApp transaction-routing module, public RPC, persistent node process, or running validator set.

**Proposed:** clients submit transactions through a standard SDK application; CometBFT establishes order; the application checks authorization at execution; committed state is exposed through queries and verifiable receipts. An indexer may improve search, but its results must not become an alternative source of ownership authority.

### 3.3 Adversary and assumptions

The adversary may control an agent, submit arbitrary transactions, observe public data, reorder requests when acting as a proposer, and attempt replay or resource exhaustion. It may compromise some signing devices, guardians, or validators. Separate scenarios consider a practical break of a signing algorithm and failure of the consensus fault threshold.

Local authorization arguments assume correctly implemented signature verification, uncompromised credentials relevant to the argument, deterministic execution, and valid contextual inputs. Network settlement additionally requires authenticated consensus, appropriate validator distribution, availability, and client verification. The local harness does not establish those network assumptions.

Block time is supplied by the execution context, not a local clock consulted inside the keeper. The proposed network must specify acceptable timestamps, monotonic progression, and clock-manipulation limits. A validator-controlled time jump can affect allowance resets and expiry even when payment signatures remain valid.

### 3.4 Objectives

The design targets integrity of balances, explicit ownership changes, confinement of delegated authority, bounded spending within policy windows, rejection of stale requests, and deterministic state updates. Availability, censorship resistance, price stability, and device security require additional mechanisms. This paper does not infer one objective from another: an unforgeable signature alone does not ensure inclusion or merchant performance.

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

Rotation requires both the current owner's valid signature and a valid replacement-key proof bound to the transaction. The new algorithm must be supported. An ML-DSA-65 owner cannot rotate back to Ed25519 in this profile; Ed25519-to-Ed25519, Ed25519-to-ML-DSA-65, and ML-DSA-65-to-ML-DSA-65 changes are supported.

Acceptance installs the new credential, increments version and sequence, charges the authorized fee, and marks every policy for that account revoked. The identifier and recipient relationships do not change. Previously signed transactions fail version checks; a freshly signed transaction using the old owner key fails signature verification.

A version increase alone would not deactivate an old agent. Because versions are public, that agent could otherwise sign a fresh request with the new version. Explicit policy invalidation closes that path. The current implementation scans all policies for the account, making rotation cost proportional to policy history. This is acceptable only in the bounded local experiment. A production design needs a policy-count bound or epoch-based invalidation with equivalent semantics.

## 7. Worked execution traces

### 7.1 End-to-end migration and payment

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

### 7.2 Exhaustion and period reset

A separate test uses B = 60, L = 30, Q = 3, and P = 60. Two payments of 29 with fee 1 consume 30 each. A subsequent one-unit payment is rejected even with zero fee. Once the supplied block time advances by 60 seconds, a payment of 20 with fee 1 succeeds and the new-window counters become spent = 21 and fees_spent = 1.

Unused capacity does not accumulate. A policy with little activity in one window has the same next-window ceiling as a policy that exhausted its budget. Window resets are evaluated when a payment executes; they do not require a separate periodic transaction.

### 7.3 Concurrent payment and revocation

Suppose an agent payment and an owner revocation both use sequence 8. If the payment executes first, it increments the account to 9 and the signed revocation becomes stale. The owner must refresh and sign another revocation. If revocation executes first, the policy becomes inactive and the agent request is invalid.

This mechanism prevents both operations from spending the same sequence but does not prioritize owner intervention. An adversarial agent with sufficient allowance can create contention. A future design must evaluate independent control counters, revocation priority, or a separately authorized emergency path. None should be represented as already implemented, and any change must preserve replay safety under adversarial ordering.

## 8. Cryptographic profile and migration

### 8.1 Algorithm roles

The prototype supports Ed25519 for a legacy migration scenario and ML-DSA-65 for post-quantum application-signature experiments. The latter uses CIRCL v1.6.1. Public credentials include an algorithm label, and verification checks the expected key length before invoking the implementation. Unsupported labels are rejected.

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

### 8.4 What migration cannot guarantee

If an attacker can already forge the active owner signature, it may authorize its own replacement key and supply a valid proof for that key. The proof establishes possession of the proposed key, not continuity with the legitimate person. Advance migration or a pre-existing independent recovery policy may help; neither permits guaranteed rescue after an arbitrary compromise.

An ML-DSA owner can currently authorize an Ed25519 agent. That delegated route remains dependent on the classical scheme, although its spending is restricted. Preventing owner-algorithm downgrade is therefore not equivalent to requiring every active authorization route to be post-quantum. A production profile must decide whether to forbid weaker delegated and recovery credentials.

Validator votes, light-client proofs, node identity, software updates, device firmware, and recovery signatures also need scrutiny. A successful ML-DSA payment in this harness is evidence only about that application-verification path.

## 9. Delegation exposure and security properties

### 9.1 Conditional local invariants

The following are informal arguments about the specified state machine, not machine-checked proofs or a proof of a deployed network. They assume correct implementation, valid contexts, safe arithmetic, and the credential assumptions identified in each statement.

**Conservation.** Let T be the initial sum of balances. With no issuance or withdrawal from the demonstrative fee pool, every accepted operation preserves:

```text
sum(account.balance for all accounts) + F = T
```

A transfer subtracts x + f from its sender, adds x to the recipient, and adds f to the pool. Administration subtracts only f and adds it to the pool. A rejected operation publishes no writes. Induction over accepted operations gives the stated equality. This argument would need revision if staking rewards, burns, reserve accounts, or failed-operation fees were introduced.

**Delegated confinement.** If the owner key is uncompromised and no other administrative path is added, possession of an agent key alone cannot create a delegation, revoke a policy, or rotate ownership. A non-empty policy_id is explicitly restricted to transfer. Omitting that identifier selects owner verification instead, which the agent cannot satisfy under the signature assumption.

**Replay exclusion.** Once an operation at sequence q is accepted, the next state expects q + 1. The same signed request cannot be accepted again in that state history. This does not claim exclusion across forks that intentionally share both domain and state.

**Post-rotation exclusion.** Old-version requests fail the version check. Fresh requests signed by the old owner fail against the replacement credential. Fresh old-agent requests fail because all existing policies were revoked. These conclusions assume the new credential is not compromised and the selected scheme remains secure.

### 9.2 Spending bound within one window

For one active policy, each accepted payment satisfies s + x + f <= B. Starting with s = 0, the total charged principal plus fees in that window cannot exceed B. The total fees also cannot exceed Q. Principal per operation cannot exceed L. These are accounting limits, not guarantees that B is affordable or that spending within B is beneficial.

Multiple policies have independent budgets and share the account balance. The maximum combined authorized exposure is not the largest individual budget. An owner should consider the sum of active allowances and any direct owner transactions. The prototype has no account-wide rolling exposure cap or reservation system.

### 9.3 Boundary bursts and lifetime exposure

Fixed windows are not rolling rate limits. An agent can spend nearly B immediately before a boundary and nearly B just after it, subject to balance, expiry, fee, and per-payment constraints. A short observation interval may therefore contain almost 2B of charges without violating either window's ceiling.

For a horizon [t0, t1) during which one policy is active, let W be the number of its fixed windows intersecting that horizon. With sufficient funds and no tighter constraint, B × W is an upper bound on that policy's charges. W is at most floor((t1 - t0) / P) + 2, a deliberately loose boundary-safe bound. Remainder of the current-window budget and account affordability can make actual exposure smaller. Other inflows may replenish the account, so the opening balance alone is not always a lifetime bound.

A future rolling-window, token-bucket, escrowed allowance, or lifetime-budget design could reduce specific exposures but would require different state and rules. The current policy has no lifetime cap beyond expiry, funds, and its per-window constraints.

### 9.4 Revocation latency and race exposure

The relevant revocation point is ordered execution, not UI intent. Before that point, the agent can attempt every still-valid payment its policy permits. Validator censorship, network outage, sequence contention, or an owner's unavailable signer can extend that period. A hard wall-clock loss bound cannot be claimed without assumptions about inclusion, clock accuracy, and the time needed to obtain owner authorization.

A wallet should display the remaining allowance, policy expiry, and pending revocation explicitly. It should not describe a submitted revocation as already effective. Reducing policy duration and allowance can reduce exposure but also increases administrative work and may interrupt legitimate automation.

### 9.5 Threat matrix

| Threat | Mechanism in scope | Residual risk or missing work |
| --- | --- | --- |
| Prompt injection or malicious agent | Recipient, amount, fee, and time restrictions. | Permitted spending can still be wasted or sent to a dishonest approved merchant. |
| Stolen agent key | Same confinement, expiry, and owner revocation. | No automatic detection; valid requests can race revocation. |
| Stolen owner key | None sufficient after unrestricted owner compromise. | The attacker can transfer, delegate, or rotate; secure devices and optional recovery need separate design. |
| Old-key replay | Network, version, sequence, and expiry binding. | Fork-domain reuse and client encoding mistakes remain concerns. |
| Signature algorithm failure | Planned credential migration. | A sudden break may precede successful migration; consensus may use other vulnerable credentials. |
| Malicious time or ordering | Proposed consensus and timestamp rules. | The harness does not establish those guarantees. |
| Denial of service | Local bounded numeric fields and recipient count. | No complete gas, transaction-size, policy-history, or verification-work limits. |
| Guardian collusion | Recovery not implemented. | A future guardian design creates an explicit seizure authority. |
| Malicious indexer or RPC | Proposed independently verifiable receipts. | No proof-serving client path currently exists. |

## 10. Consensus and network integration

### 10.1 Proposed foundation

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

AVEN is proposed for transaction fees and validator stake in an independently operated network. It would have a market-determined price and no promised reserve backing, redemption peg, yield, or appreciation. The native-asset argument is operational: a network needs a method to allocate execution resources and, under proof of stake, establish economic consequences for validator misconduct.

That argument is incomplete until compared with paying for these functions on an existing network. If equivalent account behaviour is inexpensive and reliable elsewhere, launching a separate asset may add cost without adding useful capability. Public demand for a token does not establish demand for its payment functions.

### 12.2 Supply-policy alternatives

| Policy | Potential benefit | Main unresolved cost |
| --- | --- | --- |
| Fixed issuance ceiling | Predictable maximum dilution. | Fees or reserves must fund long-term security when issuance ends. |
| Continuing issuance | Ongoing nominal reward source. | Holder dilution and uncertain real security value. |
| Treasury-funded bootstrap | Explicit early funding budget. | Finite runway and authority over treasury spending. |

No numerical supply, allocation percentage, or reward schedule is adopted in this draft. The local M bound is not a tokenomics decision. A complete launch specification must disclose genesis allocation, vesting, governance influence, treasury control, issuance transitions, and conditions under which monetary rules may change.

### 12.3 Security-budget model

Let R_f be fees paid per period, R_i newly issued units allocated to validators, and R_t any treasury subsidy. Gross validator compensation is R_f + R_i + R_t. At exchange value p, its purchasing-power value is p times that total. Validator costs include compute, storage, networking, secure signing, monitoring, and operational risk.

```text
gross_reward_units = R_f + R_i + R_t
net_operating_value = p * gross_reward_units - operating_costs
```

Positive operating value can help participation but does not prove security. Operators may concentrate under common control, accept bribes, or have correlated failures. Issuance increases a nominal budget while diluting holders; price declines can reduce real compensation and the market value of stake simultaneously. The prototype's collected-fee pool does not implement any of these reward flows.

Attack cost cannot simply be declared equal to market capitalization or total stake value. Relevant factors include obtainable voting power, liquidity, borrowing, key compromise, validator collusion, recoverable slashable amounts, and external profit opportunities. Safety failure and censorship also have different thresholds and consequences. A launch decision requires scenario analysis rather than a single headline ratio.

### 12.4 Payment usability and volatility

A native-unit allowance limits units spent, not fiat purchasing power. A 100-AVEN policy can represent a very different economic exposure after a price change. Fiat-denominated restrictions would introduce price feeds, freshness requirements, manipulation risks, and conversion rules; these are not part of the current profile.

The initial product should make this distinction visible rather than displaying a fiat ceiling it cannot enforce. A future stable-value asset would retain separate issuer, custody, redemption, and external-chain risks. Accepting it does not automatically transfer its economic guarantees to AVEN.

## 13. Recovery and emergency operations

### 13.1 Credential loss versus compromise

Loss means the owner cannot sign; compromise means an attacker can sign. These require different responses. Adding a guardian route can help with loss while creating an alternate seizure route. A device replacement workflow that assumes the current key is available is rotation, not recovery after complete key loss.

No guardian recovery is implemented. Its proposed design should use a pre-authorized policy rather than an administrator deciding ownership after the fact. Guardian keys, thresholds, challenge periods, and restrictions must be visible to the owner before they become effective.

### 13.2 Candidate recovery state machine

A candidate for analysis is: normal, recovery-requested, challenge-period, and replacement-activated. Guardians meeting the stored threshold would request installation of a specified credential with new-key proof. A delay would allow inspection and a defined challenge action. Activation would change the authorization version and invalidate agents, with a precise rule for transactions during the delay.

Several choices remain open. If the current owner can always cancel, a thief with that key may block recovery indefinitely. If guardians can override the owner, colluding guardians may seize an uncompromised account. Freezing outgoing payments reduces immediate theft but enables denial of service through malicious recovery initiation. The threshold alone does not resolve these conflicts.

Recovery credentials need independent security assumptions and migration procedures. A post-quantum owner with a vulnerable guardian route is still exposed through that route. Recovery should not be advertised as risk-free insurance or enabled without explicit consent.

### 13.3 Emergency algorithm failure

A response plan should identify affected credentials, relevant transaction domains, exposure of validator and client infrastructure, available replacement schemes, and whether honest owners still have an independent means of authorization. It should document what operators may suspend, who can propose a software change, and how the resulting state is verified.

The experimental profile contains no administrator freeze or rescue key. Adding emergency powers would change the trust model and require a new specification. If an algorithm has already failed, a migration signed only by that algorithm cannot reliably distinguish owner and attacker. Dormant balances must not be silently reassigned under an asserted security emergency.

## 14. Governance and protocol upgrades

### 14.1 Separate technical and economic authority

An account's ownership rules, a validator's consensus rules, and the community's software-adoption process are distinct. A governance vote should not be described as owner authorization. An algorithm registry update may alter which spending routes remain valid, so its effects on existing accounts must be analyzed explicitly.

The proposed upgrade process requires a public specification, compatibility analysis, implementation review, test-network exercise, activation conditions, and an incident plan. Whether activation is coordinated by stake voting, operator agreement, or another mechanism remains open. Any mechanism has capture and availability risks.

### 14.2 Upgrade correctness

For an agreed migration height h, the transition should define how every pre-upgrade record becomes a post-upgrade record, including balances, versions, sequences, active policies, revoked identifiers, and pending operations. Operators must independently reproduce the resulting state root on an agreed input snapshot. Replaying a signed request across the upgrade must not unexpectedly enlarge its authority.

Changes to signing bytes, budget semantics, period alignment, or failure fees are protocol changes. They cannot be treated merely as a wallet release. A new interpretation must use an explicit version or activation boundary, and clients need a way to discover the applicable rules before signing.

### 14.3 Dormant accounts and dissent

Algorithm retirement creates a real conflict: continued acceptance may expose old balances, while suspension may make unresponsive owners unable to spend. Migration windows and advance notice reduce operational risk but do not eliminate that trade-off. This draft adopts no confiscation or redistribution policy for dormant accounts.

A sufficiently coordinated community can fork the software, and users may disagree about which history or rules to recognize. The paper cannot promise to remove that social choice. Its obligation is to make the specified powers and consequences inspectable rather than obscure them behind the word decentralized.

## 15. Wallet, agent integration, and receipts

### 15.1 Proposed application views

The Wallet view shows account identity, balance, and payment review. AI agents shows active policies, recipients, allowance periods, expenditure, expiry, and revocation status. Security shows current owner credentials, pending changes, and the consequences of rotation. Activity distinguishes committed payments from locally rejected attempts and pending requests.

[Explore the companion app concept](../app-blueprint.html). It is an explanatory browser simulation, not a connected wallet. It does not generate signatures or communicate with the Go keeper. Its fixed budget window has no live timer. Interface appearance is not a normative protocol component.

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
| Multi-validator network | Finality latency, useful throughput, propagation and vote traffic. | Does the integrated system meet a stated workload? |
| Fault injection | Partitions, unavailable validators, clock limits, corrupt inputs, restarts. | Which guarantees hold and how does recovery proceed? |
| Algorithm migration | Mixed clients, account updates, validators, proofs, stalled users. | Is the complete transition operationally credible? |
| Security review | Protocol findings, code findings, remediation evidence. | Are claimed boundaries independently supported? |

No TPS, mobile-signing latency, recovery success rate, or attack-resistance measurement is supplied by this draft. The byte counts in Section 8 are exact representation arithmetic; capacity expressions in Section 11 are models. Keeping those categories distinct prevents a proposed benchmark from being presented as a result.

## 18. Development gates and unresolved decisions

### 18.1 Gates

The first gate is a precise application specification with deterministic wire encoding, machine-readable positive and negative vectors, and independently reviewed state transitions. The second is a BaseApp application with persistence, query and receipt support, bounded resource accounting, and a connected local wallet. The third is a multi-validator test network with documented fault thresholds, clocks, key management, and restart procedures.

The fourth gate is a full migration exercise covering accounts, agents, validators, and client proofs. The fifth is independent security and economic review, including distribution and low-demand security funding. A mainnet proposal should follow these results and identify any remaining deviations; a calendar date is not a substitute for passing a gate.

### 18.2 Decision register

| Decision | Current position | Evidence needed |
| --- | --- | --- |
| Independent chain versus existing platform | Cosmos-based research harness; no mainnet commitment. | Comparable implementation and operating-cost analysis. |
| Account registration | Genesis only. | Public identifier, fee, anti-spam, and collision specification. |
| Wire format and transaction identifier | Experimental Go JSON. | Portable encoding, size bounds, and cross-client vectors. |
| Replay architecture | One shared account sequence. | Analysis of owner intervention and multi-agent contention. |
| Policy invalidation | Scan and revoke all policies on rotation. | Bounded-history or epoch design with equivalent safety. |
| Production signature suite | ML-DSA-65 experiment; legacy Ed25519 supported. | Device benchmarks, implementation review, alternate-scheme strategy. |
| Validator cryptography | Not integrated. | Compatible consensus, evidence, and client-proof implementation. |
| Recovery | No implemented route. | Explicit authority, cancellation, delay, and conflict analysis. |
| Monetary rules | No adopted supply or reward schedule. | Public economics, allocations, vesting, and stress analysis. |
| Governance and dormant balances | No implemented activation or confiscation power. | Clearly bounded authority and migration procedures. |

The presence of unresolved entries is not a claim that the design is launch-ready. Each entry identifies work that cannot be replaced by a longer narrative. The next revision should close decisions with artifacts, measurements, and independent review rather than silently turning proposals into asserted facts.

## 19. Conclusion

Aven's implemented experiment separates account identity from signing credentials and confines agent payments through explicit state-machine rules. It provides concrete mechanisms for owner rotation, new-key proof, delegation budgets, revocation, and replay checks. Local tests support those limited claims, while the specification exposes boundary bursts, sequence contention, compromised-owner limits, and unbounded policy-history work.

The wider currency proposal remains conditional on network integration, sound validator economics, safe cryptographic operations across all trust paths, and evidence that an independent chain adds value. Aven should advance by making those conditions testable. This paper is an invitation to challenge a specified design, not a claim that a complete new monetary system has already been secured.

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

[Archived version 0.2](archive/whitepaper-v0.2.md). Version 0.1 introduced the concept. Version 0.2 added architecture and application flows. Version 0.3 replaces the short concept treatment with explicit application-state rules, worked traces, local security arguments, resource and economic models, integration assumptions, and an evaluation programme. No cited organization endorses Aven, and this revision does not announce a network or token launch.
