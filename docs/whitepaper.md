# Aven

## Digital cash with evolving security and controlled agent payments

Preliminary white paper · Version 0.1 · 5 December 2026

**Research proposal. No live network, token offering, audited implementation, or established performance claims.**

## Abstract

Aven proposes a digital payment protocol that separates persistent account identity from replaceable authorization credentials. Accounts support restricted delegation to automated agents and planned migration between cryptographic schemes. This preliminary paper specifies a research direction, not a deployed system. Consensus, economics, and cryptographic parameters require further analysis.

## Problem and contribution

Assets can outlive their signing algorithms. AI assistants introduce demand for automated payments, but unrestricted wallet access creates avoidable exposure. Aven investigates durable accounts, enforceable spending permissions, and explicit migration procedures. Novelty is not yet established; comparison with existing account-abstraction systems and post-quantum projects is required.

## Design principles

Owners control ownership credentials. Delegated spending does not confer ownership. Validators enforce deterministic rules. Cryptographic assumptions must be explicit and replaceable. Recovery remains optional and introduces disclosed trust. AI models do not decide consensus, validity, or monetary issuance.

## Architecture and accounts

The proposed system comprises an account registry, authorization engine, settlement network, and wallets. Each account records a persistent identifier, owner credentials, authorization version, balances, transaction counters, delegations, optional recovery, and pending changes. Transactions commit to a network identifier, account, operation, authorization version, counter, expiry, and fee bounds. Initial functionality is limited to payments and account administration; general-purpose contracts are deferred.

## Cryptographic foundation

Evaluate NIST-standardized ML-DSA and SLH-DSA using maintained implementations. No algorithm or parameter set is selected yet. Measure signature size, verification throughput, mobile performance, hardware support, and side-channel exposure. Protect validator credentials, recovery, software updates, and communications as well as wallets. Where signatures are combined, specify whether all or a threshold are required; accepting either algorithm can leave the weaker path exploitable. Post-quantum resistance is an assumption supported by analysis, not permanent immunity.

## Credential migration

Routine rotation replaces keys; algorithm migration changes signature schemes. Updates must prove control of new credentials and satisfy current authorization rules. Planned retirement requires public rationale, compatible software, an adoption period, restrictions on new use, and an announced policy for remaining accounts. Updates must prevent downgrade and replay attacks. A practical break can let an attacker forge migration instructions; migration after compromise cannot guarantee rescue. No automatic reassignment of dormant balances is proposed. Suspension of spending from unmigrated accounts remains unresolved.

## Delegated agent payments

A delegation identifies an agent credential, asset, spending cap, fixed budget period, per-payment limit, recipient list, expiry, and fee allowance. Validators atomically update expenditure counters, including under concurrent submissions. Agents cannot replace owners, appoint guardians, or expand their own permissions. Revocation applies after finalization and does not reverse finalized payments. Recipient restrictions do not establish merchant honesty, useful purchases, or delivery. The initial prototype uses native-asset budgets; fiat-denominated limits require additional price-feed assumptions and are deferred.

## Illustrative payment

An owner permits an assistant to pay three computing providers, with a 100 AVEN daily ceiling, a 10 AVEN payment ceiling, an explicit fee allowance, and seven-day expiry. Out-of-policy transactions fail deterministic validation. These are illustrative units, not a price forecast. Prompt injection may still cause malicious payments within the permitted allowance.

## Consensus and settlement

The proposed direction is an established proof-of-stake protocol with Byzantine fault-tolerant finality, adapted only after evaluating post-quantum validator signatures. The consensus protocol is not selected. A final specification must define validator admission, adversarial thresholds, finality, penalties, exit, partitions, long-range attacks, and credential changes. No throughput or finality performance is claimed.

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

## Research milestones

First publish precise state transitions, a threat model, prior-art comparison, and consensus selection. Then demonstrate transfers, credential rotation, policy enforcement, revocation, and recovery locally. Next run an adversarial test network with independent operators and migration exercises. Obtain independent review and resolve findings. Complete economic and operational specifications before any launch decision. Dates depend on evidence, not a promotional calendar.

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

Aven investigates digital cash with explicit security migration and constrained agent authority. The next deliverable is a working specification and prototype that independent reviewers can challenge. The name and ticker are provisional and have not undergone trademark or collision clearance.

