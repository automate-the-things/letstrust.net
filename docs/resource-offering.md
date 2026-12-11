# letstrust.net — Resource offering

> **Status: NORMATIVE** · Scope: rows `resource-class-registry`, `offer-records`, `capacity-proofs`, `resource-metering`, `storage-offering`, `compute-offering`, `gpu-offering`, `network-offering`, `barter-arrangement`, `premium-arrangement`, `content-distribution`
> Conflicts with this document are defects. Fix them here first.
> Any member offers resources to the network. Capacity is proven, never asserted; use is metered by signed usage records; the arrangement is barter (resource for resource) or premium (paid).

---

## 1. Resource classes

One extensible registry of resource classes, a governed list. Each class
names its unit, its metering dimensions, how capacity is proven and which
node classes may offer it ([computing-classes.md](computing-classes.md)).

| Class | Unit of capacity | Metered as | Proven by | Offered by |
|---|---|---|---|---|
| `storage.object` | Byte | Byte-months stored, bytes read and written | Placement-backed storage challenges (§4) | Trusted or confidential nodes (ciphertext only on trusted) |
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
| `site`, `jurisdiction` | `declared` | The operator; contradictions flagged by probes |
| `posture` | Each claim with its class | The node's manifest head |
| `arrangements` | — | `barter`, `premium`, or both, with the premium terms reference |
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
  least two sites, as the consumer's redundancy setting asks.
- **Proven capacity only.** A node is a candidate only for capacity its
  current proofs cover.

## 4. Capacity proofs

| Class | Proof |
|---|---|
| Storage | **Placement-backed.** Unused offered capacity is filled, at a governed fill ratio, with challenge blocks the network writes (pseudo-random, derived from a seed the assigned probers release only at challenge time); each epoch the assigned probers challenge random blocks and random real replicas for a keyed digest with a deadline. Real replicas replace challenge blocks as consumers place data, so proven capacity is capacity the network has actually written to and read back **[new; confirm the fill ratio's write cost in the stage 0 load tests]** |
| Compute, container | A probe launches a small measured unit through the node's placement interface, checks its manifest and a timed workload, then removes it |
| GPU | As compute, with a measured kernel on the GPU and, for `gpu-confidential`, the GPU's report bound to the VM's |
| Bandwidth, ingress | Throughput and connection probes from assigned probers of other related groups; median of `k` |
| Address | Reachability from assigned probers |

A failed proof lowers `capacity_proven` at once, feeds reputation's
delivered-versus-stated component and the contribution rule.

## 5. Metering

Every allocation is metered by usage records ([reputation.md](reputation.md) §3):
signed by the provider node, countersigned by the consumer, per class and
dimension, chained, proved in a verifiable log; per epoch a usage summary per
pair is logged unless the consumer declines (a declined summary earns the
provider no barter credit and no reputation).

## 6. Arrangements

| Arrangement | What the consumer gives | What the network records | State |
|---|---|---|---|
| **Barter** | Proven capacity and served usage of its own ([contribution-rule.md](contribution-rule.md)) | The contribution balance, a fold of the log (§7) | Built whole |
| **Premium** | Money, paid through the payment service under the provider's terms | `payout-reference` entries for each settled period; no price in any usage record | Built to the payment seam with a conformance test; Dev complete, externally blocked on the payment service and its terms ([funded-features.md](funded-features.md) §8) |

A provider states which arrangements an offer accepts. A consumer may mix
them per allocation.

## 7. The contribution balance is not a token

The barter balance is a number the network derives; nobody holds it.

- **Definition.** For a related group `g`, a resource class `c` and a
  checkpoint `t`: `served(g, c, t)` is the sum of units in usage summaries in
  which `g` was the provider and the consumer was outside `g`, over the
  balance horizon (first value 12 months) before `t`; `consumed(g, c, t)` is
  the same with `g` as the consumer. The balance is
  `served(g, c, t) − consumed(g, c, t)`, in that class's unit.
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
  Pr->>N: fill challenge blocks, challenge random blocks
  Pr->>L: probe-batch (capacity proven)
  C->>D: search offers by requirement profile
  C->>V: own appraisal of N
  C->>N: place replica (key released on evidence)
  N-->>C: usage-record (signed)
  C-->>N: countersignature
  N->>L: usage-summary (epoch)
```
