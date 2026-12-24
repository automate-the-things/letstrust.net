# letstrust.net — Roles

> **Status: NORMATIVE** · Scope: rows `roles`, `pool-selection`, `pool-failover`, `pool-monitoring`, `log-sequencer`, `trusted-host-role`, `confidential-host-role`, `cell-host-role`, `cross-provider-placement`, `reputation-gates`
> Conflicts with this document are defects. Fix them here first.

---

## 1. Roles

| Role | Does | Granted by | Minimum score (first value) | Hardware | Reachability |
|---|---|---|---|---|---|
| Directory node | Holds and routes directory records | Rule | node 0.3 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Index node | Builds the search index | Rule | node 0.5 | Any qualifying class | — |
| Prober | Probes and capacity challenges ([reputation.md](reputation.md) §4) | Rule | node 0.5, operator 0.5 | Any qualifying class; key under the custody rule | A listed endpoint reachable by probes of other related groups |
| Storage host | Holds other parties' ciphertext replicas | Rule | node 0.3 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Network host | Offers bandwidth, ingress, addresses, relays | Rule | node 0.3 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Trusted host | Runs other parties' `trusted` units | Rule | node 0.5 | Trusted or confidential class, governed measurement | A listed endpoint reachable by probes of other related groups |
| Confidential host | Runs other parties' `confidential` units and trusted services | Rule | node 0.5 | Confidential class (`sev-snp`, `tdx`, `cca`), governed measurement, debug off | A listed endpoint reachable by probes of other related groups |
| Secure-world host | Runs other parties' `secure-world` applications ([computing-classes.md](computing-classes.md) §3) | Rule | node 0.5 | `trustzone`, governed measurement | — |
| Cell host | Holds tenant cell replicas | Rule | node 0.7 | Confidential class | A listed endpoint reachable by probes of other related groups, and an IPv6 path ([ingress.md](ingress.md) §6) |
| GPU host | Offers GPUs | Rule | node 0.5 | `gpu-confidential` or `gpu-trusted` ([computing-classes.md](computing-classes.md) §4) | — |
| Relay | Forwards secure-storage traffic obliviously ([secure-storage.md](secure-storage.md) §6) | Rule | node 0.5 | Any qualifying class | A listed endpoint reachable by probes of other related groups |
| Panel member | Serves on dispute panels when drawn ([disputes.md](disputes.md) §5) | Rule, by opting in | member 0.8; account age 90 days | A hardware authenticator for every verdict | — |
| Publisher | Computes score snapshots, ballot outcomes and pool rosters and signs its own entry of each, which count at the publisher threshold | Pool (§6) | node 0.7, operator 0.7 | Custody rule | — |
| Token issuer | Issues blinded secure-storage tokens against members' obligations, at a threshold | Pool (§6) | operator 0.8 | Custody rule | — |
| Verifier | Countersigns listings | Pool (§6) | verifier 0.7 | Custody rule | — |
| Gateway | Serves first contact on the anycast address | Pool per region (§10) | operator 0.8 | Custody rule | — |
| Log node | Replicates and verifies the transparency log; a drawn sequencer committee orders it (§9) | Pool (§6) | operator 0.8 | Custody rule | — |
| Co-signer | Co-signs log checkpoints | Pool (§6) | operator 0.7 | Custody rule | — |
| CA pool member | Holds an ML-DSA-87 member key and FROST shares of the pool's issuing and recovery keys ([admission.md](admission.md) §6) | Pool (§6) | operator 0.9; 180 days admitted, 95 % uptime ([admission.md](admission.md) §7) | Custody rule; a discrete TPM 2.0 or a confidential class **[confirm]** | — |
| Security council | Quarantines trust roots and measurements ([trust-roots.md](trust-roots.md) §5, [voting.md](voting.md) §7) | `seat` ballot (five) | operator 0.8 | Custody rule; five related groups | — |

- **Rule roles.** A governed rule per role: qualifying class, custody class,
  measurement, minimum score, reachability. A node that meets the rule holds
  the role; no vote per node.
- **Pool roles.** Every threshold or capacity role above marked "Pool" is a
  percentage-sized pool drawn by a VRF (§5, §6). No ballot grants a pool seat
  by name. A ballot can remove a member and bar it for a term
  ([voting.md](voting.md) §7); a dispute outcome can do the same
  ([disputes.md](disputes.md)).
- **Security council.** The council is the one elected body: five members of
  five related groups, granted and removed by `seat` ballots
  ([voting.md](voting.md) §8).
- **Before the first score snapshot.** Minimum scores, electorate floors and
  quota tiers read the counted score snapshot. Until the first one counts,
  the genesis values apply: every subject is at the floor and the floors are
  set so the network can run.
- **Bootstrap holders.** While `round(p × N)` is below a pool's floor, the
  genesis document names the bootstrap holders of that pool; the phases by
  node count and the hand-over to drawn pools are in
  [launch-stages.md](launch-stages.md) §4.
- **Trust-root diversity.** No one trust root ends the admission chains of
  `n − t` or more members of any threshold pool (CA pool, co-signer,
  publisher, token issuer, sequencer committee) or of the council; a draw or
  `seat` outcome that would break this is refused.
- **Suspension.** A pool seat is suspended, not lapsed, while its node is
  suspended, and resumes on `admission-reinstated`
  ([admission.md](admission.md) §3) if the term has not ended; a standby
  fills it meanwhile. One exception: a co-signer whose node is suspended by a
  quarantine of its own trust root keeps signing checkpoints until the
  `quarantine-ratify` outcome counts ([trust-roots.md](trust-roots.md) §5).
- **Lapse.** A rule role lapses the moment its node stops meeting the rule,
  or by rule for repeated missed duties ([voting.md](voting.md) §6). A pool
  seat lapses on `admission-revoked`, by a `seat` removal ballot, by a
  dispute outcome, by a measurement quarantine of its node's measurement
  ([voting.md](voting.md) §7), by missed duties (§11), or by rule for a
  proven fault (a wrong snapshot, outcome or roster, a false
  countersignature, a co-signer signature on two inconsistent checkpoints,
  an invalid threshold share, three unratified quarantines; the CA pool's
  proven faults are listed in [admission.md](admission.md) §6.7). Proven
  faults carry the reputation penalties of [reputation.md](reputation.md) §8.
- **Lapse grace.** A rule role that lapses keeps a role-lapse grace of 1
  epoch **[confirm]** to finish in-flight work, taking no new work; there is
  no grace for a failed or stale verdict or a quarantined root
  ([resource-offering.md](resource-offering.md) §3a).

## 2. Enforcement

The component behind each capability refuses a node without the role; the
network agent reading a role is never the only check.

| Role | Refused by |
|---|---|
| Trusted, confidential, secure-world, GPU host | The stack's placement engine, reading the capability-record labels, the workload class and the role list |
| Storage host | The stack's object and block placement through the same labels |
| Cell host | The stack's serving-set placement |
| Gateway | `gatewayd`'s origination, which announces only with a valid `announce-permit` ([ingress.md](ingress.md) §3) |
| Log node, sequencer, co-signer, CA pool member | The stack's log and CA configuration, set from the counted `pool-roster` and `pool-change` entries |
| Token issuer | `anonymous-storage-capabilities` issuance, from the counted `pool-roster` |
| Directory, index, prober, publisher, Verifier countersignature | Every receiving node of the network agent |

## 3. Hosting rules

- A `confidential` unit is placed only on a `confidential-host` node; a
  `trusted` unit on a `trusted-host` or `confidential-host` node; a unit's
  class is `confidential` unless its requirement profile names `trusted`
  ([computing-classes.md](computing-classes.md) §3).
- Every hosting role lapses at once on a failed or stale verdict.
- A consumer's own Verifier appraises the node before any key is released.

## 4. Custody rule

A role key (publisher, which also signs `announce-permit`
([ingress.md](ingress.md) §3); Verifier countersigning key; prober; token
issuer; gateway referral key; gateway zone-signing keys; log signing key; co-signer key; CA pool member
key and its FROST shares; pool VRF key; council key; image-signer key; and
every key of the genesis or current key set) qualifies only if it is used
inside a custody boundary (a confidential VM, a TPM under a
measurement-bound policy **[confirm]**, an HSM, a secure element) that
releases it only to a measurement on the governed measurement list.
Privileged nodes run a sealed, measured image with no operator shell.

- **Proof of custody.** A role key is registered by key-attestation evidence
  from its custody boundary (TPM key certification under a measurement-bound
  policy, confidential-VM report data, or HSM attestation), appraised by an
  admitted Verifier and carried as `role_keys` (digest, custody class, class
  `measured` or `verified`) in the holder node's capability record
  ([claims.md](claims.md) §3). A pool roster names each member's key digest.
  Every enforcement point in §2 refuses a signature whose key is absent from
  the signer's current capability record.
- **Upgrades.** A role key's release policy names the governed measurement
  list, not one measurement. When a holder's measurement is retired, the key
  is rotated (for a CA pool member, a new member key registered by a
  `ca-ceremony` `member-key` entry and a reshare,
  [admission.md](admission.md) §6) by a logged ceremony before the
  retirement window ends, and the new public key replaces the old in the
  roster at that checkpoint. After the retirement the old key signs nothing.
- **Compromise.** A holder replaces a role key with a `role-key-change`
  entry signed by its operator's administrators, logged and effective at
  its checkpoint. Signatures by the old key after that checkpoint are
  refused; the custody rule limits extraction in the first place.

## 5. Pool values

Every value here is governed, changed only by `rule-change` within the
bounds below, and part of the `network-genesis` input. A pool's size at a
draw is

`n = clamp(round(p × N), floor, cap)`

where N is the number of nodes admitted at the draw checkpoint (§6). The
signing threshold is `t = ceil(2n/3)` for every threshold pool; the log's
sequencer committee keeps its own Raft majority (§9). `f` is the number of
faulty members a pool tolerates, `floor((n − 1) / 3)`.

| Pool role | p | Floor | Cap | Threshold `t` | Minimum tenure | Minimum uptime | Standby |
|---|---|---|---|---|---|---|---|
| CA pool member | By network size (below) | 20 | 200 per regional pool | `ceil(2n/3)` | 180 days | 95 % | 20 % of `n` |
| Co-signer | 0.5 % **[confirm]** | 7 | 31 **[confirm]** | `ceil(2n/3)`, and `2t − n > f` | 120 days | 99 % **[confirm]** | 20 % of `n` |
| Log node | 0.5 % **[confirm]** | 5 | 200 **[confirm]** | Sequencer committee: Raft majority of 5 | 120 days | 99 % **[confirm]** | 20 % of `n` |
| Publisher | 0.5 % **[confirm]** | 7 **[confirm]** | 64 **[confirm]** | `ceil(2n/3)`, of distinct related groups | 90 days | 95 % **[confirm]** | 20 % of `n` |
| Token issuer | 0.2 % **[confirm]** | 3 | 31 **[confirm]** | `ceil(2n/3)` | 90 days | 99 % **[confirm]** | 20 % of `n` |
| Verifier | 1 % **[confirm]** | 7 | 500 **[confirm]** | — | 90 days | 95 % **[confirm]** | 20 % of `n` |
| Gateway | 1 % of each region's nodes **[confirm]** | 4 network-wide, 2 per served region **[confirm]** | 20,000 network-wide **[confirm]** | — | 60 days | 95 %; 99.5 % on probation | 20 % of `n` |
| Security council | Elected, five seats | — | — | 3 of 5 | — | — | — |

Standby sets round up and hold at least one node; the CA standby set holds
at least 10 when the pool is at its cap.

CA pool p by network size, with 10 % hysteresis on N at each boundary so a
network near a boundary does not flip between values:

| N | Below 10K | 10K–100K | 100K–1M | 1M–10M | 10M–100M | 100M–1B | Above 1B |
|---|---|---|---|---|---|---|---|
| p | 5 % | 2 % | 1 % | 0.5 % | 0.1 % | 0.05 % | 0.01 % |

From 100M admitted nodes the CA pool splits into regional pools
([admission.md](admission.md) §6.1).

Shared pool values:

| Value | First value | Bounds |
|---|---|---|
| Membership epoch | 30 days | 7–90 days |
| Term limit | 2 consecutive epochs | 1–6 epochs |
| Cooldown after a term | 1 epoch | 1–6 epochs |
| Probation | 1 epoch as a standby | 1–3 epochs |
| Unscheduled turnover per epoch | 10 % of `n` (§6) | 5–25 % |
| Pool size step per epoch | 10 % of `n` toward the target | 5–25 % |
| Standby set | 20 % of `n` | 10–50 % |
| Ticket window after the draw checkpoint | 24 hours **[confirm]** | 6–72 hours |
| Health check interval | 5 minutes | 1–15 minutes |
| Failure detection | 15 minutes | 5–60 minutes |
| Recovery target below `t` | 1 hour | 15 minutes – 6 hours |
| Outage period before an emergency pool change | 24 hours **[confirm]** | 6–72 hours |
| Critical pools one related group may sit in at once | 2 **[confirm]** | 1–3 |

Bounds on the per-role values:

| Value | Bounds |
|---|---|
| p | Half to twice the first value |
| Floor | Never below the first value; co-signer floor never below 4 |
| Cap | Half to four times the first value |
| Threshold | Never below `ceil(2n/3)`; co-signers always meet `2t − n > f` |
| Minimum tenure | Half to twice the first value |
| Minimum uptime | 90–99.9 % |

The threshold rule and the trust-root rule (§1) are invariants: no
`rule-change` or `ballot-kind-change` crosses them. A bound changes only by
`ballot-kind-change` ([voting.md](voting.md) §8).

## 6. Selection and rotation

- **Eligibility.** A node is eligible for a pool when, at the draw
  checkpoint, it meets the role's minimum score (§1), minimum tenure and
  uptime (§5) under the tenure rule ([reputation.md](reputation.md) §5),
  the hardware and custody rule (§1, §4), declares a candidacy for the role
  in its capability record, holds a VRF key registered at least one epoch
  earlier, is not in cooldown, holds no active ban
  ([reputation.md](reputation.md) §8), is not in a migration probation
  ([admission.md](admission.md) §3.1), and is not barred by a `seat` or
  dispute outcome.
- **Draw checkpoint.** Each membership epoch begins at the first co-signed
  checkpoint after the epoch boundary. Its root is the draw seed for every
  pool of that epoch.
- **Tickets.** Within the ticket window each candidate appends a
  `pool-ticket` entry: its ECVRF output and proof (RFC 9381) over
  `draw seed ‖ role ‖ epoch`, under its VRF key. A ticket is valid only with
  a valid proof; a candidate cannot choose its output, and no one learns it
  before the draw checkpoint is co-signed. Lower outputs rank first.
- **Roster.** After the ticket window the publishers compute the draw from
  the log and append one `pool-roster` per role (active members, standbys,
  ranked succession, key digests), counted at the publisher threshold like a
  score snapshot ([reputation.md](reputation.md) §5). The draw is
  deterministic: any node recomputes it from the log and refuses a roster
  that differs. A roster takes effect at the next checkpoint.
- **Draw order.** Members inside their term keep their seats. Vacancies go to
  standbys that finished a clean probation epoch, in VRF rank order. New
  candidates enter the standby set in rank order. A candidate whose seat
  would break a diversity cap (§7) is skipped for the next one; a skipped
  candidate keeps its rank for the standby set if it fits there.
- **Pipeline.** Standby (probation, one epoch) → active (at most two
  consecutive epochs) → cooldown (one epoch) → eligible again. A member that
  fails a duty or uptime check during probation restarts probation.
- **Turnover.** Term ends are staggered at the first draws so that a
  scheduled share of each pool ends its term each epoch. Unscheduled changes
  (lapses, removals, size steps) are capped at 10 % of `n` per epoch. A
  change past the cap still proceeds when failover needs it (§8), and it
  raises the turnover alarm (§11) **[confirm]**.
- **Size.** `n` is recomputed at each draw and moves toward its target by at
  most the size step (§5). A pool shrinks by ending terms first, never by
  removing a member mid-term.
- **Cross-role cap.** One related group sits in at most two critical pools at
  once (CA pool, co-signer, sequencer committee, publisher, council). A draw
  that would place it in a third skips it. The same entity found in three or
  more critical roles by any route raises the concentration alarm (§11).
- **Grinding.** The draw seed is a co-signed checkpoint root fixed by time,
  VRF keys are fixed an epoch earlier, and the sequencer committee that
  orders the checkpoint is itself drawn and capped (§9). A biased seed
  would need a sequencer majority and the co-signers' threshold at once
  **[confirm: whether a threshold beacon from the publisher pool replaces
  the checkpoint root as the seed]**.

## 7. Diversity caps

Every pool draw applies these caps. Each cap is a share of the pool,
rounded down, and at least 1 seat (2 seats for the manufacturer cap in pools
under 10).

| Cap | First value | Bounds |
|---|---|---|
| Related group (operator) | ≤ 5 % | 1–10 % |
| ASN | ≤ 15 % | 5–25 % |
| /24 (IPv4) or /48 (IPv6) | ≤ 3 % | 1–10 % |
| Country | ≤ 15 % | 5–25 % |
| Organization | ≤ 5 %, verified by a DNS proof | 1–10 % |
| TPM or chip manufacturer | ≤ 30 %, with at least 3 manufacturers | 20–40 %; at least 3 |
| Trust root | Fewer than `n − t` (§1) | Invariant |

- **Inputs.** ASN, prefix and country come from the node's measured
  endpoints and the probes of [reputation.md](reputation.md) §4; the
  manufacturer and model come from the admission evidence; the organization
  is a domain the operator proves by a DNS record naming its operator
  identity **[confirm]**. Undeclared organizations count as their related
  group. The organization cap counts every related group linked to one
  organization, and keeps counting a link for the cap memory period after it
  ends ([federation.md](federation.md) §2.3).
- **Short pools.** If the eligible set cannot fill a pool within the caps,
  the seats stay vacant; the caps are never relaxed by the draw. A pool held
  below `t` this way follows §8.
- **Bootstrap holders.** Genesis holders are exempt from the caps until the
  pool's first draw and count as one related group.
- **Routing contacts.** The same caps, scaled, apply to the contacts of every
  routing bucket and to the whole routing table ([directory.md](directory.md) §3.1,
  [ddos-protection.md](ddos-protection.md) §5.4).

## 8. Standby and failover

- **Standbys.** Each pool keeps a ranked standby set (§5). Standbys hold
  registered role keys, follow the log, and for the CA pool hold refreshed
  recovery shares ([admission.md](admission.md) §6.3). The standby set is
  redrawn each epoch with the roster.
- **Health.** Each member answers a heartbeat at the health-check interval;
  pool health is the share of active members that answered within the
  failure-detection window.
- **Duty lapse.** A member that misses its duty count (§11) lapses at the
  next checkpoint. The publishers append a `pool-change` entry that lapses
  it and promotes the first standby in rank order.

| Health | Action |
|---|---|
| At least `t` + 10 % of `n` | Normal; duty lapses promote one standby each |
| Below `t` + 10 % of `n` | Standbys are promoted at once until health is back above the mark |
| Below `t` | Emergency reshare or DKG with the promoted standbys, within the recovery target (CA pool: [admission.md](admission.md) §6.8; log: §9) |

Recovery levels, for every threshold pool:

| Level | Trigger | Action |
|---|---|---|
| 1. Retry and fallback | A ceremony or signing round fails 5 times within 15 minutes | The previous key or group keeps serving within its governed extension; the round retries with the reachable members |
| 2. Emergency reshare or DKG | Health below `t`, or 3 consecutive failed sessions within 72 hours | Standbys promoted; an emergency reshare from at least `t` reachable holders, otherwise a new DKG with the promoted standbys |
| 3. Emergency pool change | `t` not regained within the outage period, or more than 50 % of the pool excluded for proven faults within 24 hours | The genesis key set signs an `emergency-pool` entry naming a membership drawn by the VRF over the latest co-signed checkpoint from the eligible nodes; it names no member by choice. A `pool-change-ratify` ballot ratifies it afterwards ([voting.md](voting.md) §8) |
| 4. Partition | The pool's threshold is unreachable for 1 hour while more than a third of known nodes are unreachable | The minority side changes no pool and draws nothing, because draws need a co-signed checkpoint; the pool resumes on the side holding `t` when the partition heals |

- **Ratification.** If the `pool-change-ratify` ballot fails, the emergency
  membership serves until a fresh draw at the next checkpoint replaces it,
  and the genesis key set's emergency use is recorded against it
  ([trust-roots.md](trust-roots.md) §10).
- **Regional failover.** A regional pool that misses its duty 3 times in a
  row hands its duty to the adjacent region's pool until it recovers (CA:
  [admission.md](admission.md) §6.1; gateways: §10).

## 9. Log nodes and the sequencer committee

- **Log pool.** Every log-pool member holds a full replica, verifies every
  entry and every checkpoint against the entries it holds, and serves reads
  and proofs. A log node that finds an inconsistency publishes the evidence;
  co-signers then refuse the checkpoint ([architecture.md](architecture.md)
  §8a).
- **Sequencer committee.** Each sequencer term (first value 1 day
  **[confirm]**, bounds 1 hour – 7 days) a committee of 5 (bounds 5–9, odd)
  is drawn by the VRF from the active log pool, seeded by the term's first
  co-signed checkpoint, under the caps of §7. The committee runs Raft among
  its members: the leader orders entries and proposes checkpoints, and a
  majority commits them.
- **Security.** Ordering is all the committee does. A checkpoint counts only
  with the co-signers' threshold, every log node verifies it, and a
  co-signer signs only a checkpoint consistent with every one it signed
  before. A committee can delay entries for at most its term; an entry not
  included within the governed inclusion bound (first value 10 minutes
  **[confirm]**) while its author holds a submission receipt counts as a
  missed duty for the leader.
- **Slow leader.** A leader whose P99 append latency stays above 2 seconds
  for 15 minutes **[confirm]** hands leadership to another committee member.
- **Succession.** If the committee loses its majority for the
  failure-detection window, the next log nodes in the term's VRF ranking form
  a new committee. It starts from the last co-signed checkpoint; uncounted
  entries are resubmitted by their authors.

## 10. Gateway pool

- **Per region.** Each served region draws its own gateway pool:
  `n_region = clamp(round(p × N_region), regional floor, regional cap)`, and
  the sum stays within the network-wide cap (§5). The pool grows with the
  network; the design targets 10,000 or more gateways at full scale.
- **Extra caps.** On top of §7: at most 50 gateways per ASN, at most 5 per
  /24 or /48, at most 25 % per TPM manufacturer, at most 20 % of the
  network-wide pool in one region.
- **Steering.** A client chooses first contact among gateways of at least
  three regions. No gateway operator carries more than 15 % of a region's
  first-contact traffic; a gateway over the share is steered down by its
  `announce-permit` weight ([ingress.md](ingress.md) §3).
- **Failover.** A region below its floor borrows from the adjacent region's
  pool and its standbys until a draw fills it.
- **Client selection, canaries and drain** are in
  [ingress.md](ingress.md) §7 to §9. Gateway pool members also serve the
  browser gateway API under its service rule
  ([browser-gateway.md](browser-gateway.md) §2) and the network zone's DNS
  ([dns.md](dns.md) §4).

## 11. Duty metrics and monitoring

The publishers log each pool member's duty metrics every epoch: signatures
or duties given, missed and late, and anomalies. They feed the availability
input of the score ([reputation.md](reputation.md) §3).

| Pool role | Duty | Lapse after (first value) **[confirm]** |
|---|---|---|
| CA pool member | DKG, rotation, refresh and reshare participation; batch-root signatures | 3 missed rotations or batches in 30 days |
| Co-signer | A signature on every checkpoint | More than 5 % of checkpoints missed in 7 days |
| Log node | Replica within 1 minute of the head; checkpoint verification; inclusion as leader | Replica behind for more than 1 hour, 3 times in 30 days |
| Publisher | Snapshots, outcomes, rosters and duty metrics signed | 3 missed of 30 epochs |
| Token issuer | Partial signatures on issuance requests | More than 5 % of requests missed in 7 days |
| Verifier | Assigned appraisals and countersignatures within their window | 3 missed or late in 30 days |
| Gateway | Reachable announce and first contact under the forwarding canaries ([ingress.md](ingress.md) §8) | Uptime below the minimum over 7 days, or more than 10 % of canaries dropped in one epoch |

- **Partitions.** Missed duties of a member in a region under an open
  `partition` entry do not count toward its lapse
  ([architecture.md](architecture.md) §8b.1).
- **Clocks.** A member whose clock is off by more than the clock rule's bound
  counts a missed duty ([architecture.md](architecture.md) §8c.1).

Alarms (each logged as a `pool-alarm` entry):

| Alarm | Fires on (first value) **[confirm]** |
|---|---|
| Issuance spike | Admissions or certificates per trust root, TPM manufacturer or model above 3 times their trailing 30-day mean |
| Admission spike | Admissions under one root above 3 times its trailing mean within a day |
| Correlated signing | Members of different related groups whose signing, missing and latency patterns correlate above 0.9 over 7 days (cartel detection) |
| Promotion anomaly | More than 10 promotions into pools from nodes of one related group within 7 days |
| Dormant reactivation | 3 dormant nodes of one related group re-entering candidacy within 7 days ([reputation.md](reputation.md) §6) |
| Concentration | One entity in three or more critical roles |
| Turnover | Unscheduled turnover past its cap (§6) |
| Signing latency | P99 above 2 seconds |

- **Response.** A flagged member is not promoted from standby and draws no
  new seat while the alarm stands. The council or any member may open a
  `seat` removal ballot or a dispute ([disputes.md](disputes.md)) with the
  alarm as evidence. Proven faults lapse at once (§1) with the penalties of
  [reputation.md](reputation.md) §8; an alarm alone never lapses a member.
- **Narrow quarantine.** A trust-root quarantine may name a TPM model or a
  firmware range instead of a whole root ([trust-roots.md](trust-roots.md)
  §5); the matching members lapse from every pool at once.
