# letstrust.net — Roles

> **Status: NORMATIVE** · Scope: rows `roles`, `workload-host-role`, `reputation-gates`
> Conflicts with this document are defects. Fix them here first.

---

## 1. Roles

| Role | Does | Granted by | Minimum score (first value) | Hardware |
|---|---|---|---|---|
| Directory node | Holds and routes directory records | Rule | node 0.3 | Any qualifying class |
| Index node | Builds the search index | Rule | node 0.5 | Any qualifying class |
| Prober | Probes assigned nodes ([reputation.md](reputation.md) §4) | Rule | node 0.5, operator 0.5 | Any qualifying class; key under the custody rule |
| Publisher | Computes and signs score snapshots and ballot outcomes | Rule | node 0.7, operator 0.7 | Custody rule |
| Workload host | Runs other parties' units | Rule | node 0.5 | Confidential class (`sev-snp`, `tdx`) with the governed node-image measurement |
| Cell host | Holds tenant cell replicas (P2P mode) | Rule | node 0.7 | Confidential class |
| Verifier | Countersigns listings | Seat | verifier 0.7 | Custody rule |
| Gateway | Serves first contact on the anycast address | Seat | operator 0.8 | Custody rule |
| Log node | Holds the transparency log's Raft group | Seat | operator 0.8 | Custody rule |
| Co-signer | Co-signs log checkpoints | Seat | operator 0.7 | Custody rule |
| CA issuer | Holds a network CA key | Seat | operator 0.9 | Custody rule |
| Security council | Quarantines trust roots ([trust-roots.md](trust-roots.md) §5) | Seat (five) | operator 0.8 | Custody rule; five different related groups |

- **Rule roles.** A governed rule per role: qualifying class, custody class,
  measurement, minimum score, launch stage. A node that meets the rule holds
  the role; no vote per node.
- **Before the first score snapshot.** Minimum scores, electorate floors and
  quota tiers read the counted score snapshot. Until the first one counts, the
  genesis values apply: every subject is at the floor and the floors are set
  so that stage 0 can run.
- **Seat roles.** A `seat` ballot grants each holder by name, up to the seat
  count on the governed list. At stages 0 and 1 the seats are held by
  letstrust.net ([launch-stages.md](launch-stages.md)).
- **Lapse.** A rule role lapses the moment its node stops meeting the rule. A
  seat lapses with the node's admission, by a `seat` ballot, or by rule for a
  proven fault (a wrong snapshot or outcome, a false countersignature, three
  unratified quarantines).

## 2. Enforcement

The owner of each capability refuses a node without the role; the network
agent reading a role is never the only check.

| Role | Refused by |
|---|---|
| Workload host | The stack's placement engine, reading the capability-record labels and the role list |
| Cell host | The stack's serving-set placement |
| Gateway | `gatewayd`'s origination, which announces only with a valid `announce-permit` ([ingress.md](ingress.md) §3) |
| Log node, co-signer, CA issuer | The stack's log and CA configuration, set from the seat list |
| Directory, index, prober, publisher, Verifier countersignature | Every receiving node of the network agent |

## 3. Workload host

A node holds the role only with a confidential class and the governed
measurement read from its current capability record, and the minimum score.
It lapses at once on a failed or stale verdict. No other party's unit is
placed on a node without it, and a consumer's own Verifier appraises the node
before any key is released.

## 4. Custody rule

A role key (publisher, gateway referral key, log signing key, co-signer key,
CA key, council key) qualifies only if it is used inside a custody boundary
(a confidential VM, a TPM under a measurement-bound policy, an HSM, a secure
element) that releases it only to the governed measurement. Privileged nodes
run a sealed, measured image with no operator shell.
