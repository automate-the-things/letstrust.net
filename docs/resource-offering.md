# letstrust.net — Resource offering

> **Status: NORMATIVE** · Scope: rows `resource-class-registry`, `offer-records`, `capacity-proofs`, `resource-metering`, `storage-offering`, `compute-offering`, `gpu-offering`, `network-offering`, `barter-arrangement`, `premium-arrangement`, `content-distribution`, `offer-terms`, `client-eligibility`, `service-level-terms`, `acceptance-window`, `hardware-replacement`
> Conflicts with this document are defects. Fix them here first.
> Any member offers resources to the network. Capacity is proven, never asserted; use is metered by signed usage records; the arrangement is barter (resource for resource) or premium (paid). An offer states who may use it and what service level it promises; a measured breach has an automatic, logged result.

---

## 1. Resource classes

One extensible registry of resource classes, a governed list. Each class
names its unit, its metering dimensions, how capacity is proven and which
node classes may offer it ([computing-classes.md](computing-classes.md)).

| Class | Unit of capacity | Metered as | Proven by | Offered by |
|---|---|---|---|---|
| `storage.object` | Byte | Byte-months stored, bytes read and written | Placement-backed storage challenges (§4) | Trusted or confidential nodes (ciphertext only on trusted, except public content, §8) |
| `storage.block` | Byte | Byte-months provisioned, I/O operations | Placement-backed challenges on provisioned volumes | As above |
| `compute.vm` | vCPU and memory of a stated class | vCPU-hours and GiB-hours by workload class | Capability record (class, generation), a probe that launches a small measured unit and checks its manifest | `confidential-host` for `confidential`; `trusted-host` for `trusted` |
| `compute.container` | As `compute.vm` | As `compute.vm` | As `compute.vm` | As `compute.vm` |
| `gpu` | GPU of a stated model and class | GPU-hours by GPU class | Capability record with GPU evidence; a probe running a measured kernel | Nodes with `gpu-confidential` or `gpu-trusted` |
| `network.bandwidth` | Committed throughput | GB transferred, by direction | Probes measuring throughput from assigned probers | Any admitted node |
| `network.ingress` | Listener capacity on a public address | Connections and GB | Probes through the public address | Nodes with a public address |
| `network.address` | Addresses from the node range or the provider's own | Address-months | Reachability probe | Sites and nodes with public addresses |
| Registered by ballot | As its registration states | As registered | As registered | As registered |

A new class is added by a `rule-change` ballot that registers its unit,
dimensions, proof method and conversion entry ([contribution-rule.md](contribution-rule.md) §3).

## 2. The offer record

Object type `offer-record`, signed by the operator, held in the directory,
one per node and class:

| Field | Class of the value | Source |
|---|---|---|
| `node`, `operator` | `verified` | Admission certificate |
| `resource_class` | — | The registry |
| `capacity_offered` | `declared` until proven, then `verified` | The operator; then capacity proofs |
| `capacity_proven` | `verified` | The last epoch's capacity proofs (§4) |
| `hardware_class`, `confidential_class`, `gpu_class` | `measured` (or `endorsed` on a cloud vTPM) | The capability record |
| `key_custody_class` | `measured` or `endorsed` | The manifest `keys[]` claims |
| `site`, `region`, `asn`, `jurisdiction` | `declared` | The operator; contradictions flagged by probes (the ASN is checked against the address probes reach) |
| `posture` | Each claim with its class | The node's manifest head |
| `arrangements` | — | `barter`, `premium`, or both |
| `terms_ref` | — | Digest of the provider's signed terms document (acceptable use, support, anything not machine-checked); the document is served at the node's endpoint and the digest binds it (§6a) |
| `client_eligibility` | — | The predicate a consumer must meet, its enforcement and grace (§6b); absent means open |
| `sla` | — | The service-level terms (§6c); absent means best effort |
| `accepts_secure_storage` | `declared` | The operator; boolean, default true. Placement of secure-storage blocks considers only offers with it set ([secure-storage.md](secure-storage.md) §4, §10) |
| `peering` | `declared` | The operator: whether it accepts peering, and the sites offered ([peering.md](peering.md)) |
| `capability_record`, `manifest_head` | — | Digests of the records in force |

The record cites the capability record and the manifest head; it never copies
a statement into an attested field. Search and placement read proven
capacity only ([posture-search.md](posture-search.md)).

## 3. Placement against offers

Placement uses the stack's placement engine with the offer and capability
labels as constraints and the consumer's requirement profile as policy. Three
placement rules the network adds:

- **Anti-affinity with oneself.** A consumer's replicas are never placed on
  nodes of its own related group (durability, and no self-consumption loops).
- **Spread.** A stored object's replicas span distinct operators, and at
  least two sites, as the consumer's storage profile asks
  ([secure-storage.md](secure-storage.md) §3a). No one trust root, region or
  ASN holds more of an object's replicas or fragments than its redundancy
  tolerates losing (for a dispersed object, at most `n − k` fragments,
  [secure-storage.md](secure-storage.md) §4), so one trust-root quarantine,
  one region outage or one network provider's failure cannot take out the
  object. Default redundancy is a named profile: `replicated` (three
  replicas over two sites in at least two regions) for objects the consumer
  encrypts itself or publishes, and `standard` (AONT-RS 6 of 10) for secure
  storage. The 10 data + 4 parity code is the `archive` profile.
- **Proven capacity only.** A node is a candidate only for capacity its
  current proofs cover.

## 3a. Exit

- **Drain.** An operator announces a drain on an offer. Placement moves its
  replicas within the governed drain window (first value 7 epochs) with no
  penalty. Withdrawal before the drain completes is penalised
  ([contribution-rule.md](contribution-rule.md) §7).
- **Revoked or delisted member.** Its nodes are drained by the network. Its
  own data enters the frozen state of
  [contribution-rule.md](contribution-rule.md) §6 (read-only, export always
  available) until the owner deletes it.
- **Role lapse.** When a node loses a rule role its offers depend on (for
  example `cell-host` or `confidential-host`, [roles.md](roles.md) §1), its
  offers stop taking new allocations at that checkpoint, and work in flight
  drains to other holders within the governed role-lapse grace (first value
  1 epoch **[confirm]**) before the lapse takes full effect. A lapse for a
  failed verdict or a quarantined root has no grace: keys are released to
  the node no longer, and placement moves its work at once.

## 3b. Hardware replacement

A node whose TPM, processor or board fails is replaced by a new node that
keeps the old node's history. The `node-migration` entry and the
re-admission rules are in [admission.md](admission.md) §3; this section
states what happens to offers and the data the node held.

- **Before.** The replacement node is admitted normally on its own hardware
  root, with an `admission-request` that names the node it replaces. The old
  node signs the migration with its identity keys when it can still run; the
  operator's administrators sign it in every case.
- **History.** At the checkpoint of the `node-migration` entry the old node
  is revoked, its hardware root stays used, and the new node carries the old
  node's tenure and a reduced share of its node score, under the probation
  of [admission.md](admission.md) §3. Seats the old node held are not carried:
  they lapse and are filled again by the seat's own selection ([roles.md](roles.md) §1).
- **Offers.** The old node's offer records are tombstoned. The new node
  publishes its own, and its `capacity_proven` starts at zero until the
  first epoch's proofs cover it (§4).
- **Data it held.** If the old disks survive and move to the new node, the
  `node-migration` entry maps the old node ID to the new one for every lease
  and token bound to it ([secure-storage.md](secure-storage.md) §6a), and
  probes resume against the new node; a block that fails is repaired as
  usual. If the disks are lost, the leases fail their proofs and the owners'
  agents repair them ([secure-storage.md](secure-storage.md) §7). Owners'
  agents re-check placement limits against the new node's site, region and
  ASN at the next repair check.
- **Limits.** A node identity migrates at most once per governed period
  (first value 180 days **[confirm]**), and the migration count is in the
  node's record, so migration cannot launder a bad history or move an
  identity between operators: the new node must belong to the same operator.


## 4. Capacity proofs

| Class | Proof |
|---|---|
| Storage | **Placement-backed.** Unused offered capacity is filled, at a governed fill ratio, with challenge blocks the network writes. Challenge blocks are PRF(fill key, node, index); the fill key is held by the assigned probers' threshold and never released to the provider. Probers stream the bytes to the node, and that bandwidth is metered as their probe cost. Each epoch the assigned probers challenge random challenge blocks with a fresh nonce, asking for H(nonce ‖ block) within a deadline; a real replica is challenged by a random sub-chunk and Merkle path against the root its consumer registered at placement ([secure-storage.md](secure-storage.md) §7). Real replicas replace challenge blocks as consumers place data, so proven capacity is capacity the network has actually written to and read back **[new; confirm the fill ratio's write cost in the stage 0 load tests]** |
| Compute, container | A probe launches a small measured unit through the node's placement interface, checks its manifest and a timed workload, then removes it |
| GPU | As compute, with a measured kernel on the GPU and, for `gpu-confidential`, the GPU's report bound to the VM's |
| Bandwidth, ingress | Throughput and connection probes from assigned probers of other related groups; median of `k` |
| Address | Reachability from assigned probers |

A failed proof lowers `capacity_proven` at once, feeds reputation's
delivered-versus-stated component and the contribution rule.

## 5. Metering

Every allocation is metered by usage records ([reputation.md](reputation.md) §3):
signed by the provider node, countersigned by the consumer (for secure
storage, by the token issuer over the redeemed tokens' totals,
[secure-storage.md](secure-storage.md) §6a), per class and dimension, chained, proved in a verifiable log; per epoch a usage summary per
pair is logged unless the consumer declines (a declined summary earns the
provider no barter credit and no reputation).

## 6. Arrangements

| Arrangement | What the consumer gives | What the network records | State |
|---|---|---|---|
| **Barter** | Proven capacity and served usage of its own ([contribution-rule.md](contribution-rule.md)) | The contribution balance, a fold of the log (§7) | Built whole |
| **Premium** | Money, paid through the payment service under the provider's terms | `payout-reference` entries for each settled period; no price in any usage record | Built to the payment seam with a conformance test; Dev complete, externally blocked on the payment service and its terms ([funded-features.md](funded-features.md) §8) |

A provider states which arrangements an offer accepts. A consumer may mix
them per allocation.

## 6a. Terms in force

- An allocation names the offer record's digest and sequence it was made
  under. The `terms_ref`, `client_eligibility` and `sla` of that record are
  the terms in force for the allocation, and the consumer's agent keeps the
  terms document the digest names.
- A provider changes terms by publishing a new offer sequence. A change that
  weakens the terms of an existing allocation applies to it only after the
  terms notice period (first value 7 epochs), unless the consumer signs an
  acceptance sooner. In the notice period the consumer may move its
  allocation away with no effect on its own score.
- A trusted service carries the same three fields in its `service-record`
  ([trusted-services.md](trusted-services.md) §5).

## 6b. Client eligibility

A provider states who may use an offer. The predicate is the manifest filter
document of [posture-search.md](posture-search.md) §2, evaluated on the
consumer's proven claims only.

| Field | Meaning |
|---|---|
| `predicate` | Paths over the consumer: `member` score, account age, the consumer node's class and attestation state, region, jurisdiction, and whether it is a light node ([light-nodes.md](light-nodes.md)) |
| `enforcement` | `strict` (refuse at once) or `grace` (allow for the grace window, then refuse) |
| `grace` | The grace window, within governed bounds (first value 7 epochs, at most 30) |
| `check` | When the predicate is checked: at allocation, at each session, and at each checkpoint (all three by default) |
| `policy` | Optional: a bounded policy for conditions the filter paths cannot state, run by the same policy evaluator under the same cost bound ([posture-search.md](posture-search.md) §7); its digest is in the offer record |

Preset tiers, governed, which a provider names instead of writing a
predicate:

| Tier | `member` score | Account age | Consumer node | Light nodes |
|---|---|---|---|---|
| `open` | Any | Any | Any | Admitted |
| `basic` | ≥ 0.5 | ≥ 7 days | Any | Admitted |
| `standard` | ≥ 0.7 | ≥ 30 days | Admitted node with an affirming verdict | Refused |
| `high` | ≥ 0.8 | ≥ 90 days | As `standard`, no upheld complaint against the account | Refused |
| `maximum` | ≥ 0.9 | ≥ 180 days | As `high`, `measured` confidential class | Refused |

- A consumer that fails a `strict` predicate is refused with
  `client-not-eligible`, naming the failed paths. Under `grace`, the
  consumer is told at the checkpoint that shows it and keeps its allocation
  until the window ends, then the allocation enters the drain of §3a with the
  consumer as owner: export stays available and nothing is deleted
  ([contribution-rule.md](contribution-rule.md) §6, data safety).
- A predicate on a claim the provider may not see is refused
  (`not-disclosed`) when the offer is published, never silently false.
- A predicate may not name a consumer by identity or related group. Lists
  of individuals are the provider's terms, not the network's.
- The predicate language is bounded ([posture-search.md](posture-search.md)
  §7), so evaluating eligibility costs a provider nothing unbounded.

## 6c. Service-level terms

An offer's `sla` states targets that probes can measure. Each target is
checked from the assigned probers' logged results ([reputation.md](reputation.md)
§4), so a breach is a defined event that anyone recomputes.

| Term | Measured as | Example |
|---|---|---|
| `availability` | Share of probes answered correctly per epoch, median of the assigned probers | ≥ 0.999 |
| `latency` | 95th-percentile probe round trip from probers in the stated regions | ≤ 50 ms from `eu` |
| `throughput` | Probe-measured throughput for `network.*` and storage reads | ≥ 100 Mbit/s |
| `proof_pass` | Share of capacity challenges passed (§4) | 1.0 |
| `maintenance` | Allowed maintenance per period, announced ahead by a signed `maintenance` notice at least 1 epoch before | ≤ 48 hours per 30 epochs |
| `support` | Response time to a consumer's signed request; not probe-measured | 24 hours |

- **Breach.** At each epoch the score publishers compute, for every offer
  with an `sla`, whether each measured term held, outside announced
  maintenance within its allowance, and append an `sla-breach` entry for
  each term that did not: the offer, the term, the measured value, the
  target and the `probe-batch` roots it rests on. The entry is part of the
  same recount as the score snapshot ([reputation.md](reputation.md) §5).
- **Results, automatic and logged.**

  | Result | Rule (first values) |
  |---|---|
  | Reputation | Each `sla-breach` is an input to the provider's delivered-versus-stated component, weighted by how far the value missed the target; a second breach of the same term within 30 epochs counts double |
  | Acceptance window | The breached epoch's usage earns the provider no served credit and no usage reputation (§6d) |
  | Re-placement | After 2 breaches of one term within 7 epochs, the consumer's agent and placement move the allocation to a compliant offer, as for a failed requirement profile ([posture-search.md](posture-search.md) §5); the consumer may also end the allocation at once, with no effect on its own score |
  | Notice to the consumer | Each breach is shown to the consumers of the offer at the checkpoint that carries it |

- **Appeal.** The provider may appeal an `sla-breach` within the appeal
  window (first value 1 epoch), for example by showing the probers' path
  was at fault. The appeal goes to [disputes.md](disputes.md); the
  reputation effect stands until the appeal is upheld, and is then reversed.
  Re-placement already done is not undone.
- **What is not automatic.** `support`, terms in the `terms_ref` document,
  quality of results and anything a probe cannot measure are settled only
  through [disputes.md](disputes.md).
- **No double count.** A `service` dispute over an epoch and term that
  already carry an `sla-breach` entry is decided on the delivered share
  ([disputes.md](disputes.md) §4.2), and the outcome replaces the automatic
  reputation effect for that epoch instead of adding to it.
- **No money in the result.** An SLA result is never a payment, a credit of
  money or a deduction. Under the premium arrangement, the breach entries
  are what the provider's own terms and the payment service act on, outside
  the network ([funded-features.md](funded-features.md) §8).

## 6d. Acceptance window

Each epoch's usage of an allocation is provisional for the acceptance window
(first value 3 epochs, the same 72 hours as
[disputes.md](disputes.md) §3.1) after the epoch's usage summary is logged.
Within it the consumer may withhold its countersignature on the
`usage-summary` and file a dispute.

- The usage counts towards the provider's `served` units in the barter balance (§7) and its usage
  reputation only once the window closes with no `sla-breach` entry for that
  epoch and no dispute open over it ([disputes.md](disputes.md)).
- A breached or disputed epoch earns nothing until the breach is reversed on
  appeal or the dispute is decided for the provider.
- Under premium, a period's `payout-reference` is recorded only after the
  window closes, so the payment service settles on the same evidence.
- The window holds nothing of value: it delays what an epoch counts for and
  never moves anything between parties.

## 7. The contribution balance is not a token

The barter balance is a number the network derives; nobody holds it.

- **Definition.** For a related group `g`, a resource class `c` and a
  checkpoint `t`: `served(g, c, t)` is the sum of units in usage summaries in
  which `g` was the provider and the consumer was outside `g`, over the
  balance horizon (first value 12 months) before `t`; `consumed(g, c, t)` is
  the same with `g` as the consumer. The balance is
  `served(g, c, t) − consumed(g, c, t)`, in that class's unit. Covering a
  shortfall under the contribution rule draws on it: what remains is
  `available` ([contribution-rule.md](contribution-rule.md) §6).
- **Derived, not stored.** It is a fold of countersigned, logged usage
  summaries; there is no account, no stored balance and no entry that sets
  one. Anyone recomputes it with `lt balance <group> --checkpoint <t>`.
- **Non-transferable.** No object type moves units between groups; there is
  no transfer verb, and a usage summary between related parties earns
  nothing. A merge of related groups (a proven affiliation) merges their
  balances; nothing else moves them.
- **Non-purchasable.** Credit arises only from serving consumers outside the
  group, countersigned by them. A payment never creates credit, and premium
  usage carries no barter credit for either party.
- **Not redeemable.** Nothing converts a balance to money or to another
  party's resources; it only lets its own group consume under the barter
  arrangement.
- **Expires.** Units older than the horizon fall out of the fold, so it
  cannot be hoarded as a store of value.
- **Per class.** Each class has its own balance; substitution between
  classes is only the governed, capped table of
  [contribution-rule.md](contribution-rule.md) §3, applied to the rule, never
  an exchange.

A currency is issued, held, transferred, exchanged and used to price things.
This balance is none of those: it is a statistic about a group's own history
that one rule reads.

## 8. Content distribution

Content-addressed objects a publisher marks public are replicated to storage
offers near their readers and served through gateways and trusted services.
Each object is addressed by its digest, so any replica verifies; placement
follows reads within the publisher's storage allocation; serving is metered
as `network.bandwidth` and `storage.object` usage of the publisher.

- **Profile.** Public objects use `replicated` ([secure-storage.md](secure-storage.md)
  §3a): 3 replicas over at least two regions, with no two replicas on one
  operator or ASN.
- **Popularity.** The replica count rises with reads, within the publisher's
  allocation: 5 at 100 reads per hour, 7 at 1,000 (first values), falling
  back after a governed quiet period. New replicas go to offers in the
  regions the reads come from.
- **Multi-source fetch.** A reader fetches blocks from several replicas at
  once and verifies each block against the object's Merkle root. While a
  replica is still filling, readers fetch the rarest block first: that replica
  serves the blocks it has checked, says which they are, and does not count as
  a replica yet.
- **Plaintext.** A trusted node may hold public content in the clear.
- **Peer choice.** A reader prefers replicas by probe-measured throughput
  (§4), latency and uptime ([reputation.md](reputation.md) §4) and by its own
  measurements, and drops a replica that returns a block that fails
  verification.

## 9. Sequence

```mermaid
sequenceDiagram
  autonumber
  participant P as Provider operator
  participant N as Provider node (custody boundary)
  participant V as Verifier
  participant D as Directory
  participant Pr as Probers (other groups)
  participant C as Consumer
  participant L as Transparency log
  P->>N: offer storage 2 TB, barter
  N->>V: evidence (fresh)
  V-->>D: capability record
  N->>D: offer-record (capacity declared)
  Pr->>N: stream challenge blocks, then challenge random blocks with a fresh nonce
  Pr->>L: probe-batch (capacity proven)
  C->>D: search offers by requirement profile
  C->>V: own appraisal of N
  C->>N: place replica (key released on evidence)
  N-->>C: usage-record (signed)
  C-->>N: countersignature
  N->>L: usage-summary (epoch)
```
