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
| Delivered versus stated capability | `probe-batch`, `usage-summary` | Probes of stated capacity (accepting a small reservation, serving a stated port class) and contradictions between stated and measured attributes the catalog flags | Probers; the catalog's contradiction check |
| Usage | `usage-summary` | Countersigned allocation by distinct consumers per epoch | Provider node, countersigned by the consumer |
| Disputes and delistings | `dispute-outcome`, `delist`, `delist-lifted`, `outcome` | Upheld complaints, delistings, reinstatements on appeal | The voting component: `complaint`, `dispute`, `delisting` and `appeal` ballots ([voting.md](voting.md) §8) |
| Tenure | `admission` | Time admitted without revocation | The log |
| Role duties | Checkpoint co-signatures; `score-snapshot`; `outcome` | Co-signatures present, snapshots and outcomes that matched the recount | The log |
| Capacity proofs | `probe-batch` | Share of offered capacity proven, by class; failed storage and compute challenges | Probers ([resource-offering.md](resource-offering.md) §4) |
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
  prober. A node's probe result for the epoch is the median of its assigned
  probers' results; a prober whose results deviate from the median beyond a
  governed bound in a governed share of epochs loses the role by rule.
- **Probes go only to addresses in signed records** of admitted nodes, at a
  governed rate, so the probe mechanism cannot be aimed at a third party
  ([ddos-protection.md](ddos-protection.md) §5.7).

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
- **Snapshots.** Publishers ([roles.md](roles.md)) each compute and append a
  `score-snapshot`: the Merkle root over every subject's score and components,
  the checkpoint, the rule-set version. A snapshot counts when the governed
  publisher threshold of identical roots is under a co-signed checkpoint.
  A publisher that has not appended its snapshot within the governed outcome
  window after the epoch's closing checkpoint misses a role duty; misses in a
  governed share of epochs lapse the role by rule. Until the threshold is
  met, the recompute result is shown as `unconfirmed` ([voting.md](voting.md)
  §6).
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
  X --> SN[score snapshot: t publishers must agree]
  SN --> G[gates: roles, placement, ranking, electorates, quotas, claims]
  SN -.-> RC[anyone: lt score recompute / prove]
```

### First values

Every value below is governed, changed only by `rule-change`, and part of
the `network-genesis` input.

| Parameter | First value |
|---|---|
| Epoch | One day |
| Probers per node (`k`) | 5 |
| Prober deviation | More than 0.2 from the median in 5 of the last 30 epochs loses the role |
| Half-lives | Verdicts and probes 30 days; usage 90 days; disputes 180 days |
| Component weights | Equal among a subject's components |
| Rise cap | 0.02 per component per epoch |
| New-subject floor | 0.1 |
| One counterparty's influence | At most 0.01 on a subject's score per epoch |
| Publisher threshold and outcome window | As for ballots ([voting.md](voting.md) §8): 3 identical roots, 24 hours |
| Appeal window and delist term | As for ballots ([voting.md](voting.md) §8): 14 days, 90 days |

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
| Related accounts | Accounts sharing an administrator authenticator, a recovery share holder or a declared affiliation are one related group; an undeclared affiliation proven by a `complaint` ballot (subject `affiliation`, [voting.md](voting.md) §8) merges the groups by an `affiliation-merged` entry and is a `dispute-outcome` against both |
| Capacity fraud (phantom or junk capacity) | Placement-backed proofs; only proven capacity counts; failures enter the delivered-versus-stated component at full weight |
| Barter loops | Symmetric serving nets to zero in balances; reciprocal usage counts once here |
| Peering used to move data out or to inflate usage | Peering usage earns like any usage, under the same caps and related-group rules; an agreement names two groups and its streams are metered |

Collusion between many unrelated, long-tenured parties with real hardware is
not prevented, only bounded by the caps and made visible in the log.

## 7. What reputation gates

| Gate | Rule |
|---|---|
| Roles | Each rule role has a minimum score ([roles.md](roles.md) §1); seat candidates need the seat's floor |
| Placement | Among hosts that meet a placement rule, preference by operator score; never a substitute for the consumer's own appraisal |
| Listing rank | Search ranks by attested match first, then operator score ([posture-search.md](posture-search.md)) |
| Vote eligibility | Each ballot kind's electorate has a floor (first values: `operators` 0.5, `members` 0.3; [voting.md](voting.md) §8) |
| Proposing | Each ballot kind has a proposer floor |
| Quotas | Directory write quotas and rate limits rise with score tier ([ddos-protection.md](ddos-protection.md) §5.3) |
| Funded work | A developer's open claims are limited by score ([funded-features.md](funded-features.md) §5) |

## 8. Delisting and appeal

- **Automatic suspension, not delisting.** A failed verdict, a quarantined
  root or a void capability record removes a listing from results at once
  (state, not judgement).
- **Delisting** is a judgement: a `delisting` ballot, or a rule the rule set
  names (a Verifier whose countersigned head is shown false). A `delist`
  entry names subject, reason class and term; delisting drops the subject's
  listings from search and referrals and applies a dispute component to its
  score.
- **Appeal.** The subject files an `appeal` ballot within the governed window
  with its evidence. The appeal's electorate excludes the proposer's and the
  subject's related groups. A reversed delisting is lifted and its dispute
  component removed from that checkpoint on. One appeal per delisting. For a
  rule-based delisting, which has no proposer, only the subject's group is
  excluded.
- **End of term.** At the end of its term a delisting lifts by a
  `delist-lifted` entry at that checkpoint.
- **Rule errors** (a rule-set defect) are corrected by a `rule-change`, never
  by editing a snapshot.

## 9. Privacy

| Data | Public | Member | Customer (party) |
|---|---|---|---|
| A node's and operator's score, the checkpoint and rule-set version | yes | | |
| Component values | yes (derivable from the log) | | |
| Probe results per node, aggregated per epoch | yes (in the `probe-batch`) | | |
| Raw probe results | | yes (kept by the probers) | |
| Usage summaries | Consumer identity digest and totals per epoch | | |
| Full usage records | | | The two parties only |
| Dispute evidence | Outcome and reason class | Evidence the parties submitted to the ballot | |

The member level applies only to data not on the log: raw probe results
kept by probers and dispute evidence. The disclosure levels are those of the
attestation manifest
([claims.md](claims.md) §5); a provider may raise its own data to `public`.
Because the log is public, anything an input needs for recomputation is
public at least as a digest; this is the price of a score anyone can check.

## 10. What reputation is not

- Not a currency or a stake: it cannot be transferred, sold or spent.
- Not a substitute for attestation: a high score never lets a node hold a
  role its hardware does not qualify for, and a consumer always appraises a
  node itself before releasing a key.
