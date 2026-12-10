# letstrust.net — Architecture

> **Status: NORMATIVE** · Scope: the whole network
> Conflicts with this document are defects. Fix them here first.
> Markers used in every page of this folder: **[new]** marks design introduced with this architecture rather than carried from the network's earlier pages; **[confirm]** marks a fact about an external system (a protocol, a routing practice, a payment rule) that must be confirmed against its primary source before the row that relies on it is built.

---

letstrust.net is the free tier of LetsTrust: a peer-to-peer network of
attested hosting providers, services and consumers, built on
go-trusted-platform. Providers publish what their nodes are, as proven by
hardware evidence; consumers find services by what is proven about them and
run workloads on them without trusting the provider, the network operator or
each other. The network also carries its own governance: which hardware roots
it trusts, which roles nodes hold and which work is funded are decided by
signed votes that anyone can recount.

## 1. Rules that bind the design

1. **Above the platform.** The network is its own project above
   go-trusted-platform and reaches the stack only through the platform SDK's
   named re-export set. Nothing network-specific is built in any lower
   project; a generic feature the network needs is a row in its owning
   project, worded for every deployment ([contract.md](contract.md)).
2. **No token, coin or ledger of value.** The network carries no currency,
   token, blockchain ledger, stake or reward. Money for funded features moves
   only through a third-party payment service outside the network
   ([funded-features.md](funded-features.md)); the network records signed
   evidence, never balances.
3. **Nothing a node says about itself is trusted.** Attested facts come from
   hardware evidence appraised by a Verifier; statements are shown as
   statements; scores, tallies and lists are computed from signed, logged
   evidence.
4. **Anyone can verify.** Every trust decision (an admission, a trust root, a
   role, a score, a vote outcome, a delisting) is a deterministic function of
   the transparency log at a checkpoint, with a published command that
   recomputes it.
5. **Post-quantum by policy.** Every signature uses a suite on the governed
   suite list; the default is hybrid (a classical and an ML-DSA signature);
   transport key exchange is hybrid with ML-KEM. A classical-only suite exists
   only by an explicit governed decision, shown in the manifest.
6. **Fail closed.** A check that cannot complete refuses: no fallback to a
   weaker check, no default trust. The only exception is stated where it
   applies (a site keeps announcing on its last passing verdict for a governed
   grace window, [ingress.md](ingress.md) §3).
7. **Standards first.** COSE, C2SP signed notes and checkpoints, RATS and EAT,
   QUIC, ACME; a draft is adopted at one pinned revision.
8. **Public hygiene.** No address, prefix, AS number or internal host name is
   written in this repository; examples use documentation ranges.

## 2. Actors

| Actor | What it is | Identity |
|---|---|---|
| Consumer | A tenant that finds and uses services and offerings | A tenant account with a hardware-authenticator administrator |
| Provider (operator) | An account that runs admitted nodes and lists services | An operator account; each node it admits |
| Node | A machine admitted on a hardware root of trust used once per network | Its admission certificate from the network CA |
| Verifier | A party that appraises evidence and signs results; admitted Verifiers countersign listings | An admitted Verifier identity ([roles.md](roles.md)) |
| Voter | An identity eligible for a ballot under the ballot's electorate rule | The identity the rule names ([voting.md](voting.md)) |
| Developer | An account that claims and delivers funded work | A developer account ([funded-features.md](funded-features.md)) |
| Maintainer set | The accounts that accept work for one registered project | Named in the project's registration record |
| Security council | A small seat role that may only quarantine trust, never add it | Seat holders elected by ballot ([trust-roots.md](trust-roots.md) §5) |
| letstrust.net | The founding operator: seeds the network, runs the first sites, log nodes and Verifiers | The genesis key set |

## 3. The node

A network node is a go-trusted-platform node that runs the **network agent**
**[new]**: this repository's code, packaged as a platform plugin unit in the
system tenant and started by the platform's node agent like any other unit.
The agent holds the node's network roles (directory, gateway, prober, score
publisher, workload host; [roles.md](roles.md)) and speaks the network
protocols over QUIC with hybrid post-quantum key exchange.

```
┌───────────────────────── node (confidential VM or TPM host) ─────────────────────────┐
│  network agent (this repository, plugin unit, system tenant)                         │
│    directory · gateway logic · probes · score recompute · ballots · publication      │
│    signed-object codec · admission client · trust-root sync · DDoS limits            │
│                    │ platform SDK (named re-export set) only                          │
│  go-trusted-platform: node agent · attestation (Attester) · manifest service ·       │
│    gatewayd (anycast origination, QUIC listeners) · placement · console/API/CLI      │
│                    │                                                                 │
│  go-quicbaas · go-xkms (CA, ACME, Verifier, trust-root store, transparency log) ·    │
│  go-qrdb (verifiable log, rate limits, tenant stores) · go-quicraft · go-enclave     │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

The agent keeps no database of its own. Its durable state (records it holds,
ballots it has seen, its quotas) lives in the deployment's go-qrdb through the
SDK; everything it holds can be rebuilt from the directory and the log.

## 4. The shared structures

| Structure | What it holds | Built on | Page |
|---|---|---|---|
| Transparency log | Every effect: admissions, capability-record digests, trust-root changes, ballots, votes, outcomes, score snapshots, probe batches, usage summaries, delistings, pledges, acceptances | The stack's transparency log (go-xkms, over go-qrdb's verifiable log), deployed for the network; entries of kind `external` with schemas published here; checkpoints co-signed | [signed-objects.md](signed-objects.md) §6 |
| Directory | Signed, expiring records found by key: node, service, resource, capability, manifest head, plugin listing, site list | A Kademlia overlay run by directory-role nodes, in this repository | [directory.md](directory.md) |
| Governed lists | Measurements, qualifying hardware, suites, limits, roles and seats, trust roots, rule sets | A fold of the log's outcome entries at a checkpoint | [voting.md](voting.md) §7 |
| Search index | Derived from directory records; rebuilt at any time | This repository | [search.md](search.md) |

One network has one log, one directory and one set of governed lists, all
bound to its network ID (the hash of its genesis document). A second network
(a test network) has its own genesis, its own ID and disjoint trust roots
([trust-roots.md](trust-roots.md) §8).

## 5. The flows

| Flow | Steps | Page |
|---|---|---|
| Genesis | letstrust.net publishes the genesis document: network name, genesis key set, seeded trust roots, first governed lists, the security council | [trust-roots.md](trust-roots.md) §2 |
| Admission | Operator account → node boots a governed image → `admission-request` with evidence by ACME `device-attest-01` → Verifier appraisal against the trust-root set and governed lists → hardware-root uniqueness check → admission certificate → logged; counts under the next co-signed checkpoint | [admission.md](admission.md) |
| Describe | Every affirming appraisal → capability record signed by the Verifier → directory; manifest head countersigned by an admitted Verifier of another operator → directory | [claims.md](claims.md) |
| Find | A consumer filters by proven attributes; results are the signed records; ranking by attested match, then reputation | [search.md](search.md) |
| Use | The consumer's own Verifier appraises the node; key release bound to that appraisal; units placed only on workload-host nodes; usage records signed by both sides | [roles.md](roles.md), [modes.md](modes.md) |
| Score | Probes, verdicts, usage summaries, disputes and tenure are logged; score publishers compute the snapshot each epoch; anyone recomputes | [reputation.md](reputation.md) |
| Decide | A ballot is proposed and sponsored, opened, voted with signed votes, tallied by anyone, and its effect applied at the checkpoint that carries the outcome | [voting.md](voting.md) |
| Fund | A proposal is pledged to, ordered by pledges, claimed, delivered, accepted, and paid through the payment service | [funded-features.md](funded-features.md) |
| Enter | Anycast first contact with address validation and limits, then a signed referral to a site address | [ingress.md](ingress.md), [ddos-protection.md](ddos-protection.md) |

## 6. Trust boundaries

| Boundary | Inside | Outside, assumed hostile | What crosses it |
|---|---|---|---|
| A node's custody boundary | The confidential VM or the TPM-bound key use, the measured image, the network agent | The host, hypervisor and operator of that node | Evidence out; keys in only on appraisal |
| A node and the network | The node's own state | Every other node, including those of its own operator for any claim about itself | Signed objects only |
| A consumer and a provider | The consumer's own Verifier and keys | The provider, its nodes' statements, the network's catalog | The provider's evidence, appraised by the consumer before any key is released |
| A participant and letstrust.net | Each participant's own recomputation | letstrust.net as a party (it runs sites, log nodes and Verifiers, and holds seats) | Logged entries and co-signed checkpoints |
| The network and the internet | Validated, rate-limited, authenticated sessions | Unauthenticated traffic on the anycast address | The first-contact exchanges, each bounded ([ddos-protection.md](ddos-protection.md)) |

## 7. Who must agree on what

| Part | Agreement | Mechanism | What a malicious participant can do | What stops it |
|---|---|---|---|---|
| Directory | None | Owner-signed records with sequence and expiry; the higher sequence wins | Withhold or serve stale records | Disjoint lookups; IDs from admission certificates; expiry; signatures |
| Log | One global order | Raft among log nodes, checkpoints co-signed by `t` of `n` independent co-signers with `2t − n > f` | Show different histories | Co-signature threshold; checkpoint gossip |
| Ballots, trust roots, governed lists | None beyond the log | Signed votes and a fixed counting rule | Nothing | Anyone recounts |
| Reputation | None beyond the log | Deterministic rule set over logged evidence | Publish a wrong snapshot | A snapshot counts only when `t` publishers sign the same value; anyone proves a wrong one |
| Payments | Outside the network | The payment service | — | The network only records references ([funded-features.md](funded-features.md)) |

One consensus protocol, Raft, used only by the log nodes and by the stack's
own clusters. No BFT protocol and no blockchain.

## 8. What comes from the platform SDK and what the network adds

| From the platform SDK (generic, every deployment) | Added by this repository |
|---|---|
| CA and ACME `device-attest-01`; the Verifier, attestation results and the verifier registry; the trust-root store with purposes and quarantine; the transparency log and its proofs; COSE signing and verification with any go-xkms suite; the manifest, the claim registry and the policy evaluator; attested key release; placement with labels; the plugin host and metering; WebAuthn assertion verification; pre-authentication rate limits; anycast origination in `gatewayd`; hybrid post-quantum QUIC | The network agent; the object schemas; admission flows; the directory and its hardening; capability records; verifier admission; search; roles; probes and reputation; the voting component and its effects; trust-root governance; funded features; usage records; DDoS limits specific to the network's protocols; launch stages; the genesis |

The full list of calls, each marked as existing or missing, is
[contract.md](contract.md).

## 9. Pages

| Page | Covers |
|---|---|
| [admission.md](admission.md) | Accounts, operators, nodes; states and refusals |
| [trust-roots.md](trust-roots.md) | The seeded set, purposes, the vote that changes it, emergency quarantine, effects, audit |
| [voting.md](voting.md) | The generic voting component and its three worked instances |
| [reputation.md](reputation.md) | What is scored, inputs, computation, decay, anti-gaming, gates, appeal, privacy |
| [ddos-protection.md](ddos-protection.md) | Threats and defences by layer; what is not promised |
| [directory.md](directory.md) | The signed record store |
| [search.md](search.md) | Search by proven attributes |
| [claims.md](claims.md) | How the network uses manifest claims, classes and disclosure |
| [signed-objects.md](signed-objects.md) | The envelope, object types, schema rule, versions, log entry kinds |
| [roles.md](roles.md) | Rule and seat roles, enforcement |
| [modes.md](modes.md) | Local, Hybrid, P2P |
| [ingress.md](ingress.md) | Anycast first contact and site referral |
| [funded-features.md](funded-features.md) | Proposals, pledges, claims, acceptance, payout, refunds |
| [contract.md](contract.md) | What the network requires of the platform SDK |
| [threat-model.md](threat-model.md) | Assets, adversaries, which page defends what |
| [launch-stages.md](launch-stages.md) | Stages, gates and where each gate is enforced |
