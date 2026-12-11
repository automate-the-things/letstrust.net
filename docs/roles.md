# letstrust.net — Roles

> **Status: NORMATIVE** · Scope: rows `roles`, `trusted-host-role`, `confidential-host-role`, `cell-host-role`, `reputation-gates`
> Conflicts with this document are defects. Fix them here first.

---

## 1. Roles

| Role | Does | Granted by | Minimum score (first value) | Hardware |
|---|---|---|---|---|
| Directory node | Holds and routes directory records | Rule | node 0.3 | Any qualifying class |
| Index node | Builds the search index | Rule | node 0.5 | Any qualifying class |
| Prober | Probes and capacity challenges ([reputation.md](reputation.md) §4) | Rule | node 0.5, operator 0.5 | Any qualifying class; key under the custody rule |
| Publisher | Computes and signs score snapshots and ballot outcomes | Rule | node 0.7, operator 0.7 | Custody rule |
| Storage host | Holds other parties' ciphertext replicas | Rule | node 0.3 | Any qualifying class |
| Network host | Offers bandwidth, ingress, addresses, relays | Rule | node 0.3 | Any qualifying class |
| Trusted host | Runs other parties' `trusted` units | Rule | node 0.5 | Trusted or confidential class, governed measurement |
| Confidential host | Runs other parties' `confidential` units and trusted services | Rule | node 0.5 | Confidential class (`sev-snp`, `tdx`, `cca`), governed measurement, debug off |
| Cell host | Holds tenant cell replicas | Rule | node 0.7 | Confidential class |
| GPU host | Offers GPUs | Rule | node 0.5 | `gpu-confidential` or `gpu-trusted` ([computing-classes.md](computing-classes.md) §4) |
| Relay | Forwards secure-storage traffic obliviously ([secure-storage.md](secure-storage.md) §6) | Rule | node 0.5 | Any qualifying class |
| Token issuer | Issues blinded secure-storage tokens against members' obligations | Seat | operator 0.8 | Custody rule |
| Verifier | Countersigns listings | Seat | verifier 0.7 | Custody rule |
| Gateway | Serves first contact on the anycast address | Seat | operator 0.8 | Custody rule |
| Log node | Holds the transparency log's Raft group | Seat | operator 0.8 | Custody rule |
| Co-signer | Co-signs log checkpoints | Seat | operator 0.7 | Custody rule |
| CA issuer | Holds a share of the network's threshold CA key | Seat | operator 0.9 | Custody rule |
| Security council | Quarantines trust roots ([trust-roots.md](trust-roots.md) §5) | Seat (five) | operator 0.8 | Custody rule; five related groups |

- **Rule roles.** A governed rule per role: qualifying class, custody class,
  measurement, minimum score. A node that meets the rule holds the role; no
  vote per node.
- **Before the first score snapshot.** Minimum scores, electorate floors and
  quota tiers read the counted score snapshot. Until the first one counts,
  the genesis values apply: every subject is at the floor and the floors are
  set so the network can run.
- **Seat roles.** A `seat` ballot grants each holder by name, up to the seat
  count on the governed list. At genesis letstrust.net holds the seats; which
  seats the live network opens to ballots, and when, is the rollout order of
  [launch-stages.md](launch-stages.md), never a limit on what is built.
- **Lapse.** A rule role lapses the moment its node stops meeting the rule. A
  seat lapses with the node's admission, by a `seat` ballot, or by rule for a
  proven fault (a wrong snapshot or outcome, a false countersignature, three
  unratified quarantines).

## 2. Enforcement

The owner of each capability refuses a node without the role; the network
agent reading a role is never the only check.

| Role | Refused by |
|---|---|
| Trusted, confidential, GPU host | The stack's placement engine, reading the capability-record labels, the workload class and the role list |
| Storage host | The stack's object and block placement through the same labels |
| Cell host | The stack's serving-set placement |
| Gateway | `gatewayd`'s origination, which announces only with a valid `announce-permit` ([ingress.md](ingress.md) §3) |
| Log node, co-signer, CA issuer | The stack's log and CA configuration, set from the seat list |
| Directory, index, prober, publisher, Verifier countersignature | Every receiving node of the network agent |

## 3. Hosting rules

- A `confidential` unit is placed only on a `confidential-host` node; a
  `trusted` unit on a `trusted-host` or `confidential-host` node; a unit's
  class is `confidential` unless its owner's requirement profile names
  `trusted` ([computing-classes.md](computing-classes.md) §3).
- Every hosting role lapses at once on a failed or stale verdict.
- A consumer's own Verifier appraises the node before any key is released.

## 4. Custody rule

A role key (publisher, gateway referral key, log signing key, co-signer key,
CA share, council key) qualifies only if it is used inside a custody boundary
(a confidential VM, a TPM under a measurement-bound policy, an HSM, a secure
element) that releases it only to the governed measurement. Privileged nodes
run a sealed, measured image with no operator shell.
