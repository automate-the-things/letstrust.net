# letstrust.net — Peering

> **Status: NORMATIVE** · Scope: rows `peering-agreements`, `data-replication`, `service-replication`, `service-failover`, `failover-drills`, `peering-posture-suspension`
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
| `mode` | Per item: `sync` (within one region: a write is acknowledged only when the peer holds it) or `async` (across regions: shipped in order, bounded lag) |
| `rpo`, `rto` | Recovery point and time objectives per item; `sync` has RPO zero |
| `placement` | Constraints at the peer: sites, jurisdictions, operators, and a requirement profile the peer's nodes must meet ([posture-search.md](posture-search.md)) |
| `keys` | Which keys the peer's environment may receive; always released by the owner's key service on the peer node's evidence, never exported in the clear |
| `arrangement` | `barter` (the peer's allocation counts in the contribution rule like any other) or `premium` with a terms reference |
| `term`, `termination` | Start, end, notice; at termination the peer returns the data or proves erasure (§6) |
| `drills` | Required failover drill interval (§5) |

Either party may hold the agreement with several peers; a three-site
arrangement is two agreements.

## 2. Data replication

| Data | Mechanism (stack, through the SDK) | Network adds |
|---|---|---|
| Objects | Object-store replication between providers with change detection and a changelog | Target placement on the peer's offer; the replication key released on the peer node's evidence; lag measured and logged per epoch |
| Block volumes | The block store's replicated provider (primary and secondary, promote and demote) | As objects; promotion only by the failover rule (§4) |
| Databases (a cell or a tenant's databases) | Continuous shipping of the database's changes to an asynchronous replica in the peer's cluster, or for `sync` a cell whose voters span both peers' confidential nodes in one region | The peer's nodes must hold `cell-host`; the tenant's log key released only on evidence |

All data crosses as ciphertext under keys the owner's key service releases
to the peer's attested environment; the peer operator never holds a key in
the clear.

## 3. Trusted-service replication

A trusted service is a unit with a signed policy, a measured launch and key
release on evidence. Replicating it means: the same signed policy and image
digest are registered at the peer's site; a standby unit is launched (warm)
or prepared (cold) on a node that meets the agreement's placement profile; it
receives its keys only after its own appraisal; its data comes from §2.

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
  H->>L: failover-decision (signed by health quorum)
  L-->>A: fencing token epoch n+1 (A fenced)
  B->>L: promote with token n+1
  B->>B: promote replicas, start service
  Note over A,B: A may write again only with a newer token
```

- **Decision.** Automatic failover needs a health quorum: a majority of
  assigned probers from other related groups reporting the primary failed for
  a governed time, or a signed manual decision by the owner's administrator
  threshold. The decision is a logged `failover-decision`.
- **Fencing.** Every write path carries a fencing token (an epoch number
  issued with the decision). Storage and databases refuse writes with an older
  token, so a primary that comes back cannot write: no split brain.
- **Split brain.** With both sides alive and partitioned, only the side
  holding the newest token writes; a side that cannot reach the log to learn
  the token stops writing after the governed lease (fail closed).
- **Failback** is a planned failover in the other direction, after the old
  primary has caught up.

## 5. Drills

A drill is a planned failover and failback on a named item, logged as a
`failover-drill` entry with start, end, measured RPO and RTO and the outcome.
An agreement whose drill interval passes without a passing drill is shown as
`untested` in search and to both parties. Drills are verifiable: the log
holds the decision, the token, the promotion and the lag figures.

## 6. Termination

At the end of the term or on notice, the peer either returns the data (a
replication run back to the owner, confirmed by the owner's countersignature)
or proves erasure: the keys released to its environment are revoked and the
environment's measured erasure routine signs a statement; since the data was
only ever ciphertext under the owner's keys, key revocation renders it
unreadable whatever the peer keeps.

## 7. Posture drift

If a peer node's verdict fails, its capability record goes void, or it stops
meeting the agreement's placement profile, replication to it is suspended at
the checkpoint that shows it: no new key release, no new data, the standby is
not promotable. The owner is notified; placement picks another node of the
peer that meets the profile, or the agreement is shown `degraded`. A peer
whose nodes never return to compliance within the governed window is an
agreement breach, a dispute input to reputation.

## 8. Peering as an exfiltration channel

Peering moves data, so it is guarded: only the owner's administrator
threshold signs an agreement; the scope is explicit and logged as a digest;
keys move only to attested environments; every replication stream is metered
and visible to the owner; an agreement cannot name a destination outside the
network.
