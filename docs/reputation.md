# letstrust.net — Reputation

> **Status: NORMATIVE** · Scope: rows `probes`, `reputation-score`, `score-snapshots`, `reputation-anti-gaming`, `reputation-gates`, `reputation-appeals`, `reputation-privacy`
> Conflicts with this document are defects. Fix them here first.
> There is no opaque score. Reputation is a deterministic function of signed, logged evidence at a checkpoint, under a versioned rule set that is itself a governed list. Anyone recomputes it.

---

## 1. What is scored

| Subject | Score | Main evidence |
|---|---|---|
| Node | `node` in [0, 1] | Its verdicts, probes, tenure, delivered capability |
| Operator (provider) | `operator` in [0, 1] | Over all its nodes, plus usage, disputes and delistings |
| Verifier | `verifier` in [0, 1] | Countersigned heads later shown false, agreement with independent appraisals, availability |
| Peer | `peer` in [0, 1] | Drills passed, RPO and RTO met, drift breaches |
| Developer | `developer` in [0, 1] | Accepted deliveries, abandoned claims, disputes ([funded-features.md](funded-features.md)) |
| Account (as a voter or proposer) | `member` in [0, 1] | Account age, its role scores, outcomes of ballots it proposed, upheld complaints against it |

Each score carries the checkpoint and the rule-set version it was computed at,
and its components.

## 2. Principles

1. **Evidence only.** Inputs are log entries. Nothing a party states about
   itself, and no party vouching for another, is an input.
2. **Exact recomputation.** Arithmetic is fixed-point integers with a stated
   scale and rounding (no floating point), so every implementation gets the
   same bits.
3. **Bounded influence.** No single counterparty, prober, consumer or epoch
   can move a score by more than a governed amount.
4. **More nodes do not help.** An operator's score is over all its nodes and
   is a weighted mean, not a sum.
5. **Bad news is fast, good news is slow.** Failures act at once; credit
   accrues with tenure and caps per epoch.

## 3. Inputs

| Input | Entry | What it measures | Who produces it |
|---|---|---|---|
| Attestation freshness and class | `capability-digest`, `admission-suspended` | Share of the epoch the node held an affirming verdict; the class of that verdict (`measured` confidential > `measured` TPM > `endorsed`) | The Verifier on every appraisal |
| Uptime and reachability | `probe-batch` | Share of probes the node answered correctly, from distinct probers | Probers (§4) |
| Delivered versus stated capability | `probe-batch`, `usage-summary`, `sla-breach` | Probes of stated capacity (accepting a small reservation, serving a stated port class) and contradictions between stated and measured attributes the catalog flags; `sla-breach` entries, weighted by how far the measurement missed the terms, a repeat within 30 epochs **[confirm]** counting double ([resource-offering.md](resource-offering.md) §6c) | Probers; the catalog's contradiction check; score publishers (§5) |
| Usage | `usage-summary` | Countersigned allocation by distinct consumers per epoch; usage counts only after its acceptance window closes ([resource-offering.md](resource-offering.md) §6d) | Provider node, countersigned by the consumer |
| Disputes and delistings | `dispute-outcome`, `delist`, `delist-lifted`, `outcome`, `role-ban` | Upheld complaints, panel decisions and their overturns, unfounded filings, delistings, reinstatements on appeal, bans; weighted by the severities and penalties of [disputes.md](disputes.md) §4.1, §9 and §10 | Dispute panels ([disputes.md](disputes.md)); the voting component: `complaint`, `dispute`, `delisting` and `appeal` ballots ([voting.md](voting.md) §8) |
| Tenure | `admission`, `node-migration` | Time admitted without revocation, less dormant time (§5); a hardware replacement carries part of the score under migration probation ([admission.md](admission.md) §3.1) | The log |
| Role duties | Checkpoint co-signatures; `score-snapshot`; `outcome`; `pool-roster` duty metrics | Duties given, missed and late per pool member ([roles.md](roles.md) §11); snapshots, outcomes and rosters that matched the recount | The log |
| Capacity proofs | `probe-batch`, `block-corrupt` | Share of offered capacity proven, by class; failed storage and compute challenges; a `block-corrupt` notice counts as a failed proof at a weight of 0.5 **[confirm]** | Probers ([resource-offering.md](resource-offering.md) §4); storage holders |
| Peering | `failover-drill`, `failover-decision`, `dispute-outcome` | Drills passed on time, measured RPO and RTO against the agreement, posture-drift breaches | The log ([peering.md](peering.md)) |
| Contribution | Contribution-rule states | Epochs spent short or frozen | The fold of [contribution-rule.md](contribution-rule.md) |

**Usage summaries.** A provider node and its consumer sign a per-epoch
`usage-summary`: provider node, provider operator, the consumer's network
identity digest, allocation class, totals, and the digest of the last
`usage-record` in the chain. Full usage records stay with the two parties
and their own verifiable log; only summaries are public. A consumer may
decline to countersign summaries; then that usage earns nothing.

## 4. Probes

- **Prober** is a rule role: an admitted node with reputation at or above the
  floor and a role key meeting the custody rule for its class.
- **Assignment.** At each epoch, the probers of a node are chosen by a
  deterministic function of the epoch's first co-signed checkpoint root and
  the node ID, from the probers of other related groups, `k` per node (first
  value 5). Nobody chooses who probes whom, and anyone recomputes
  the assignment.
- **What is probed.** Reachability of the node's listed endpoints, a fresh
  attestation challenge answered through the node's manifest endpoint
  (freshness, not a new appraisal), and for resource records a small capacity
  check the resource record allows.
- **Result.** Each prober batches its results per epoch into a signed
  `probe-batch` (a Merkle root over its per-node results for the epoch, with
  those results stored with it); the raw probe exchanges stay with the
  prober. Publishers and log nodes serve the aggregated results over the
  protocol that serves score leaves. A node's probe result for the epoch is the median of its assigned
  probers' results; a prober whose results deviate from the median beyond a
  governed bound in a governed share of epochs loses the role by rule.
- **Probes go only to addresses in signed records** of admitted nodes, at a
  governed rate, so the probe mechanism cannot be aimed at a third party
  ([ddos-protection.md](ddos-protection.md) §5.7).
- **Clock skew.** Each probe carries the prober's time; a node outside the
  clock rule's bound misses a duty ([architecture.md](architecture.md)
  §8c.1).
- **Gateways.** Gateway pool members are also probed by forwarding canaries
  ([ingress.md](ingress.md) §8).
- **Region and ASN.** Probers check a node's declared region and ASN
  against measured paths and probe latency, and flag contradictions
  ([architecture.md](architecture.md) §8d.3).
- **Service levels.** For an offer or service with service-level terms, the
  assigned probers measure latency from the regions the terms name and call
  a service's registered health operation
  ([resource-offering.md](resource-offering.md) §6c).
- **Partitions.** A probe failure inside an open `partition` does not count
  against the node ([architecture.md](architecture.md) §8b.1).

## 5. Computation

- **Epochs.** A score is computed per epoch (first value: one day) at the
  epoch's closing checkpoint.
- **Components.** Each input becomes a component in [0, 1] by the rule set's
  per-input function; the subject's score is the weighted geometric mean of its
  components, so one zero component (no affirming verdict) cannot be offset by
  others.
- **Arithmetic.** Values are unsigned integers at scale 2^32, rounded
  half-to-even. The geometric mean is computed as exp2 of the weighted mean
  of log2, and decay by the same tables, using the rule set's published
  lookup tables, with test vectors. A component with no evidence in its
  window is left out and the remaining weights are renormalised; only a
  recorded failure yields zero.
- **Decay.** Each component is an exponentially weighted average over epochs
  with a governed half-life (first values: verdicts and probes 30 days, usage
  90 days, disputes 180 days); a failure enters at full weight in the epoch it
  occurs.
- **Caps.** A component's rise per epoch is capped; a new subject starts at a
  governed floor and reaches the role thresholds no faster than the tenure
  rule allows.
- **Tenure rule.** A node becomes a pool candidate only when all of these
  hold at the draw checkpoint:
  - it has been admitted, without revocation and less dormant time, for at
    least the role's minimum tenure ([roles.md](roles.md) §5);
  - its score rose no faster than the early rise cap during its first 180
    days admitted, and the rise cap after;
  - its eligibility delay has passed: a per-node delay drawn by the VRF over
    the node ID and its admission checkpoint, uniform in the role's delay
    range, so a batch of nodes admitted together does not become eligible
    together;
  - its uptime over the last membership epoch meets the role's minimum
    ([roles.md](roles.md) §5).

  A failed duty or uptime check during probation restarts probation
  ([roles.md](roles.md) §6).
- **Idle decay.** A subject with no new evidence of activity in an epoch (no
  probe answered, no usage, no duty, no vote) is idle. After the idle grace,
  each idle epoch moves its score toward the floor with the idle half-life;
  activity stops the decay, and the score rises again only under the rise
  cap.
- **Dormancy.** A node idle for the dormant mark is dormant: its tenure stops
  counting and it draws no pool seat. To return it needs a fresh affirming
  verdict and the re-tenure period of activity; dormant past the reset mark,
  its tenure starts again from zero. Dormant nodes of one related group returning
  together raise the reactivation alarm ([roles.md](roles.md) §11).
- **Snapshots.** Publishers ([roles.md](roles.md) §1) each compute and append
  a `score-snapshot`: the Merkle root over every subject's score and
  components, the checkpoint, the rule-set version. A snapshot counts when
  identical roots from `t` publishers of distinct related groups are under a
  co-signed checkpoint, where `t = ceil(2n/3)` of the publisher pool
  ([roles.md](roles.md) §5); roots from two publishers of one related group
  count once. The threshold grows with the pool, never a fixed count.
  A publisher that has not appended its snapshot within the governed outcome
  window after the epoch's closing checkpoint misses a role duty; misses in a
  governed share of epochs lapse the role by rule. Until the threshold is
  met, the recompute result is shown as `unconfirmed` ([voting.md](voting.md)
  §6). The publishers append the epoch's `sla-breach` entries in the same
  recount as the snapshot ([resource-offering.md](resource-offering.md)
  §6c).
- **Rule-set changes.** A score rule-set change applies from the first epoch
  that starts after the outcome's checkpoint, never mid-epoch.
- **Recompute.** `lt score recompute --checkpoint <c>` rebuilds the snapshot
  from the log; `lt score prove <subject>` returns the subject's leaf, its
  inclusion proof against the snapshot, and the entries that produced it. A
  differing snapshot is a provable fault, and its signers lose the publisher
  role by rule.

```mermaid
flowchart LR
  subgraph Evidence["Logged evidence (signed, co-signed checkpoints)"]
    V[capability digests and suspensions]
    PB[probe batches: reachability, capacity proofs]
    US[usage summaries, countersigned]
    DO[dispute, delisting, drill outcomes]
    AD[admissions: tenure]
    RS[rule set: governed list]
  end
  V --> F[per-input component functions, fixed-point]
  PB --> F
  US --> F
  DO --> F
  AD --> F
  RS --> F
  F --> X[decay, caps, weighted geometric mean]
  X --> SN[score snapshot: t publishers of distinct groups agree]
  SN --> G[gates: roles, placement, ranking, electorates, quotas, claims]
  SN -.-> RC[anyone: lt score recompute / prove]
```

### First values

Every value below is governed, changed only by `rule-change` within its
bounds ([voting.md](voting.md) §8), and part of the `network-genesis` input.

| Parameter | First value | Bounds |
|---|---|---|
| Epoch | One day | 1 hour – 7 days |
| Probers per node (`k`) | 5 | 3–15, odd |
| Prober deviation | More than 0.2 from the median in 5 of the last 30 epochs loses the role | 0.1–0.4; 2–10 of 30 |
| Half-lives | Verdicts and probes 30 days; usage 90 days; disputes 180 days | Half to twice each |
| Component weights | Equal among a subject's components | Each 0.5–2 times equal |
| Rise cap | 0.02 per component per epoch | 0.005–0.05 |
| Early rise cap | 0.005 per component per epoch for the first 180 days admitted | 0.001–0.01; 90–365 days |
| New-subject floor | 0.1 | 0–0.3 |
| One counterparty's influence | At most 0.01 on a subject's score per epoch | 0.001–0.05 |
| Eligibility delay | CA pool 0–14 days; gateway 0–30 days; other pools 0–7 days **[confirm]** | 0–60 days |
| Idle grace | 7 epochs | 3–30 epochs |
| Idle half-life | 90 days **[confirm]** | 30–365 days |
| Dormant mark, re-tenure, reset mark | Dormant after 90 days idle; 30 days of re-tenure **[confirm]**; tenure resets after 180 days dormant | 30–180 days; 7–90 days; 90–365 days |
| Publisher threshold and outcome window | As for ballots ([voting.md](voting.md) §8): `t` of the publisher pool from distinct related groups, 24 hours | Never below `ceil(2n/3)`; 6–72 hours |
| Appeal window and delist term | As for ballots ([voting.md](voting.md) §8): 14 days, 90 days | As there |
| Penalties and ban terms | §8 | §8 |

## 6. Self-dealing and collusion

| Attack | Defence |
|---|---|
| A provider runs fake consumers to countersign usage | Usage earns only from consumers outside the provider's related group; each consumer's contribution is capped per provider per epoch; a consumer's weight is its own `member` score, so new or idle consumers count little |
| Two providers trade usage | Reciprocal usage between two related groups counts once, at the smaller side, per epoch |
| A provider probes itself | Probers are assigned by the checkpoint, from other related groups; median of `k` |
| A ring of probers covers each other | Assignment is unpredictable before the epoch's checkpoint; the median needs a majority of the `k` probers in the ring; a prober's deviation history removes it |
| Many nodes to raise an operator | Operator score is a mean over its nodes; admissions per operator per epoch are limited |
| Score publishers collude | A snapshot needs `t` identical roots; anyone recomputes and proves a wrong one |
| Grinding new identities to escape bad history | Hardware-root uniqueness: a revoked or suspended node's root stays used; a new account starts at the floor and the tenure rule |
| Ballot brigading against a competitor | Delisting needs sponsorship from other groups and an appeal path whose electorate excludes both sides |
| Related accounts | Accounts sharing an administrator authenticator, a recovery share holder or a declared affiliation are one related group; an undeclared affiliation proven before a dispute panel ([disputes.md](disputes.md)), or by an escalated `complaint` ballot ([voting.md](voting.md) §8), merges the groups by an `affiliation-merged` entry and is a severe `dispute-outcome` against both |
| Sleeper nodes (admitted early, idle, then activated together) | Idle decay and dormancy (§5): dormant time earns no tenure; the reactivation alarm ([roles.md](roles.md) §11) |
| A cartel inside a pool | VRF draws, diversity caps and the cross-role cap ([roles.md](roles.md) §6, §7); the correlated-signing alarm; term limits and cooldown |
| Promotion waves from one related group | The eligibility delay (§5); the promotion-anomaly alarm ([roles.md](roles.md) §11) |
| False accusations | An unfounded filing costs the filer reputation, more on each repeat ([disputes.md](disputes.md) §9) |
| Capacity fraud (phantom or junk capacity) | Placement-backed proofs; only proven capacity counts; failures enter the delivered-versus-stated component at full weight |
| Barter loops | Symmetric serving nets to zero in balances; reciprocal usage counts once here |
| Peering used to move data out or to inflate usage | Peering usage earns like any usage, under the same caps and related-group rules; an agreement names two groups and its streams are metered |

Collusion between many unrelated, long-tenured parties with real hardware is
not prevented, only bounded by the caps and made visible in the log.

## 7. What reputation gates

| Gate | Rule |
|---|---|
| Roles | Each rule role has a minimum score ([roles.md](roles.md) §1); a pool candidate needs the pool's floor, tenure and uptime under the tenure rule (§5) |
| Placement | Among hosts that meet a placement rule, preference by operator score; never a substitute for the consumer's own appraisal |
| Listing rank | Search ranks by proven match, then delivered quality, then operator score, then freshness of evidence ([posture-search.md](posture-search.md)) |
| Vote eligibility | Each ballot kind's electorate has a floor (first values: `operators` 0.5, `members` 0.3; [voting.md](voting.md) §8) |
| Proposing | Each ballot kind except `appeal` has a proposer floor ([voting.md](voting.md) §8) |
| Quotas | Directory write quotas and rate limits rise with score tier ([ddos-protection.md](ddos-protection.md) §5.3) |
| Funded work | A developer's open claims are limited by score ([funded-features.md](funded-features.md) §5) |

## 8. Penalties, delisting and appeal

- **Automatic suspension, not delisting.** A failed verdict, a quarantined
  root or a void capability record removes a listing from results at once
  (state, not judgement).
- **Delisting** is a judgement: a `delisting` ballot, or a rule the rule set
  names (a Verifier whose countersigned head is shown false). A `delist`
  entry names subject, reason class and term; delisting drops the subject's
  listings from search and referrals and applies a dispute component to its
  score.
- **Appeal.** The subject files an `appeal` ballot within the governed window
  with the digest of its evidence and the place where it is kept. The appeal's electorate excludes the proposer's and the
  subject's related groups. A reversed delisting is lifted and its dispute
  component removed from that checkpoint on. One appeal per delisting. For a
  rule-based delisting, which has no proposer, only the subject's group is
  excluded. Appeals of a dispute outcome follow
  [disputes.md](disputes.md) §7.
- **End of term.** At the end of its term a delisting lifts by a
  `delist-lifted` entry at that checkpoint.
- **Reputation at risk.** A pool member or a dispute panel member puts its
  score at risk for as long as it serves: a proven fault in the role costs it
  the penalty below and the role. Nothing of value is deposited or seized.
  No token, no coin, no blockchain ledger.

| Class | Examples | Penalty | Ban from pools (first value) |
|---|---|---|---|
| Equivocation | Two inconsistent checkpoint signatures, outcomes, rosters or threshold shares | Dispute component to zero; operator score to the floor | Permanent, every pool |
| Severe | An invalid signature or share, a wrong snapshot, outcome or roster, a proven undeclared affiliation | Dispute component failure at full weight | 90 days, every pool of the role's class |
| Moderate | A duty lapse ([roles.md](roles.md) §11) | Dispute component failure at half weight | 7 days, that pool |
| Minor | A late duty | A debit of 0.02 on the `operator` score | None |

Disputes between parties carry the severity weights of
[disputes.md](disputes.md) §4; an upheld Severe or Critical dispute against a
pool member's operator counts here as severe.

- **Repeats.** Three moderate penalties within 90 days count as one severe.
- **Binding.** A ban is a `role-ban` entry naming the subject, its hardware
  roots, its related group, the class and the term. It binds every node under
  those roots and every account of the group, so a new node or identity does
  not escape it.
- **Bounds.** Severe ban 30–365 days; moderate ban 1–30 days; minor debit
  0.005–0.1; the equivocation class is an invariant.
- **Panel members and filers.** A panel member's reputation at risk (a
  verdict overturned on appeal, a missed duty, an undeclared conflict) and
  the escalating penalty for unfounded filings are in
  [disputes.md](disputes.md) §9 and §10; they enter the dispute component
  here.
- **Reporters.** A filing upheld by a panel or ballot credits the filer's
  `member` score, within the rise cap **[confirm]**.
- **Rule errors** (a rule-set defect) are corrected by a `rule-change`, never
  by editing a snapshot.

## 9. Privacy

| Data | Public | Member | The two parties |
|---|---|---|---|
| A node's and operator's score, the checkpoint and rule-set version | yes | | |
| Component values | yes (derivable from the log) | | |
| Probe results per node, aggregated per epoch | yes (in the `probe-batch`) | | |
| Raw probe results | | yes (kept by the probers) | |
| Usage summaries | Consumer identity digest and totals per epoch | | |
| Full usage records | | | The two parties only |
| Dispute evidence | Outcome and reason class | Evidence the parties submitted to the ballot | |

The member level applies only to data not on the log: raw probe results
kept by probers and dispute evidence. The levels use the names and
audiences of the attestation manifest's disclosure levels
([claims.md](claims.md) §5), not their default content; a provider may raise its own data to `public`.
Because the log is public, anything an input needs for recomputation is
public at least as a digest; this is the price of a score anyone can check.

## 10. What reputation is not

- Not a currency or a stake: it cannot be transferred, sold or spent. What a role holder risks is its own reputation (§8).
- Not a substitute for attestation: a high score never lets a node hold a
  role its hardware does not qualify for, and a consumer always appraises a
  node itself before releasing a key.
