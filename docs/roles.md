# letstrust.net — Roles

> **Status: NORMATIVE** · Scope: rows `roles`, `trusted-host-role`, `confidential-host-role`, `cell-host-role`, `reputation-gates`
> Conflicts with this document are defects. Fix them here first.

---

## 1. Roles

| Role | Does | Granted by | Minimum score (first value) | Hardware | Reachability |
|---|---|---|---|---|---|
| Directory node | Holds and routes directory records | Rule | node 0.3 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Index node | Builds the search index | Rule | node 0.5 | Any qualifying class | — |
| Prober | Probes and capacity challenges ([reputation.md](reputation.md) §4) | Rule | node 0.5, operator 0.5 | Any qualifying class; key under the custody rule | A listed endpoint reachable by probes of other related groups |
| Publisher | Computes and signs score snapshots and ballot outcomes | Rule | node 0.7, operator 0.7 | Custody rule | — |
| Storage host | Holds other parties' ciphertext replicas | Rule | node 0.3 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Network host | Offers bandwidth, ingress, addresses, relays | Rule | node 0.3 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Trusted host | Runs other parties' `trusted` units | Rule | node 0.5 | Trusted or confidential class, governed measurement | A listed endpoint reachable by probes of other related groups |
| Confidential host | Runs other parties' `confidential` units and trusted services | Rule | node 0.5 | Confidential class (`sev-snp`, `tdx`, `cca`), governed measurement, debug off | A listed endpoint reachable by probes of other related groups |
| Secure-world host | Runs other parties' `secure-world` applications ([computing-classes.md](computing-classes.md) §3) | Rule | node 0.5 | `trustzone`, governed measurement | — |
| Cell host | Holds tenant cell replicas | Rule | node 0.7 | Confidential class | A listed endpoint reachable by probes of other related groups, and an IPv6 path ([ingress.md](ingress.md) §6) |
| GPU host | Offers GPUs | Rule | node 0.5 | `gpu-confidential` or `gpu-trusted` ([computing-classes.md](computing-classes.md) §4) | — |
| Relay | Forwards secure-storage traffic obliviously ([secure-storage.md](secure-storage.md) §6) | Rule | node 0.5 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Token issuer | Issues blinded secure-storage tokens against members' obligations | Seat | operator 0.8 | Custody rule | — |
| Verifier | Countersigns listings | Seat | verifier 0.7 | Custody rule | — |
| Gateway | Serves first contact on the anycast address | Seat | operator 0.8 | Custody rule | — |
| Log node | Holds the transparency log's Raft group | Seat | operator 0.8 | Custody rule | — |
| Co-signer | Co-signs log checkpoints | Seat | operator 0.7 | Custody rule | — |
| CA issuer | Holds a share of the network's threshold CA key | Seat | operator 0.9 | Custody rule | — |
| Security council | Quarantines trust roots ([trust-roots.md](trust-roots.md) §5) | Seat (five) | operator 0.8 | Custody rule; five related groups | — |

- **Rule roles.** A governed rule per role: qualifying class, custody class,
  measurement, minimum score, reachability. A node that meets the rule holds
  the role; no vote per node.
- **Before the first score snapshot.** Minimum scores, electorate floors and
  quota tiers read the counted score snapshot. Until the first one counts,
  the genesis values apply: every subject is at the floor and the floors are
  set so the network can run.
- **Seat roles.** A `seat` ballot grants each holder by name, up to the seat
  count on the governed list (§5). At genesis letstrust.net holds the seats;
  which seats the live network opens to ballots, and when, is the rollout
  order of [launch-stages.md](launch-stages.md), never a limit on what is
  built **[confirm]**.
- **Seat diversity.** No one trust root ends the admission chains of more
  than `n − t` holders of any threshold seat (co-signer, log node, CA issuer,
  security council); a `seat` outcome that would break this is refused.
- **Suspension.** A seat is suspended, not lapsed, while its node is
  suspended, and resumes on `admission-reinstated`
  ([admission.md](admission.md) §3). One exception: a co-signer whose node
  is suspended by a quarantine of its own trust root keeps signing
  checkpoints until the `quarantine-ratify` outcome counts
  ([trust-roots.md](trust-roots.md) §5).
- **Lapse.** A rule role lapses the moment its node stops meeting the rule,
  or by rule for repeated missed duties ([voting.md](voting.md) §6). A seat
  lapses on `admission-revoked`, by a `seat` ballot, or by rule for a proven
  fault (a wrong snapshot or outcome, a false countersignature, a co-signer
  signature on two inconsistent checkpoints, three unratified quarantines).

## 2. Enforcement

The owner of each capability refuses a node without the role; the network
agent reading a role is never the only check.

| Role | Refused by |
|---|---|
| Trusted, confidential, secure-world, GPU host | The stack's placement engine, reading the capability-record labels, the workload class and the role list |
| Storage host | The stack's object and block placement through the same labels |
| Cell host | The stack's serving-set placement |
| Gateway | `gatewayd`'s origination, which announces only with a valid `announce-permit` ([ingress.md](ingress.md) §3) |
| Log node, co-signer, CA issuer | The stack's log and CA configuration, set from the seat list |
| Token issuer | `anonymous-storage-capabilities` issuance, from the seat list |
| Directory, index, prober, publisher, Verifier countersignature | Every receiving node of the network agent |

## 3. Hosting rules

- A `confidential` unit is placed only on a `confidential-host` node; a
  `trusted` unit on a `trusted-host` or `confidential-host` node; a unit's
  class is `confidential` unless its owner's requirement profile names
  `trusted` ([computing-classes.md](computing-classes.md) §3).
- Every hosting role lapses at once on a failed or stale verdict.
- A consumer's own Verifier appraises the node before any key is released.

## 4. Custody rule

A role key (publisher, which also signs `announce-permit`
([ingress.md](ingress.md) §3); Verifier countersigning key; prober; token
issuer; gateway referral key; log signing key; co-signer key; CA share;
council key; image-signer key; and every key of the genesis or current key
set) qualifies only if it is used inside a custody boundary (a confidential
VM, a TPM under a measurement-bound policy **[confirm]**, an HSM, a secure
element) that releases it only to a measurement on the governed measurement
list. Privileged nodes run a sealed, measured image with no operator shell.

- **Proof of custody.** A role key is registered by key-attestation evidence
  from its custody boundary (TPM key certification under a measurement-bound
  policy, confidential-VM report data, or HSM attestation), appraised by an
  admitted Verifier and carried as `role_keys` (digest, custody class, class
  `measured` or `verified`) in the holder node's capability record
  ([claims.md](claims.md) §3). A seat outcome names the key digest. Every
  enforcement point in §2 refuses a signature whose key is absent from the
  signer's current capability record.
- **Upgrades.** A role key's release policy names the governed measurement
  list, not one measurement. When a holder's measurement is retired, the key
  is rotated (for a CA-issuer seat, a new seat key registered,
  [admission.md](admission.md) §6) by a logged ceremony before the retirement window ends, and the new public
  key replaces the old in the seat list at that checkpoint. After the
  retirement the old key signs nothing.
- **Compromise.** A holder replaces a role key with a `role-key-change`
  entry signed by its operator's administrators, logged and effective at
  its checkpoint. Signatures by the old key after that checkpoint are
  refused; the custody rule limits extraction in the first place.

## 5. First values

Every value here is governed, changed only by `rule-change`, and part of the
`network-genesis` input. Co-signer counts satisfy `2t − n > f`; other
thresholds are a majority of the seats.

| Seat role | Seats `n` | Threshold `t` | Most holders on one trust root (`n − t`) |
|---|---|---|---|
| Co-signer | 7 | 5 (tolerates `f` = 2) | 2 |
| Log node | 5 | 3 (Raft majority) | 2 |
| CA issuer | 5 | 3 (issuance quorum) | 2 |
| Security council | 5 | 3 | 2 |
| Verifier | 7 | — | — |
| Gateway | 4 | — | — |
| Token issuer | 3 | — | — |
