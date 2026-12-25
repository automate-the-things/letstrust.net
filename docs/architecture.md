# letstrust.net — Architecture

> **Status: NORMATIVE** · Scope: the whole network
> Conflicts with this document are defects. Fix them here first.
> Marker used in every page of this folder: **[confirm]** marks a fact about an external system (a protocol, a routing practice, a payment rule, a hardware feature) that must be confirmed against its primary source before the row that relies on it is built.

---

letstrust.net is a free peer-to-peer network that federates trusted platforms.
Each member's site is an isolated cell that runs workloads and hosts trusted services.
On the network, members offer their own resources (storage, network, GPU, compute and more),
store data so that only they can reassemble it,
run and consume trusted services on trusted and confidential computing
hardware, replicate data and services to each other by peering agreements,
and find providers that meet their security posture, all without trusting
the provider, the network operator or each other. The network governs itself:
which hardware roots it trusts, which roles nodes hold, how much a member
gives back for what it consumes and which work is funded are decided by
signed votes anyone can recount. Everything in these pages ships in the
initial release.

## 1. Rules that bind the design

1. **Above the platform.** The network is its own project above
   go-trusted-platform and reaches the stack only through the platform SDK's
   named re-export set. Nothing network-specific is built in a lower project;
   a generic feature the network needs is a row in its owning project, worded
   for every deployment ([contract.md](contract.md)).
2. **No token, coin or ledger of value.** The network carries no currency,
   token, blockchain ledger, stake or reward. The barter contribution balance
   is a non-transferable statistic derived from the log, not an asset
   ([resource-offering.md](resource-offering.md) §7). Money (premium
   resources, funded features) moves only through a third-party payment
   service; the network records references, never balances.
3. **Nothing a node says about itself is trusted.** Attested facts come from
   hardware evidence appraised by a Verifier; capacity is proven by probes and
   placement; statements are shown as statements.
4. **Anyone can verify.** Every trust decision (an admission, a trust root, a
   role, a score, a balance, a vote outcome, a delisting, a failover) is a
   deterministic function of the transparency log at a checkpoint, with a
   command that recomputes it.
5. **Post-quantum by policy.** Signatures use a suite on the governed list,
   which holds only hybrid or post-quantum suites; the classical exceptions
   are listed in one place ([signed-objects.md](signed-objects.md) §8).
   Transport key exchange is hybrid with ML-KEM.
6. **Fail closed.** A check that cannot complete refuses. The stated
   exceptions: a site keeps announcing on its last passing verdict for a
   governed grace window ([ingress.md](ingress.md) §3); an admitted node whose
   verdict cannot be refreshed because the Verifier is unreachable stays
   admitted for a governed grace window ([admission.md](admission.md) §3);
   a node on the minority side of a partition keeps serving reads and
   verifying certificates from its cached checkpoint within the bounds of
   §8b; and no accounting state ever deletes stored data
   ([contribution-rule.md](contribution-rule.md) §6).
7. **Standards first.** COSE, C2SP signed notes and checkpoints, RATS and EAT,
   QUIC, ACME; a draft is adopted at one pinned revision.
8. **Public hygiene.** No address, prefix, AS number or internal host name is
   written in this repository; examples use documentation ranges.

## 2. System context

```mermaid
flowchart TB
  subgraph Members["Members (each trusts only its own Verifier and keys)"]
    C[Consumer]
    P[Provider / resource offerer]
    Pe[Peer]
    D[Developer and funder]
  end
  subgraph Net["letstrust.net (shared, verifiable)"]
    G[Gateways: anycast first contact]
    Dir[Directory: signed records]
    Log[Transparency log: co-signed]
    Idx[Search index: posture search]
    Vote[Voting component]
  end
  subgraph Nodes["Member nodes (go-trusted-platform + network agent)"]
    TN[Trusted nodes: TPM measured boot]
    CN[Confidential nodes: SEV-SNP / TDX / CCA]
  end
  Pay[Payment service: outside the network]
  C -->|search, place, consume| G
  P -->|offer resources, publish services| Dir
  Pe <-->|peering agreements, replication| CN
  D -->|proposals, pledges, votes| Vote
  G --> Dir
  Dir --> Idx
  Vote --> Log
  TN --> Dir
  CN --> Dir
  TN --> Log
  CN --> Log
  D -.->|premium and funded payments| Pay
  C -.->|premium| Pay
```

## 3. Actors

| Actor | What it is | Identity |
|---|---|---|
| Member | Any account: consumer, provider, peer, developer, funder, maintainer at once if it likes | An account with a hardware-authenticator administrator and a hybrid account key |
| Provider (operator) | A member that admits nodes and offers resources and services | An operator account; each node it admits |
| Node | A machine admitted on a hardware root used once per network, trusted or confidential class | Its admission certificate from the network CA |
| Verifier | Appraises evidence; admitted Verifiers countersign listings | A Verifier seat |
| Peer | A member party to a peering agreement | Its account |
| Voter | An identity in a ballot's electorate | As the electorate rule states |
| Developer, maintainer set, funder | The parties of funded features | Accounts; a project's registered maintainer set |
| Security council | Five seats that may only quarantine trust roots, scopes under them and measurements | Seat holders |
| letstrust.net | The founding operator: genesis, first sites, log nodes, Verifiers, seats | The genesis key set |

## 4. The node

A network node is a go-trusted-platform node of either computing class
([computing-classes.md](computing-classes.md)) that runs the **network
agent**: this repository's code, packaged as a platform plugin unit in the
system tenant.

```mermaid
flowchart TB
  subgraph Host["Host, hypervisor, operator: outside the trusted base on confidential nodes"]
    subgraph TB["Custody boundary: confidential VM, or TPM-measured host on trusted nodes"]
      subgraph Agent["Network agent (letstrust.net, plugin unit, system tenant)"]
        A1[directory, gateway logic, probes, capacity challenges]
        A2[ballots, scores, balances, trust-root sync]
        A3[offers, peering, posture search, publication, DDoS limits]
      end
      subgraph TP["go-trusted-platform"]
        T1[node agent, Attester, manifest service, gatewayd]
        T2[placement, units, plugin host, console / API / CLI]
      end
      subgraph Stack["go-quicbaas, go-xkms, go-qrdb, go-quicraft, go-enclave"]
        S1[CA, ACME, Verifier, trust-root store, transparency log, KMS]
        S2[stores, verifiable log, replication, rate limits]
      end
      Units[Other members' units: confidential or trusted class]
    end
  end
  Agent -->|platform SDK only| TP
  TP --> Stack
```

The agent keeps no database of its own; its durable state lives in the
deployment's stores through the SDK and can be rebuilt from the directory and
the log.

## 5. Shared structures

| Structure | Holds | Built on | Page |
|---|---|---|---|
| Transparency log | Every effect: accounts, authenticators and affiliations, admissions, record digests (`record-published`), trust-root changes, ballots, votes, outcomes, probe batches, usage summaries, score snapshots, delistings, peering agreements and failovers, pledges, acceptances | The stack's transparency log deployed for the network; `external` entries; checkpoints co-signed | [signed-objects.md](signed-objects.md) §6 |
| Directory | Signed, expiring records: node, offer, resource, capability, service, manifest head, plugin listing, cell location, site list, trust-root list | A Kademlia overlay run by directory nodes, in this repository | [directory.md](directory.md) |
| Governed lists | Measurements, qualifying hardware, suites, parameters, resource classes, roles and seats, trust roots, rule sets, ballot kinds | A fold of the log at a checkpoint | [voting.md](voting.md) §7 |
| Search index | Derived from directory records, whose keys it learns from `record-published` log entries | This repository | [posture-search.md](posture-search.md) |

One network has one log, one directory and one set of governed lists, bound
to its network ID. At large scale the log and the directory split by region
under one global root (§8d); they stay one log and one directory to a
verifier. The test network has its own genesis, ID and disjoint
trust roots ([trust-roots.md](trust-roots.md) §8).

## 6. Flows

| Flow | Page |
|---|---|
| Genesis, trust-root seeding, the vote that changes the set, emergency quarantine | [trust-roots.md](trust-roots.md) |
| Admission of accounts, operators and trusted or confidential nodes | [admission.md](admission.md) |
| Describe: capability records, manifest heads, Verifier countersignature | [claims.md](claims.md) |
| Offer resources, prove capacity, place, meter | [resource-offering.md](resource-offering.md) |
| Give back: the contribution rule and the barter balance | [contribution-rule.md](contribution-rule.md) |
| Store securely: dispersal under threshold placement, anonymous tokens, owner-held manifest | [secure-storage.md](secure-storage.md) |
| Find by posture; keep compliant | [posture-search.md](posture-search.md) |
| Publish, consume, replicate and meter trusted services | [trusted-services.md](trusted-services.md) |
| Peer: replicate data and services, fail over, drill | [peering.md](peering.md) |
| Host a tenant's control plane in a P2P cell | [modes.md](modes.md) |
| Score | [reputation.md](reputation.md) |
| Decide | [voting.md](voting.md) |
| Fund | [funded-features.md](funded-features.md) |
| Enter and survive load | [ingress.md](ingress.md), [ddos-protection.md](ddos-protection.md) |

## 7. Trust boundaries

| Boundary | Inside | Outside, assumed hostile | What crosses it |
|---|---|---|---|
| A confidential node's custody boundary | The confidential VM, the measured image, the network agent, other members' confidential units | Host, hypervisor, operator | Evidence out; keys in only on appraisal |
| A trusted node | The measured host, including its operator | Other parties | Evidence out; only operator-visible keys and ciphertext in |
| A node and the network | Its own state | Every other node, including those of its own operator for claims about itself | Signed objects only |
| A consumer and a provider | The consumer's own Verifier and keys | The provider, its statements, the catalogue | Evidence, appraised by the consumer before any key release |
| Two peers | Each peer's own keys and Verifier | The other peer's operator | Ciphertext; keys only to the other's attested environment |
| A participant and letstrust.net | Each participant's own recomputation | letstrust.net as a party | Logged entries and co-signed checkpoints |
| The network and the payment service | The network's logged instructions and references | The payment service's custody of money | Instructions out, references in |
| The network and the internet | Validated, rate-limited, authenticated sessions | Unauthenticated traffic | Bounded first-contact exchanges |

## 8. Who must agree on what

| Part | Agreement | Mechanism | What stops a malicious participant |
|---|---|---|---|
| Directory | None | Owner-signed records with sequence and expiry | Disjoint lookups; IDs from admission certificates; signatures |
| Log | One global order (per regional log pool, anchored in the global log, at large scale, §8d) | Replicated by the log pool; ordered by a sequencer committee of 5 drawn by VRF each term, Raft among its members ([roles.md](roles.md) §9); checkpoints co-signed by `t` of `n` co-signers, `t = ceil(2n/3)`, so `2t − n > f` | Co-signature threshold; checkpoint consistency (§8a); only one side of a partition can reach `t` (§8b) |
| Ballots, lists, trust roots, balances | None beyond the log | Signed inputs and fixed rules | Anyone recounts |
| Reputation | None beyond the log | Deterministic rule set | `t` publishers must agree; anyone proves a wrong snapshot |
| Cells, peer databases | The order of one tenant's writes | Raft among the tenant's replicas on confidential nodes; fencing tokens on failover | Replacement; co-signed checkpoints; fencing |
| Payments | Outside the network | The payment service | The network issues instructions only from final outcomes |

## 8a. Checkpoint consistency

Every network agent keeps the latest co-signed checkpoint it has verified. It
requires a consistency proof from it to every newer checkpoint it accepts, and
sends its latest checkpoint to its directory contacts each epoch. Two
co-signed checkpoints of one size with different roots, or a failed
consistency proof, form a `log-fork` proof that anyone may publish
([signed-objects.md](signed-objects.md) §5). An agent shown two inconsistent
co-signed checkpoints refuses the later one and emits the proof. Each
co-signer that signed both loses its pool role by rule and is banned from
every pool permanently ([roles.md](roles.md) §1,
[reputation.md](reputation.md) §8). Log-pool members verify every entry and
checkpoint against their full replicas and publish any inconsistency, so the
co-signers refuse it before it is signed ([roles.md](roles.md) §9).

## 8b. Partitions and degraded mode

A partition is any loss of reach between parts of the network. The log
never forks across one: a checkpoint needs a Raft majority of log nodes and
`t = ceil(2n/3)` co-signers, and since `t > n/2` at most one side holds
both. That side is the **majority side**; every other side is a **minority
side**. A minority side has no checkpoints of its own, so nothing on it has
to be reconciled against the log after the heal.

### 8b.1 Detection and hysteresis

Each node keeps a reachability state from two signals: the age of its latest
verified checkpoint, and the share of a VRF-drawn sample of its directory
contacts (§8b.4) that answer.

| State | Enter when | Leave when |
|---|---|---|
| Connected | Start state | The checkpoint is older than the staleness mark, or fewer than 48 % of the sample answers, for 30 seconds |
| Minority | Either condition of the row above holds for 30 seconds | A checkpoint within the staleness mark is verified and at least 52 % of the sample answers, both for 30 seconds: go to Recovering |
| Recovering | As above | The catch-up of §8b.3 finishes and at least 80 % of the sample answers: go to Connected |

- **Flapping.** A node with more than 3 state changes in 10 minutes holds
  the Minority state for 10 minutes before it tests again.
- **Escalation.** A node in Minority for 1 hour raises a warning alarm; at
  24 hours a critical alarm. At the end of the renewal grace
  ([admission.md](admission.md) §6.8) its certificate expires like any
  other: the network fails closed.
- **Logged view.** The publishers log a `partition` entry, counted at the
  publisher threshold, when the probe batches of one checkpoint show more than a third of the nodes of a region
  unreachable for 10 minutes, and a `partition-healed` entry when the share
  falls back below a sixth. Anyone recomputes both from the batches.
- **Duties during a partition.** Probe failures and missed seat duties of a
  node in a region under an open `partition` entry do not count toward
  lapse or reputation ([reputation.md](reputation.md) §4,
  [roles.md](roles.md) §11). A pool on the minority side changes nothing
  ([roles.md](roles.md) §8, level 4).

### 8b.2 What works on a minority side

| Operation | Minority side | Bound |
|---|---|---|
| Verify a peer's certificate | Yes, from cached rotation certificates and batch roots ([admission.md](admission.md) §6) and the latest known revocations | The renewal grace for expired certificates |
| Read directory records | Yes; replies carry the `possibly-stale` flag | Each record's own expiry ([directory.md](directory.md) §3) |
| Write directory records | Yes, to the replicas the writer reaches; the `record-published` entry is queued | Merge by sequence on heal (§8b.3) |
| Append to the log (any entry kind) | No; signed entries are queued by the submitter and resubmitted on heal | 10,000 entries or 24 hours per submitter; past either, `minority-partition` |
| Admit accounts, operators or nodes | No; refused with `minority-partition` | — |
| Issue certificates | No; the CA pool issues only on the side holding `t` ([admission.md](admission.md) §6.8) | — |
| Seat promotions, lapses, rotations | No | Resume at the first checkpoint after the heal |
| Ballots and votes | Votes are signed and queued; a vote counts only if it is logged before the ballot's closing checkpoint | — |
| Trust decisions that read a fold (posture search, placement, release of keys to a new party) | On the cached checkpoint while it is within the trust-decision mark; then refused with `checkpoint-stale` | Trust-decision mark (§8c) |
| Running units, cells, peer databases | Keep running; a cell or peer database keeps its own Raft majority and fencing ([peering.md](peering.md) §4) | A replica without its majority refuses writes |
| Secure-storage reads | Yes, when the owner reaches a threshold of shares ([secure-storage.md](secure-storage.md)) | — |
| Metering | Usage accumulates locally, signed, and is logged after the heal | 24 hours of records per node; older records are summarized |

### 8b.3 Heal and merge

1. The node fetches the newest co-signed checkpoint and a consistency proof
   from its last verified one (§8a), then the entries in between.
2. It resubmits its queued entries. The log drops a duplicate by digest; an
   entry whose precondition no longer holds (a stale sequence, an expired
   window, a closed ballot) is refused with its typed error and returned to
   its signer.
3. Directory records merge by the rule they always follow: the highest valid
   sequence wins and expired records are dropped
   ([directory.md](directory.md) §3). There is no other conflict to resolve.
4. Cells and peer databases resolve by their fencing epochs
   ([peering.md](peering.md) §4); a minority replica's writes made without
   its majority do not exist.
5. Pools apply their failover rules at the first checkpoint after the
   heal ([roles.md](roles.md) §8). A pool that could not reach `t` within the
   governed outage period follows its recovery levels
   ([admission.md](admission.md) §6.8).

Recovery from the 52 % mark to Connected takes about 1 to 7 minutes,
dominated by the catch-up of step 1 **[confirm in the simulation]**.

### 8b.4 Reachability sample

The sample is 32 contacts **[confirm]**, drawn by VRF over the latest
checkpoint from the node's routing table under the diversity caps of
[directory.md](directory.md) §3.1, so an attacker who holds one ASN or
region cannot make a node believe it is cut off, or connected.

## 8c. Clocks, checkpoints and revocation

### 8c.1 Clock rule

- Order comes from the log, never from clocks. Wall time is used only for
  expiry, windows, leases and evidence freshness.
- Every node keeps its clock within 100 ms of UTC, using authenticated time
  (NTS, RFC 8915) from at least 3 sources in different ASNs **[confirm]**,
  checked each minute.
- A node off by more than 100 ms for 5 minutes raises an alarm and is
  reported by its probers ([reputation.md](reputation.md) §4); a seat holder
  off by more than 100 ms for 5 minutes counts a missed duty.
- A node off by more than 1 second stops signing anything with a validity
  window (records, leases, permits, certificates) and refuses peers' windows
  with `clock-skew` until it is back within bound.
- Verifiers of signed objects allow 5 seconds of skew on validity windows;
  evidence freshness keeps its own bound ([admission.md](admission.md) §7);
  leases keep the skew bound of [peering.md](peering.md) §4.

### 8c.2 Checkpoint cadence

- The log closes a co-signed checkpoint every 60 seconds **[confirm]**, and
  also whenever 10,000 entries are pending.
- Every issuance batch closes at a checkpoint ([admission.md](admission.md)
  §6), so admission waits at most one interval plus co-signing.
- Nodes fetch the newest checkpoint at least once per interval from the
  broadcast of §8e or from their contacts.
- **Staleness mark:** 3 intervals. A node whose latest verified checkpoint is
  older enters the Minority test of §8b.1.
- **Trust-decision mark:** 5 minutes. A decision that reads a fold at a
  checkpoint older than this is refused with `checkpoint-stale`. The
  trust-root store keeps its own staleness bound
  ([trust-roots.md](trust-roots.md) §11).

### 8c.3 Revocation latency

A revocation (`admission-suspended`, `admission-revoked`, a trust-root
quarantine, a seat removal) takes effect at the checkpoint that carries it.
For a connected peer the bound is:

| Step | Bound |
|---|---|
| Entry to checkpoint | 2 intervals (2 minutes); a committee that withholds an entry past the inclusion bound of [roles.md](roles.md) §9 misses a duty |
| Checkpoint to every connected peer | One broadcast (30 seconds, §8e) or one fetch interval |
| Total for a connected peer | 3 minutes **[confirm in the simulation]** |
| A peer that missed both | The trust-decision mark: it refuses at 5 minutes rather than act on an old fold |

A trust-root quarantine also travels as a broadcast announcement
([trust-roots.md](trust-roots.md) §7) before its checkpoint.

### 8c.4 Failure detection for seat holders

- Pool health uses the health-check interval and failure-detection window
  of [roles.md](roles.md) §5 and §8.
- Inside the sequencer committee ([roles.md](roles.md) §9), Raft heartbeats
  run every 2 seconds; a follower that hears no leader for 10 seconds starts
  an election; a rotation or epoch change allows 30 seconds of grace
  **[confirm]**.
- A suspicion is not a lapse: lapses come only from the logged duty count
  ([roles.md](roles.md) §11).

## 8d. Scale

### 8d.1 Scale tiers

N is exact: the number of admitted nodes in the fold at the epoch's
checkpoint. A tier change takes effect at an epoch boundary after N has
stayed past the boundary by 10 % for a whole epoch, so the structure does not
flap at a boundary.

| Tier | Nodes | Log | Directory | CA pool |
|---|---|---|---|---|
| 0 | Up to 10K | One log, one co-signer pool | One flat overlay | One pool ([admission.md](admission.md) §6.1) |
| 1 | 10K to 1M | One log; high-volume kinds batched (§8d.2) | One flat overlay | One pool |
| 2 | 1M to 100M | One log, batched; archive nodes hold old leaves | Two levels: regional overlays and a global overlay ([directory.md](directory.md) §8) | One pool |
| 3 | 100M and more | Regional log pools anchored in the global log | Two levels | Regional pools ([admission.md](admission.md) §6.1) |

Every pool is sized by its percentage at each epoch
([roles.md](roles.md) §5), so seat counts grow with N in every tier.

### 8d.2 Log throughput and how the log scales

| Tier | Sustained target | Peak target |
|---|---|---|
| 0 | 100 entries per second | 1,000 per second |
| 1 | 1,000 entries per second | 5,000 per second |
| 2 | 5,000 entries per second | 20,000 per second |
| 3 | 5,000 entries per second per regional log pool; 1,000 per second on the global log | 4 times the sustained target |

All targets are **[confirm in the simulation]** and are gates of
[launch-stages.md](launch-stages.md) §2.

- **Batching.** High-volume kinds are logged as one batch entry per
  submitter per checkpoint, whose leaves are the items: `record-published`,
  `probe-batch`, `usage-summary` and admission batches. A leaf is proven by
  its inclusion path inside the batch.
- **Regional log pools.** In tier 3 each governed region runs its own log:
  its own log pool, sequencer committee and co-signer pool, sized and drawn
  by the pool rules of [roles.md](roles.md) §5, §6 and §9 from the region's
  eligible nodes. A regional log carries the region's admissions, record digests, probe batches and usage
  summaries. The global log keeps every network-wide kind: trust roots,
  ballots and outcomes, rule changes, pool rosters, `ca-ceremony` entries, and
  one `regional-checkpoint` entry per regional checkpoint. A verifier
  follows the global checkpoint to the regional checkpoint and then to the
  entry; a fork in a regional log is a `log-fork` like any other (§8a).
- **A slow leader** hands leadership to another committee member by the
  rule of [roles.md](roles.md) §9.
- **Archive.** Log nodes keep every tree hash forever. Leaves older than 13
  months **[confirm]** move to archive nodes, which serve them with their
  inclusion proofs. Each epoch the co-signers sign the digest of the fold at
  the epoch's checkpoint, so a new node starts from the latest signed fold
  and recomputes forward instead of replaying from genesis; anyone can
  recompute any signed fold from the archived leaves.

### 8d.3 Regions

Regions are a governed list. A node's region is the one in which its
probers' latency places it ([reputation.md](reputation.md) §4), never its
own statement. Regions are used by the regional pools, the two-level
directory, the gateway pool ([roles.md](roles.md) §10,
[ingress.md](ingress.md) §7) and the diversity caps of every pool
([roles.md](roles.md) §7).

## 8e. Transport paths

Every path is QUIC with the hybrid key exchange of
[signed-objects.md](signed-objects.md) §7.

| Path | Use | How |
|---|---|---|
| Direct | Every node-to-node protocol | Both ends authenticate with admission certificates |
| Relay | A node without a reachable address | The node holds reservations with up to 3 relay nodes (Network host rule role, [roles.md](roles.md) §1) in different ASNs, named in its node record; the session is end to end, so the relay forwards ciphertext only ([ingress.md](ingress.md) §6) |
| Broadcast | Announcements every node needs soon | Each node forwards a new announcement once to 8 contacts **[confirm]**, deduplicated by digest, at most 12 hops; only listed kinds that verify against the fold are forwarded |

Broadcast kinds: co-signed checkpoints, rotation certificates and batch-root
digests ([admission.md](admission.md) §6), trust-root quarantines,
`emergency-pool` entries, `partition` entries and gateway
`withdrawal-notice` objects ([ingress.md](ingress.md) §9). A broadcast
carries no new authority: each object is valid only by its own signatures.

### 8e.1 Timeouts

| Operation | First value |
|---|---|
| Direct request | 5 seconds |
| Relay request | 10 seconds |
| Broadcast reaching 99 % of connected nodes | 30 seconds |
| Directory lookup, all paths | 10 seconds |
| DKG phase | 60 seconds |
| Threshold signing round (FROST or co-signature) | 5 seconds |
| Checkpoint co-signing | 20 seconds |

All are governed **[confirm in the simulation]**. A timeout is reported with
the typed error of §8f.

## 8f. Typed errors

Every refusal on the network is typed. A refusal carries:

| Field | Meaning |
|---|---|
| `code` | A registered error code |
| `class` | `retry` (try again later), `fix` (the request is wrong), `denied` (policy refuses this party) |
| `retry-after` | For class `retry`: the earliest time to try again |
| `checkpoint` | The checkpoint whose fold the decision read, so anyone can recompute it |

A signed refusal (one that has an effect, such as an admission refusal) is a
signed object; a session refusal is bound to the session. The codes are
registered in one table of the contract ([contract.md](contract.md)); each
page owns the codes of its checks.

| Code | Class | Meaning | Page |
|---|---|---|---|
| `retry-later` | retry | Load shedding or an open breaker | [ddos-protection.md](ddos-protection.md) §5.6 |
| `puzzle-required` | retry | Solve the attached puzzle first | [ddos-protection.md](ddos-protection.md) §5.2 |
| `rate-limited` | retry | The caller's class limit is reached | [ddos-protection.md](ddos-protection.md) §5.13, [browser-gateway.md](browser-gateway.md) §6 |
| `quota-exceeded` | retry | A quota of the caller's identity is spent | [ddos-protection.md](ddos-protection.md) §5.12 |
| `minority-partition` | retry | The node is on a minority side | §8b |
| `checkpoint-stale` | retry | The latest checkpoint is older than the trust-decision mark | §8c |
| `clock-skew` | retry | A clock is out of bound | §8c |
| `timeout` | retry | An operation passed its timeout | §8e |
| `ca-busy`, `ca-degraded` | retry | The CA pool is full or degraded | [admission.md](admission.md) §6 |
| `admission-paused` | retry | Admissions under the evidence's trust root, manufacturer or model are paused by an admission alarm | [admission.md](admission.md) §3, [trust-roots.md](trust-roots.md) §5a |
| `filing-rate` | retry | The filer's dispute filing limit is reached | [disputes.md](disputes.md) §12 |
| `endorsement-revoked` | denied | An endorsement key or certificate in the chain is on its vendor's revocation list | [admission.md](admission.md) §3, [trust-roots.md](trust-roots.md) §5 |
| `migration-too-soon`, `migration-operator-mismatch` | denied | A hardware replacement comes inside the migration period, or names a node of another operator | [admission.md](admission.md) §3, [resource-offering.md](resource-offering.md) §3b |
| `profile-unknown`, `profile-invalid` | fix | The dispersal profile is not registered, or breaks its bounds | [secure-storage.md](secure-storage.md) §2, §3a |
| `client-not-eligible` | denied | The caller fails the offer's or service's client eligibility | [resource-offering.md](resource-offering.md) §6b, [trusted-services.md](trusted-services.md) |
| `dispute-window-closed`, `appeal-window-closed`, `appeal-exhausted` | denied | The filing or appeal window has closed, or no appeal is left | [disputes.md](disputes.md) §12 |
| `filer-below-floor`, `panel-conflict`, `assistant-not-listed` | denied | The filer is below the score floor, a panel member is conflicted, or the assistant is not on the governed list | [disputes.md](disputes.md) §12 |
| `collector-not-attested`, `witness-disagreement`, `evidence-backdated` | fix | Evidence fails its collection, witness or time check | [disputes.md](disputes.md) §12 |
| `agent-scope`, `agent-measurement-mismatch` | denied | An agent call exceeds its effective authority, or its unit's measurement differs from its certificate | [agents.md](agents.md) §2, §7 |
| `stage-not-open` | denied | The launch stage does not switch this on | [launch-stages.md](launch-stages.md) §1 |
| `wrong-network`, `signature-invalid`, `stale-sequence`, `bad-expiry`, `record-too-large` | fix | The object fails verification | [signed-objects.md](signed-objects.md) §2.1, [directory.md](directory.md) §4, [claims.md](claims.md) §4 |
| `signer-not-admitted`, `signer-not-allowed` | denied | The signer may not write this | [directory.md](directory.md) §4 |
| `measurement-not-admitted`, `hardware-not-qualifying`, `firmware-below-floor`, `trust-root-not-active`, `hardware-root-used` | denied | The node's evidence does not meet the governed lists, or its hardware root is already admitted | [admission.md](admission.md) §3 |
| `not-invited`, `operator-delisted` | denied | The operator or account may not join now | [admission.md](admission.md) §3 |
| `authenticator-not-qualifying` | denied | The authenticator's attestation does not chain to an active root | [admission.md](admission.md) §1 |
| `evidence-stale`, `operator-signature-invalid`, `operator-terms-not-accepted`, `enrolment-credential-invalid`, `credential-activation-failed`, `identity-key-not-bound`, `vtpm-not-endorsed` | fix | The admission request or its evidence is incomplete or wrong | [admission.md](admission.md) §3 |
| `trust-roots-stale`, `admission-rate-limited` | retry | The Verifier's trust-root store is stale, or the operator is at its admission limit | [admission.md](admission.md) §3 |
| `receipt-invalid`, `mandatory-claim-missing` | fix | A manifest head has no valid log receipt, or lacks a mandatory claim, which the refusal names | [claims.md](claims.md) §4, §5 |
| `usage-gap`, `usage-overlap`, `usage-chain-mismatch`, `countersignature-mismatch`, `dimension-not-registered`, `class-not-registered` | fix | A usage record breaks its chain, its countersignature or its registered class | [resource-offering.md](resource-offering.md) §5 |
| `not-disclosed` | denied | A predicate names a claim the asker may not see | [posture-search.md](posture-search.md) §2, [claims.md](claims.md) §5 |
| `node-not-appraised`, `launch-measurement-mismatch`, `class-not-accepted` | denied | A key release or placement without the consumer's own appraisal, with another launch measurement, or in a class the consumer does not accept | [roles.md](roles.md) §3, [trusted-services.md](trusted-services.md) §3 |
| `spread-not-met` | denied | The placement cannot meet its spread rule; the refusal names the part that failed | [roles.md](roles.md) §3 |
| `publisher-not-verified`, `package-revoked` | denied | A plugin listing's publisher is not verified, or its package is revoked | [posture-search.md](posture-search.md) §6 |
| `conformance-missing` | fix | A plugin listing has no passed conformance run | [posture-search.md](posture-search.md) §6 |
| `content-not-found`, `block-invalid` | fix | The public object is not held here, or a block fails verification | [resource-offering.md](resource-offering.md) §8 |
| `content-not-accepted` | denied | The node does not accept the public object | [resource-offering.md](resource-offering.md) §8 |
| `criteria-missing`, `project-unknown`, `proposal-exists` | fix | A proposal has no acceptance criteria, names no registered project, or exists already | [funded-features.md](funded-features.md) §3 |
| `proposal-ended`, `below-threshold` | denied | The proposal has ended, or the maintainers' signatures are below their threshold | [funded-features.md](funded-features.md) §3 |
| `unit-mismatch`, `amount-out-of-range`, `expiry-out-of-range`, `pledge-stale`, `nothing-to-withdraw` | fix | A pledge fails its checks | [funded-features.md](funded-features.md) §4 |
| `claim-exclusive`, `claim-limit`, `claim-too-soon`, `claim-open` | denied | The developer may not claim this proposal now | [funded-features.md](funded-features.md) §5 |
| `window-out-of-range`, `shares-invalid`, `claim-unknown`, `claim-ended` | fix | A claim or its release fails its checks | [funded-features.md](funded-features.md) §5 |
| `merge-commit-missing`, `criterion-without-evidence`, `checks-not-passed`, `delivery-exists` | fix | A delivery or its acceptance fails its checks | [funded-features.md](funded-features.md) §6 |
| `claim-not-open`, `delivery-answered` | denied | The delivery has no open claim, or the maintainers have already answered it | [funded-features.md](funded-features.md) §6 |
| `delivery-not-refused`, `delivery-already-disputed` | denied | The delivery was not refused, or is already disputed | [funded-features.md](funded-features.md) §7 |

## 9. Repositories and layering

```mermaid
flowchart TB
  LT["letstrust.net: network agent, directory, admission, offers, contribution rule, secure-storage placement and tokens, peering, posture search, trusted-service catalogue, reputation, voting, trust roots, funded features"]
  GTP["go-trusted-platform SDK (named re-export set): the only import"]
  QB[go-quicbaas]
  XK[go-xkms]
  QR[go-qrdb]
  QRaft[go-quicraft]
  OS[go-objstore, go-blockstore]
  L0[Layer 0: go-enclave, go-frost, go-luks2, trusted-firmware]
  LT -->|SDK only, architecture test forbids lower imports| GTP
  GTP --> QB
  QB --> XK
  QB --> QR
  QB --> OS
  XK --> QR
  QR --> QRaft
  XK --> L0
  QR --> L0
```

## 10. Pages

| Page | Covers |
|---|---|
| [admission.md](admission.md) | Accounts, operators, nodes; states and refusals |
| [computing-classes.md](computing-classes.md) | Trusted versus confidential computing node and workload classes |
| [trust-roots.md](trust-roots.md) | The seeded set, the vote, emergency quarantine, effects, audit |
| [voting.md](voting.md) | The generic voting component and its worked instances |
| [resource-offering.md](resource-offering.md) | Resource classes, offers, capacity proofs, metering, barter and premium |
| [contribution-rule.md](contribution-rule.md) | The give-back multiple, its arithmetic and enforcement |
| [secure-storage.md](secure-storage.md) | Encrypted, threshold-dispersed, decoyed storage only the owner can reassemble |
| [peering.md](peering.md) | Peering agreements, data and service replication, failover, drills |
| [posture-search.md](posture-search.md) | Requirements over proven claims, profiles, continuous compliance |
| [trusted-services.md](trusted-services.md) | What a trusted service is; publication to metering; the catalogue |
| [reputation.md](reputation.md) | Scores from logged evidence |
| [ddos-protection.md](ddos-protection.md) | Threats and defences by layer |
| [directory.md](directory.md) | The signed record store, its scale structure and eclipse defence |
| [claims.md](claims.md) | Claim classes, capability records, Verifier admission, disclosure |
| [signed-objects.md](signed-objects.md) | Envelope, object types, log entry kinds |
| [roles.md](roles.md) | Rule roles, pool roles and the council |
| [modes.md](modes.md) | Local, Hybrid, P2P cells |
| [ingress.md](ingress.md) | Anycast and referral, the gateway pool, relays |
| [funded-features.md](funded-features.md) | Proposals to payout |
| [contract.md](contract.md) | What the network requires of the platform SDK |
| [threat-model.md](threat-model.md) | Assets, adversaries, defences |
| [launch-stages.md](launch-stages.md) | Rollout order of the live network |
| [light-nodes.md](light-nodes.md) | Devices without a qualifying root: light identity, limits, penalties |
| [browser-gateway.md](browser-gateway.md) | The browser gateway and extension; limits per client class |
| [disputes.md](disputes.md) | Filing, panels, verdicts and appeals |
| [agents.md](agents.md) | AI agents: identity, scopes, audit, revocation |
| [dns.md](dns.md) | Node names, signed DNS records, gateway DNS, custom domains |
| [federation.md](federation.md) | Organization identity, federation agreements, federated sign-on |
| [diagrams.md](diagrams.md) | Index of every diagram |
