# letstrust.net — Peering

> **Status: NORMATIVE** · Scope: rows `peering-agreements`, `data-replication`, `service-replication`, `service-failover`, `failover-drills`, `peering-posture-suspension`, `peering-termination`
> Conflicts with this document are defects. Fix them here first.
> Two members (tenants or providers) agree to replicate data and trusted services to each other's cells and sites for high availability and redundancy. The agreement is a signed object; replication uses the stack's replication through the platform SDK; keys move only to the peer's attested environment.

---

## 1. The agreement

Object type `peering-agreement`, signed by an administrator threshold of each
party, logged (digest public, body at level `party`).

| Field | Meaning |
|---|---|
| `parties` | The two accounts (and their related groups) |
| `scope.data` | The data sets: object buckets, block volumes, databases, by name |
| `scope.services` | The trusted services ([trusted-services.md](trusted-services.md)) to replicate, by service identity |
| `mode` | Per item: `sync` (within one region: a write is acknowledged only when the peer holds it) or `async` (across regions: shipped in order, bounded lag). Defaults to `async`; `sync` only within one region when RPO zero is asked |
| `rpo`, `rto` | Recovery point and time objectives per item; `sync` has RPO zero |
| `placement` | Constraints at the peer: sites, jurisdictions, operators, and a requirement profile the peer's nodes must meet ([posture-search.md](posture-search.md)). Peer nodes are `confidential` unless the owner's profile names `trusted`; then the trust-boundary statement is shown before signing, and §2's guarantee is replaced by "the peer operator is in the trusted base" |
| `keys` | Which keys the peer's environment may receive; always released by the owner's key service on the peer node's evidence, never exported in the clear |
| `arrangement` | `barter` (the peer's allocation counts in the contribution rule like any other) or `premium` with a terms reference |
| `term`, `termination` | Start, end, notice; at termination the peer returns the data or proves erasure (§6) |
| `drills` | Required failover drill interval (§5); defaults to 90 days |
| `recovery_shares` | Recovery shares the peer holds for the owner (holder, share commitment), for example of a root manifest key; by default any 2 of 3 holders restore it ([secure-storage.md](secure-storage.md) §8) |

Either party may hold the agreement with several peers; a three-site
arrangement is two agreements.

## 2. Data replication

| Data | Mechanism (stack, through the SDK) | Network adds |
|---|---|---|
| Objects | Object-store replication between providers with change detection and a changelog | Target placement on the peer's offer; the replication key released on the peer node's evidence; lag measured and logged per epoch |
| Block volumes | The block store's replicated provider (primary and secondary, promote and demote) | As objects; promotion only by the failover rule (§4) |
| Databases (a cell or a tenant's databases) | Continuous shipping of the database's changes to an asynchronous replica in the peer's cluster, or for `sync` a cell whose voters span both peers' confidential nodes in one region | The peer's nodes must hold `cell-host`; the tenant's log key released only on evidence; a `sync` cell has a witness (below) |

A `sync` cell has an odd voter count, with at least one voter on a node of a
third related group in the region: a witness that holds the log key on
evidence like any voter, so the surviving site keeps a quorum when the other
is lost. An agreement for `sync` without a witness placement is refused.

All data crosses as ciphertext under keys the owner's key service releases
to the peer's attested environment; the peer operator never holds a key in
the clear (unless the agreement names `trusted` nodes, §1 `placement`).

## 3. Trusted-service replication

A trusted service is a unit with a signed policy, a measured launch and key
release on evidence. Replicating it means: the same signed policy and image
digest are registered at the peer's site; a standby unit is launched (warm)
or prepared (cold) on a node that meets the agreement's placement profile; it
receives its keys only after its own appraisal; its data comes from §2.
A new signed policy and image digest is a new `service-record` sequence, and
standbys upgrade first.

The owner's key service must be reachable from the peer site independently
of the primary (replicated under the same agreement, or hosted elsewhere).
An agreement with a `cold` item whose key service is placed only at the
primary site is refused. Warm releases are renewed ahead of expiry.

## 4. Failover

```mermaid
sequenceDiagram
  autonumber
  participant A as Primary site (owner's cell)
  participant B as Peer site (confidential nodes)
  participant H as Health quorum (probers of other groups)
  participant K as Owner key service
  participant L as Transparency log
  A->>B: replicate data (sync or async), ciphertext
  B->>K: evidence of standby node
  K-->>B: keys released on appraisal
  H->>A: health probes fail beyond threshold
  H->>L: failover-decision with epoch n+1 (signed by health quorum)
  L-->>A: fencing token epoch n+1 (A fenced)
  B->>L: promote with token n+1
  B->>B: promote replicas, start service
  Note over A,B: A may write again only with a newer token
```

- **Decision.** Automatic failover needs a health quorum: a majority of
  assigned probers from other related groups reporting the primary failed for
  a governed time, or a signed manual decision by the owner's administrator
  threshold. The decision is a logged `failover-decision`.
- **Fencing.** Every write path carries a fencing token. The epoch is carried
  in the logged `failover-decision` (previous epoch + 1); promotion at the
  peer passes that epoch to the stack's fencing. There is no other epoch
  source. Storage and databases refuse writes with an older token, so a
  primary that comes back cannot write: no split brain.
- **Split brain.** With both sides alive and partitioned, only the side
  holding the newest token writes. The primary holds a write lease renewed
  against the log; a side that cannot reach the log stops writing when its
  lease runs out (fail closed). The governed failover time must exceed the
  lease plus the governed clock-skew bound (the node clock rule of
  [architecture.md](architecture.md) §8c.1); an agreement that breaks this is
  refused.
- **Network partition.** A `failover-decision` is a log entry, so it is made
  only on the majority side of a network partition
  ([architecture.md](architecture.md) §8b). Probe failures toward a primary
  in a region under an open `partition` entry do not count toward the health
  quorum, so a partition alone never fails a primary over to a side that
  cannot reach it.
- **Failback** is a planned failover in the other direction. On return, the
  old primary's writes past the last shipped position are preserved as a
  sealed, owner-only export and never replayed automatically. The old primary
  resynchronises from the promoted side before any failback, and the owner
  decides from the export whether to reapply.

## 5. Drills

A drill is a planned failover and failback on a named item, logged as a
`failover-drill` entry with start, end, measured RPO and RTO and the outcome.
An agreement whose drill interval passes without a passing drill is shown as
`untested` in search and to both parties. Drills are verifiable: the log
holds the decision, the token, the promotion and the lag figures.

## 6. Termination

At the end of the term or on notice, the peer either returns the data (a
replication run back to the owner, confirmed by the owner's countersignature)
or proves erasure: the owner revokes, by scope, the keys released to its
environment, and the environment's measured erasure routine signs an
`erasure-statement`, which is logged. Revocation stops
further releases; keys already released are destroyed by the environment's
measured erasure routine, which the erasure statement attests. An owner who
does not accept that statement rotates the affected keys and re-encrypts at
the primary.

At termination a held recovery share (§1 `recovery_shares`) is erased by the
measured routine, and the owner reshares among the remaining holders.

## 7. Posture drift

If a peer node's verdict fails, its capability record goes void, or it stops
meeting the agreement's placement profile, replication to it is suspended at
the checkpoint that shows it: no new key release, no new data, the standby is
not promotable. The owner is notified; placement picks another node of the
peer that meets the profile, or the agreement is shown `degraded`. A peer
whose nodes never return to compliance within the governed window is in
breach of the agreement. The owner raises a `complaint` ballot with subject
`peering-breach` ([voting.md](voting.md) §8); its outcome appends a
`dispute-outcome`, an input to reputation.

## 8. Peering as an exfiltration channel

Peering moves data, so it is guarded: an agreement needs the administrator
thresholds of both parties, the owner's included; the scope is explicit and logged as a digest;
keys move only to attested environments; every replication stream is metered
and visible to the owner; an agreement cannot name a destination outside the
network.
