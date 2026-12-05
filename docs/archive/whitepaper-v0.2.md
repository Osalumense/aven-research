# Aven

## Digital cash with evolving security and controlled agent payments

Preliminary white paper · Version 0.2 · 5 December 2026

**Research proposal. No live network, token offering, audited implementation, or established performance claims.**

## Abstract

Aven proposes a digital payment protocol that separates persistent account identity from replaceable authorization credentials. Accounts support restricted delegation to automated agents and planned migration between cryptographic schemes. This preliminary paper specifies a research direction, not a deployed system. Consensus, economics, and cryptographic parameters require further analysis.

## Problem and contribution

Assets can outlive their signing algorithms. AI assistants introduce demand for automated payments, but unrestricted wallet access creates avoidable exposure. Aven investigates durable accounts, enforceable spending permissions, and explicit migration procedures. Novelty is not yet established; comparison with existing account-abstraction systems and post-quantum projects is required.

## Design principles

Owners control ownership credentials. Delegated spending does not confer ownership. Validators enforce deterministic rules. Cryptographic assumptions must be explicit and replaceable. Recovery remains optional and introduces disclosed trust. AI models do not decide consensus, validity, or monetary issuance.

## Architecture and accounts

The proposed system comprises an account registry, authorization engine, settlement network, and wallets. Each account records a persistent identifier, owner credentials, authorization version, balances, transaction counters, delegations, optional recovery, and pending changes. Transactions commit to a network identifier, account, operation, authorization version, counter, expiry, and fee bounds. Initial functionality is limited to payments and account administration; general-purpose contracts are deferred.

## Architecture blueprint

The proposed client layer contains an owner wallet and a separate agent client. The wallet lets an owner inspect balances, authorize or revoke agents, and request credential changes. An agent client constructs payments within an existing permission. Private signing material stays in the corresponding signing environment and is not submitted to validators. Secure key storage and wallet integration are not implemented yet.

The proposed network layer comprises a Cosmos SDK application with transaction routing and a CometBFT validator network. Validators would order transactions and execute the same deterministic authorization rules. A signature authenticates a request; it does not by itself establish network acceptance or finality. The Aven keeper applies the rules to account and policy state, with SDK/IAVL storage recording accepted changes.

![Aven architecture: proposed owner wallet and agent client submit signed requests to a proposed Cosmos SDK application and CometBFT network. The locally implemented keeper checks authorization and either commits an SDK/IAVL state update or rejects without changing state.](../../assets/architecture.svg)

The diagram distinguishes implemented local components from proposed integrations. In the current prototype, a local harness supplies transactions and block context directly to the keeper. There is no network submission, public query API, or validator finality. ML-DSA-65 application signatures do not establish post-quantum consensus security.

## Application interfaces

The proposed wallet has four primary views: Wallet for account balances and payment review; AI agents for authorizing, inspecting, and revoking permissions; Security for credential rotation and its effects; and Activity for accepted transactions, rejected attempts, and receipts. These are product interfaces to protocol operations, not additional consensus rules.

[Explore the companion app concept](../../app-blueprint.html). The interactive concept is a separate, local browser simulation. It does not sign transactions, connect to the Go prototype, or submit to a blockchain. Its fixed budget window has no live expiry timer. Screen layout and visual styling are illustrative and are not normative parts of this protocol proposal.

A networked wallet must distinguish locally prepared, submitted, rejected, and finalized operations. Rejected attempts may appear in a local activity history without becoming ledger records. Revocation and credential changes must remain visibly pending until their network result is known. A wallet must not describe a locally validated payment as finalized.

## Payment execution flow

1. The owner constructs and signs a delegation naming the agent credential, approved recipients, budget period, spending ceiling, per-payment ceiling, fee allowance, and expiry.
2. After delegation is accepted, an agent constructs a payment containing the network, account, authorization version, sequence, expiry, recipient, amount, fee, and policy identifier. It signs using its own credential rather than the owner's key.
3. In the proposed network, transactions are submitted to application routing and ordered through consensus. The keeper checks the signature, policy, account state, replay protections, expiry, recipient, and available funds against the state at execution.
4. A valid payment atomically updates the sender, recipient, expenditure counters, fee pool, and sequence. A rejected payment leaves those keeper records unchanged in the prototype.
5. A future query and receipt layer exposes the outcome to the wallet and agent. Submission alone is not settlement. Delivery of goods or services is outside the payment protocol's guarantee.

The prototype implements the authorization and state-update portions of this flow through direct local calls. It uses a shared account sequence, so concurrent requests using the same sequence cannot both succeed; clients will need coordination and retry rules. Its budget includes payment amounts plus fees, and its separate fee sub-limit resets in the same creation-aligned window. The fee pool is demonstrative and does not compensate validators. Production mempool, gas, and failed-transaction fee behaviour remain to be specified.

## Ownership credential update flow

1. The owner generates replacement credentials in a trusted signing environment.
2. The current credential authorizes a rotation transaction; the replacement credential supplies a domain-separated proof of possession bound to that transaction.
3. The keeper validates both authorizations and the current network, version, sequence, and expiry. The account identifier and balance remain unchanged apart from any authorized fee.
4. On acceptance, the keeper replaces the credential, increments the authorization version and sequence, and revokes every existing agent policy. The owner must explicitly grant any future agent permission again.

The prototype permits Ed25519-to-ML-DSA-65 migration and same-scheme rotation; it prohibits an ML-DSA-65 owner from returning to Ed25519. This narrow rule is an experimental downgrade safeguard, not a complete future algorithm-selection policy. An attacker who can already forge the current owner's authorization may also attempt rotation. Proof of a replacement key does not establish that its holder is the legitimate owner.

## Cryptographic foundation

Evaluate NIST-standardized ML-DSA and SLH-DSA using maintained implementations. The local prototype uses Ed25519 to represent legacy authorization and CIRCL ML-DSA-65 for post-quantum application-signature experiments. No production algorithm suite or parameter policy is selected yet. Measure signature size, verification throughput, mobile performance, hardware support, and side-channel exposure. Protect validator credentials, recovery, software updates, and communications as well as wallets. Where signatures are combined, specify whether all or a threshold are required; accepting either algorithm can leave the weaker path exploitable. Post-quantum resistance is an assumption supported by analysis, not permanent immunity.

## Credential migration

Routine rotation replaces keys; algorithm migration changes signature schemes. Updates must prove control of new credentials and satisfy current authorization rules. Planned retirement requires public rationale, compatible software, an adoption period, restrictions on new use, and an announced policy for remaining accounts. Updates must prevent downgrade and replay attacks. A practical break can let an attacker forge migration instructions; migration after compromise cannot guarantee rescue. No automatic reassignment of dormant balances is proposed. Suspension of spending from unmigrated accounts remains unresolved.

## Delegated agent payments

A delegation identifies an agent credential, asset, spending cap, fixed budget period, per-payment limit, recipient list, expiry, and fee allowance. Validators atomically update expenditure counters, including under concurrent submissions. Agents cannot replace owners, appoint guardians, or expand their own permissions. Revocation applies after finalization and does not reverse finalized payments. Recipient restrictions do not establish merchant honesty, useful purchases, or delivery. The initial prototype uses native-asset budgets; fiat-denominated limits require additional price-feed assumptions and are deferred.

## Illustrative payment

An owner permits an assistant to pay three computing providers, with a 100 AVEN daily ceiling, a 10 AVEN payment ceiling, an explicit fee allowance, and seven-day expiry. Out-of-policy transactions fail deterministic validation. These are illustrative units, not a price forecast. Prompt injection may still cause malicious payments within the permitted allowance.

## Consensus and settlement

The proposed direction is an established proof-of-stake protocol with Byzantine fault-tolerant finality, adapted only after evaluating post-quantum validator signatures. Cosmos SDK with CometBFT is the proposed research foundation. The current harness pins SDK v0.50.14 for reproducibility; this is not a production dependency recommendation. A supported release baseline, complete consensus configuration, and validator cryptography remain to be selected and evaluated. A final specification must define validator admission, adversarial thresholds, finality, penalties, exit, partitions, long-range attacks, and credential changes. No throughput or finality performance is claimed.

## Asset and monetary policy

AVEN is a provisional name for an independent native asset with a market-determined price. Proposed uses are fees and validator stake. It has no promised peg, reserve backing, yield, or appreciation. Supply, issuance, allocation, vesting, rewards, and treasury rules are undecided. Publish economic analysis covering low demand, concentrated stake, price collapse, attack costs, and sustainable security funding before launch. A new token must be justified against deployment on an existing network.

## Recovery

Optional guardian recovery could use a threshold, public initiation, and waiting period. Specify challenge rights, spending restrictions, guardian replacement, and conflicts with owner credentials before implementation. Guardians capable of recovery may collude to seize control. There is no proposed company master recovery key.

## Governance

Use public proposals, technical review, test deployments, announced activation rules, and operator review periods. Emergency authority, if adopted, must have defined scope and expiry. This draft grants no administrator power to replace an owner. A coordinated community can still adopt a contentious fork; governance cannot remove that social possibility.

## Security and limitations

Analyze stolen agent credentials, compromised owners, guardian collusion, malicious validators, algorithm failure, spam, replay, and software compromise. Delegation limits bound exposure rather than preventing all fraud. Consensus guarantees depend on stated thresholds. Require independent audits, fuzzing, adversarial tests, and reproducible benchmarks. Audit completion alone would not establish immunity.

## Privacy and interoperability

The initial ledger is transparent and does not claim anonymity. Published histories may reveal relationships and spending patterns. Minimize unnecessary metadata. Defer privacy extensions, bridges, and wrapped assets pending separate threat analyses. External assets retain their own custody and consensus risks.

## Implementation status and evidence

A local, in-process Cosmos SDK keeper prototype now exists. [Inspect the prototype implementation and its limitations](https://github.com/Osalumense/aven-research/tree/8fdb903/prototype). Accounts are provisioned at genesis and state is in memory; restarting the demo resets it. Transaction signing currently uses an experimental fixed Go-struct JSON representation, not a specified cross-language network encoding.

Implemented capabilities include signed transfers; agent recipient, spending, fee, and expiry checks; replay protection; owner revocation; credential rotation with new-key proof; automatic delegation revocation on rotation; isolated SDK state updates; and IAVL commits. The demo uses a 100-uaven allowance per 60-second window, a 30-uaven payment ceiling, a 5-uaven fee allowance per window, and a 10-minute permission expiry. These test settings are distinct from the earlier illustrative daily-allowance example and do not define mainnet parameters or AVEN denomination precision.

The local test suite and demo passed on macOS. GitHub Actions also passed the race-enabled Go tests and demo on Linux. Tests cover signature tampering, network and sequence mismatches, policy limits, expiry, revocation, old credentials, downgrade rejection, failed-operation state isolation, balance conservation, and matching state roots for identical execution across two stores. These checks are implementation evidence, not independent review or a proof of consensus security.

Not implemented: a BaseApp application with standard messages and routing, a running CometBFT network, public APIs, a connected wallet, persistent node operation, production gas accounting, staking, recovery, governance activation, or validator-key migration. The interactive app concept is not evidence that these integrations exist. No claim is made that the full system is post-quantum secure.

## Research milestones

First publish precise state transitions, a threat model, prior-art comparison, and consensus selection. The existing prototype demonstrates local transfers, credential rotation, policy enforcement, and revocation. Next specify standard messages and queries, register the keeper in a BaseApp application, add persistent storage and resource accounting, and connect an interactive test wallet. Recovery requires separate design and testing. Next run an adversarial test network with independent operators and migration exercises. Obtain independent review and resolve findings. Complete economic and operational specifications before any launch decision. Dates depend on evidence, not a promotional calendar.

## Open questions

Does Aven require a new blockchain? Which signatures offer acceptable security and usability? How expensive are post-quantum validator messages? How should unmigrated accounts be treated? How do compromised owners interact with recovery? Can a native asset fund security sustainably? What practical adoption exists beyond speculation?

## Prior work and references

Bitcoin: https://bitcoin.org/bitcoin.pdf
Ethereum: https://ethereum.org/whitepaper/
Solana: https://solana.com/solana-whitepaper.pdf
NIST post-quantum programme: https://www.nist.gov/pqc
PQC educational guide: https://pqc101.com/
These sources inform the proposal; they do not endorse Aven. A broader prior-art review remains required.

## Conclusion

Aven investigates digital cash with explicit security migration and constrained agent authority. The local prototype provides an initial testable implementation. The next deliverables are a precise network specification, a runnable node and wallet integration, and independent review of the authorization design. The name and ticker are provisional and have not undergone trademark or collision clearance.

## Revision note

Version 0.2 adds the architecture diagram, application interfaces, payment and ownership-update flows, and implementation evidence. The companion screen concept is explanatory; the account and authorization rules remain the technical subject of the paper. Neither this revision nor its prototype constitutes a launched network or token offering.
