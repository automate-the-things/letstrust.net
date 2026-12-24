# letstrust.net — The voting component

> **Status: NORMATIVE** · Scope: rows `ballots`, `ballot-rules`, `ballot-effects`, `ballot-anti-abuse`, `ballot-commit-reveal`, `governed-bounds`, `measurement-fast-path` and every row that uses a ballot
> Conflicts with this document are defects. Fix them here first.
> The component is generic: it knows electorates, weights, quorums, thresholds, periods and effects, not what is being decided. Every use of it is a **ballot kind**, registered with its rule.

---

## 1. What it guarantees

- A ballot, every vote and the outcome are signed log entries.
- Anyone recounts any ballot from the log with this repository's command and
  gets the same outcome, or proves the published outcome wrong.
- An outcome changes nothing until the checkpoint that carries its `outcome`
  entry is co-signed; then its effect applies exactly once.
- No vote is bought with network value: the network has none. Only the
  `pledge` weight rule counts money, and only for ballot kinds that are
  funding decisions by design ([funded-features.md](funded-features.md)).

## 2. Ballot definition

A `ballot` object ([signed-objects.md](signed-objects.md)) holds:

| Field | Meaning |
|---|---|
| `kind` | A registered ballot kind (§8); fixes which rule fields may vary |
| `subject` | What is decided, as a typed payload of the kind (a certificate, a role and member, a listing, a project backlog) |
| `options` | Two or more named options; a kind may fix them (`yes`, `no`) |
| `electorate` | A rule (§3) evaluated at the snapshot checkpoint |
| `weight` | A rule (§3) |
| `quorum` | Minimum participation: a share of the electorate's total weight and a minimum count of distinct voters |
| `threshold` | The winning rule: a share of the weight cast on decisive options (abstain is not decisive); a kind may instead set its threshold over the electorate's total weight |
| `period` | Opening and closing checkpoints, as log positions with a minimum wall-clock span |
| `snapshot` | The checkpoint at which electorate and weights are fixed (the opening checkpoint; §4 for automatic and continuous kinds) |
| `effect` | A registered effect hook (§7) and its parameters per option |
| `proposer`, `sponsors` | The proposer and the sponsorships it needs (§4) |
| `rule_set` | The version of the kind's rule on the governed list at proposal |

A kind's registration says which fields are fixed by the kind and which the
proposer chooses within governed bounds. A trust-root ballot, for example,
cannot choose its electorate or threshold.

## 3. Electorates and weights

| Electorate rule | Who is in it at the snapshot |
|---|---|
| `operators` | Operator accounts with at least one node admitted for the governed tenure, in good standing (not suspended, not delisted), reputation at or above the kind's floor ([reputation.md](reputation.md)); one entry per related group |
| `members` | Accounts with a hardware authenticator, an account age at or above the kind's floor and reputation at or above the kind's floor; one entry per related group |
| `funders(subject)` | Accounts holding a standing pledge on the subject at the snapshot |
| `seat(role)` | The current active members of a pool role, or the security council ([roles.md](roles.md) §1) |
| `maintainers(project)` | The registered maintainer set of a project |

| Weight rule | Weight of one entry |
|---|---|
| `equal` | 1 |
| `pledge` | The amount of the entry's standing pledge on the subject at the snapshot, the declared amount before the payment-service flag is set; after it, only the amount backed by a verified `payout-reference`, in the project's currency unit ([funded-features.md](funded-features.md) §1, §4) |
| `reputation-capped` | The entry's reputation, capped so no entry exceeds a governed share of the total |

- Weight is fixed at the snapshot. Pledges, reputation or membership gained
  after it count nothing for this ballot.
- Related groups count once under every electorate rule that is
  identity-based.
- Rejected: weight by stake, by node count, or by network value; none exists
  and node count is the cheapest thing to multiply.

## 4. Lifecycle

| State | Enters when | Leaves when |
|---|---|---|
| Proposed | The `ballot` entry is logged | Enough sponsorships within the sponsorship window (open), or the window passes (lapsed) |
| Open | Sponsorship complete; the snapshot is the checkpoint that carries the last sponsorship. An automatic kind opens at the checkpoint of its triggering entry, with no Proposed state | The closing checkpoint |
| Revealing | The closing checkpoint of a commit-then-reveal kind (§5) | The checkpoint that ends the reveal window |
| Closed | The closing checkpoint, or the end of the reveal window for a commit-then-reveal kind | The `outcome` entry counts (§6): decided, awaiting countersignature, or failed (quorum not met or tie) |
| Awaiting countersignature | During bootstrap, the outcome of a kind that needs the genesis countersignature (§8) counts | A `genesis-countersignature` over the outcome is under a co-signed checkpoint (decided), or the governed countersignature window passes (failed) |
| Decided | The outcome counts, with its countersignature where one is needed | Never; a decision is changed only by a new ballot |
| Applied | The effect hook has run | Never |
| Lapsed, Failed, Withdrawn | — | Never |

```mermaid
stateDiagram-v2
  state "Awaiting countersignature" as Awaiting
  [*] --> Proposed: ballot logged
  [*] --> Open: automatic kind, triggering entry logged (snapshot fixed)
  Proposed --> Open: sponsorships complete (snapshot fixed)
  Proposed --> Lapsed: sponsorship window passes
  Proposed --> Withdrawn: proposer withdraws
  Open --> Closed: closing checkpoint
  Open --> Revealing: closing checkpoint, commit-then-reveal kind
  Revealing --> Closed: reveal window ends
  Closed --> Decided: outcome at publisher threshold, co-signed
  Closed --> Awaiting: outcome counts, bootstrap kind
  Awaiting --> Decided: genesis countersignature co-signed
  Awaiting --> Failed: countersignature window passes
  Closed --> Failed: quorum not met or tie
  Decided --> Applied: effect hook runs once
  Applied --> [*]
  Lapsed --> [*]
  Failed --> [*]
  Withdrawn --> [*]
```

- **Sponsorship.** Except for automatic and continuous kinds, a ballot opens
  only with sponsorships from a governed number of distinct electorate
  entries of other related groups than the proposer's. Sponsorship says the
  question deserves a vote, not how to vote.
- **Automatic kinds.** Kinds marked automatic in §8 are opened by the entry
  that triggers them (a `quarantine`, a `measurement-quarantine`, an
  `emergency-pool`, an `acceptance`, a blocking objection outcome, a
  `delivery-refusal` dispute filing), need no sponsorship, and take that
  entry's checkpoint as their snapshot. The three ratification kinds below take
  the last co-signed checkpoint before it instead.
- **Quarantine ratification.** A `quarantine-ratify` ballot opens at the
  checkpoint carrying the `quarantine` entry. Its snapshot is the last
  co-signed checkpoint before that one, and nodes suspended by that
  quarantine keep their electorate entry for it, so the operators it
  suspended vote on it ([trust-roots.md](trust-roots.md) §5). A
  `measurement-quarantine-ratify` ballot follows the same rule for nodes on
  the quarantined measurement (§7).
- **Emergency pool ratification.** A `pool-change-ratify` ballot opens at the
  checkpoint carrying an `emergency-pool` entry signed by the genesis key set
  ([roles.md](roles.md) §8). Its snapshot is the last co-signed checkpoint
  before that one.
- **Continuous kinds.** A continuous kind is tallied at each epoch's closing
  checkpoint, with that checkpoint as the snapshot, and publishers append one
  outcome per epoch.
- **Genesis countersignature.** During bootstrap, an outcome of a kind that
  needs it (§8) has no effect until a `genesis-countersignature` (signed by
  the genesis key set's threshold over the outcome digest) is under a
  co-signed checkpoint. If none is within the governed countersignature
  window, the ballot ends Failed. The bootstrap criteria
  ([trust-roots.md](trust-roots.md) §3) are evaluated at the outcome's
  checkpoint, and once met they stay met.
- **Withdrawal.** A proposer may withdraw only before the ballot opens.
- **Supersession.** Two open ballots of one kind on one subject are refused;
  the second waits.

## 5. Votes

- A `vote` names the ballot, one option (or `abstain`), and the voter's
  electorate entry; it is signed by an administrator authenticator of the
  voting account and countersigned with the account's hybrid key.
- The tally accepts a vote only if its authenticator is an administrator of
  the entry and its account key is bound, in the fold at the vote's
  checkpoint (`authenticator-added`, `authenticator-removed`, `account-key`
  in [signed-objects.md](signed-objects.md) §6). A vote signed by an
  authenticator removed at an earlier checkpoint is ignored.
- An identity-based entry is the related group. Any administrator of any
  account in the group at the snapshot may cast it, and the last vote by any
  of them at or before the closing checkpoint counts.
- A later vote by the same entry replaces its earlier one until the ballot
  closes; the tally counts the last vote at or before the closing checkpoint.
- **Commit-then-reveal.** For the kinds marked so in §8 (the `members`
  kinds), a `vote` during the period carries only a commitment
  `H(option ‖ salt ‖ ballot ‖ entry)`. In the reveal window after the closing
  checkpoint the entry appends a `vote-reveal` with the option and salt; the
  log appender refuses a reveal that does not match the entry's last
  commitment. An unrevealed commitment counts as no vote, for quorum too.
  Nobody sees a running tally, so late voters cannot follow the crowd, and
  every vote is public once revealed, so anyone still recounts.
- **Partitions.** A vote queued on the minority side of a partition counts
  only if it is logged before the ballot closes
  ([architecture.md](architecture.md) §8b.2); a vote logged after the
  closing checkpoint is refused like any late vote.
- A vote outside the period, from outside the electorate, on an option not
  in the ballot, or with a bad signature is refused by the log appender and,
  if present anyway, ignored by every tally.

## 6. Tally and outcome

- The tally is a pure function: ballot, snapshot state, votes between the
  opening and closing checkpoints, the kind's rule-set version.
- A ballot uses every rule and parameter as of its snapshot, and the latest
  counted score snapshot at or before it. A rule or parameter changed while
  the ballot is open does not apply to it.
- Publishers ([roles.md](roles.md) §1) each append an `outcome` with the
  result and the tally inputs' digest; the outcome counts when identical
  outcomes from the publisher threshold (`t` of the publisher pool, from
  distinct related groups; [roles.md](roles.md) §5) are under a co-signed
  checkpoint.
- **Outcome window.** Publishers append the outcome within the governed
  outcome window after the closing checkpoint, Failed and Lapsed included. A
  publisher that has not appended its outcome within the window misses a role
  duty; misses in a governed share of epochs lapse the role by rule
  ([roles.md](roles.md) §1). Until the threshold is met, the recount
  command's result is shown as `unconfirmed`. If no outcome counts within the
  window, the ballot is re-tallied at each later checkpoint until one counts,
  and an alert goes to network operations.
- Anyone runs the tally command against the log. A published outcome that
  differs from the recount is a provable fault: the recount and the log
  positions are the proof, and the publishers that signed it lose the role by
  rule ([reputation.md](reputation.md) §5).
- Ties fail closed: the subject keeps its current state.

## 7. Effects

An effect hook is code in this repository, registered per ballot kind, that
turns a decided outcome into a change of a governed list or a logged state.
Hooks are pure functions of the outcome and the state at the checkpoint, so
every node computes the same result; the list a node reads is the fold of all
applied outcomes ([signed-objects.md](signed-objects.md) §6).

| Hook | Changes |
|---|---|
| `trust-root` | Adds, removes or re-purposes an entry of the trust-root set; lifts a quarantine |
| `seat` | Grants or removes a security-council member; removes a pool member and bars it from that pool for the governed bar term. It never grants a pool seat |
| `pool` | Keeps or ends an emergency pool membership ([roles.md](roles.md) §8) |
| `rule` | Replaces a rule role's rule, a rule set (score, ballot kind) or a governed parameter. A value outside its bounds (§8) is refused, and no value crosses an invariant ([roles.md](roles.md) §5) |
| `measurement` | Adds or retires a governed measurement, or returns a quarantined one to the list. An add carries the source revision, the build-recipe digest and at least two rebuild attestations from different related groups that reproduce the measurement; a ballot without two matching rebuilds is refused |
| `delist` | Delists or reinstates a listing, a node or an operator |
| `backlog` | Re-orders a project's funded backlog |
| `acceptance` | Confirms or blocks a delivery's acceptance |
| `dispute` | Settles an escalated dispute or a funded-feature dispute: appends a `dispute-outcome` (reputation and, once payments exist, the payout instruction) |
| `ballot-kind` | Registers, changes or retires a ballot kind |

The `ballot-kind` hook is itself governed by the strictest kind (§8), so the
rules cannot be loosened by a weaker vote.

**Vulnerable images.** Two paths act faster than `rule-change`:

- **Measurement quarantine.** The security council may append a
  `measurement-quarantine` entry, signed by 3 of its 5 members, naming a
  measurement on the governed list and the advisory that justifies it. It
  only narrows: it can take a measurement off the list, never add one. At its
  checkpoint, nodes on that measurement lose every pool role and every
  privileged hosting role (trusted, confidential, secure-world, cell and GPU
  host; [roles.md](roles.md) §1). They keep admission and the other rule
  roles for the governed upgrade window, which starts at the quarantine, or
  when a replacement for their class is listed if none is; after it they are
  suspended until they run a listed measurement. An automatic
  `measurement-quarantine-ratify` ballot opens at once; if it fails, the
  measurement returns to the list and the quarantine counts as unratified
  against the signers ([roles.md](roles.md) §1). If it passes, the
  measurement is retired.
- **Fast add.** A `measurement-fast-add` ballot adds a measurement in 72
  hours. It is valid only for an image reproducibly built: the two matching
  rebuild attestations of the `measurement` hook, plus a signature by the
  image-signer key ([trust-roots.md](trust-roots.md) §1) over the same
  measurement. It may only add; it retires nothing.

**Activation.** An outcome that names a new rule-set version or protocol
major carries an activation epoch; the hook applies it at that epoch, and
only once every measurement on the governed list implements it. The previous
major is refused from the epoch at which the last measurement without the
new major is retired.

## 8. Registered kinds

| Kind | Electorate | Weight | Quorum | Threshold | Period | Effect | Bounds (quorum; threshold; period) |
|---|---|---|---|---|---|---|---|
| `trust-root-change` | `operators` | `equal` | 20 % and 10 voters | > 50 % yes | 14 days | `trust-root` | 10–40 %, ≥ 10 voters; > 50 % to 3/4; 7–28 days |
| `quarantine-ratify` | `operators` | `equal` | 10 % and 5 voters | > 50 % yes keeps it | 7 days | `trust-root` | 5–25 %, ≥ 5 voters; > 50 % to 2/3; 3–14 days |
| `seat` | `operators` | `equal` | 20 % and 10 voters | > 50 % | 14 days | `seat` | 10–40 %, ≥ 10 voters; > 50 % to 2/3; 7–28 days |
| `pool-change-ratify` | `operators` | `equal` | 10 % and 5 voters | > 50 % yes keeps it | 7 days | `pool` | 5–25 %, ≥ 5 voters; > 50 % to 2/3; 3–14 days |
| `rule-change` | `operators` | `equal` | 25 % and 10 voters | ≥ 2/3 | 21 days | `rule`, `measurement` | 15–40 %, ≥ 10 voters; ≥ 2/3 to 3/4; 14–42 days |
| `measurement-quarantine-ratify` | `operators` | `equal` | 10 % and 5 voters | > 50 % yes keeps it | 7 days | `measurement` | 5–25 %, ≥ 5 voters; > 50 % to 2/3; 3–14 days |
| `measurement-fast-add` | `operators` | `equal` | 10 % and 10 voters | ≥ 2/3 | 72 hours | `measurement` | 5–25 %, ≥ 10 voters; ≥ 2/3 to 3/4; 48 hours – 7 days |
| `delisting` | `members` | `equal` | 10 % and 10 voters | > 50 % | 7 days | `delist` | 5–25 %, ≥ 10 voters; > 50 % to 2/3; 7–21 days |
| `appeal` | `members`, excluding the original proposer's group and the subject's | `equal` | 10 % and 10 voters | > 50 % to reverse | 7 days | `delist` | 5–25 %, ≥ 10 voters; > 50 %; 7–21 days |
| `complaint` | `members` | `equal` | 10 % and 10 voters | > 50 % | 7 days | `dispute`, `delist` | 5–25 %, ≥ 10 voters; > 50 % to 2/3; 7–21 days |
| `feature-priority` | `funders(project)` | `pledge` | none | ranking by weight | continuous, re-tallied each epoch | `backlog` | Fixed by the kind |
| `acceptance-objection` | `funders(feature)` | `pledge` | none | > 50 % of the electorate's total pledged weight objects | 7 days | `acceptance` | —; > 50 % to 2/3; 3–14 days |
| `dispute` | `maintainers(project)` and `funders(feature)` in two houses | `equal` and `pledge` | each house 1 voter | both houses > 50 % | 14 days | `dispute` | —; > 50 %; 7–28 days |
| `ballot-kind-change` | `operators` | `equal` | 30 % and 20 voters | ≥ 2/3 | 28 days | `ballot-kind` | Invariant floor: ≥ 30 % and 20 voters; ≥ 2/3; ≥ 28 days |

- **Automatic kinds** (§4): `quarantine-ratify`, opened by a `quarantine`;
  `measurement-quarantine-ratify`, opened by a `measurement-quarantine`;
  `pool-change-ratify`, opened by an `emergency-pool`;
  `complaint` and `delisting`, when opened by a dispute escalation or a
  Severe outcome ([disputes.md](disputes.md) §4, §8); `delisting`, when a
  repeat offender's upheld disputes reach the repeat count
  ([disputes.md](disputes.md) §8);
  `acceptance-objection`, opened by an `acceptance`; `dispute`, opened by an
  `acceptance-objection` outcome that blocks, or by the developer's filing
  against a `delivery-refusal` within the delivery-dispute window
  ([funded-features.md](funded-features.md) §7).
- **Continuous kind** (§4): `feature-priority`, running from the project's
  `project-registration`.
- **Commit-then-reveal kinds** (§5): `delisting`, `appeal` and `complaint`.
- **Seat.** For the security council a `seat` ballot grants or removes a
  member by name. For a pool role it only removes: its subject is a pool
  member and the evidence (a duty record, an alarm, a dispute outcome), and a
  decided removal lapses the member at once and bars it from that pool for
  the bar term ([roles.md](roles.md) §6).
- **Complaint.** Disputes between parties (an undeclared affiliation, a
  peering breach, a service failure) are settled by the panels of
  [disputes.md](disputes.md), not by ballot. A `complaint` ballot is used
  only for escalation and removal ([disputes.md](disputes.md) §8): a dispute
  no panel could decide (no panel formed, a split, a flagged hard case), a
  removal the security council puts to the members after a Critical
  outcome, or the permanent removal of a panel member. Its outcome appends a
  `dispute-outcome`, which is an input to reputation
  ([reputation.md](reputation.md) §3, §6).
- **Fast add.** A `measurement-fast-add` ballot needs 10 sponsorships within
  its sponsorship window of 24 hours, and the evidence of §7; the log
  appender refuses it without both rebuild attestations and the image-signer
  signature.

The numbers are the first governed values, changed only by `rule-change`
within the bounds column. A bound changes only by `ballot-kind-change`. Until
the electorate meets the hand-over criteria in
[trust-roots.md](trust-roots.md) §3, an outcome of the kinds
`trust-root-change`, `seat`, `rule-change`, `measurement-fast-add` and
`ballot-kind-change` also needs the genesis key set's countersignature (§4).

### First values

Every value below is governed, changed only by `rule-change` within its
bounds, and part of the `network-genesis` input.

| Parameter | First value | Bounds |
|---|---|---|
| Sponsorships | 10 distinct entries of other related groups for every sponsored kind; 20 for `ballot-kind-change`; 3 for `appeal` | 5–50; 10–100 for `ballot-kind-change`; 1–10 for `appeal` |
| Sponsorship window | 14 days; 24 hours for `measurement-fast-add` | 7–28 days; 12–72 hours |
| Open ballots per related group, as proposer | 3 | 1–10 |
| Vote replacement | At most one replacement per entry per hour, and 10 per ballot | 1–6 per hour; 1–50 per ballot |
| Ballot size bound | 64 KiB per `ballot` object, at most 16 options | 16–256 KiB; 2–64 options |
| `operators` tenure | 30 days admitted | 7–180 days |
| Electorate floors | `operators`: operator 0.5 for every kind; `members`: account age 30 days and `member` 0.3 | 0.2–0.8; 7–180 days and 0.1–0.6 |
| Proposer floors | `operators` kinds: operator 0.6; `members` kinds: `member` 0.4; `appeal`: the subject itself, no floor | 0.3–0.9; 0.2–0.8 |
| `reputation-capped` share | No entry above 5 % of the total | 1–10 % |
| Publisher threshold | `t` of the publisher pool, from distinct related groups ([roles.md](roles.md) §5) | Never below `ceil(2n/3)` |
| Outcome window | 24 hours after the closing checkpoint | 6–72 hours |
| Reveal window | 2 days after the closing checkpoint **[confirm]** | 1–7 days |
| Missed duties that lapse a publisher | Misses in 3 of the last 30 epochs | 1–10 of 30 |
| Countersignature window | 7 days after the outcome counts; 24 hours for `measurement-fast-add` **[confirm]** | 1–14 days; 12–72 hours |
| Appeal window | 14 days after the `delist` entry | 7–30 days |
| Delist term | 90 days | 30–365 days |
| Pool bar term after a `seat` removal | 6 epochs **[confirm]** | 1–24 epochs |
| Measurement-quarantine upgrade window | 72 hours **[confirm]** | 24 hours – 14 days |
| Delivery-dispute window | 14 days after the `delivery-refusal` ([funded-features.md](funded-features.md) §7) | 7–30 days |

## 9. Privacy

- Votes are public: the voter's electorate entry, option and time are in the
  log. Public votes are what let anyone recount.
- Votes are public by design, not by omission: every outcome must be
  recountable by anyone from the log, and every vote is an identity's act on a
  network decision. A secret ballot would replace public recount with a
  verifiable-tally scheme (homomorphic tallying or a verifiable mix-net) and a
  decryption key held by trustees, which moves trust from the log to those
  trustees; the network does not make that trade.

## 10. Delegation

None, by design. A vote is cast by the entry itself. Delegation concentrates
voting power in a few hands and hides sybils behind delegates.

## 11. Anti-abuse

| Abuse | Defence |
|---|---|
| Ballot spam | Proposer reputation floor per kind; at most a governed number of open ballots per related group; sponsorship from other groups; ballot objects have a governed size bound |
| Herding on member kinds | Commit-then-reveal (§5): no running tally is visible while a `members` ballot is open |
| Vote spam | One counted vote per entry; replacing votes rate-limited per entry; votes outside the electorate refused at append |
| Sybil voters | Identity-based electorates count related groups once; `operators` needs an admitted hardware root with tenure and reputation; `members` needs account age and reputation ([reputation.md](reputation.md) §7) |
| Last-minute swing by new identities | Electorate and weight fixed at the snapshot |
| Bought votes | The network has no value to buy them with; trust-root, seat and rule kinds use `equal` weight; pledges weigh only funding decisions |
| Seat capture by campaign | Pool seats are drawn by VRF, never granted by ballot ([roles.md](roles.md) §6); a ballot can only remove a pool member |
| A rule pushed to an extreme | Every governed value has bounds (§8); bounds change only by `ballot-kind-change`, and invariants by no ballot |
| A hostile majority | The `ballot-kind-change` threshold; council quarantine cannot add trust; any change to trust roots is logged and recountable, and a participant may refuse to follow the network (leave) |

## 12. Worked instances

### 12.1 Trust-root change

An operator proposes adding a TPM vendor's new endorsement CA with purpose
`tcg-ek`. Ten operators of other related groups sponsor it. It opens at the
checkpoint carrying the tenth sponsorship; electorate `operators` is fixed
there (say 180 entries). Over 14 days 61 operators vote: 40 yes, 18 no, 3
abstain. Quorum: 61 ≥ 36 (20 %) and ≥ 10; threshold: 40 / 58 > 50 %. The
publisher threshold of identical outcomes is appended; at the next co-signed checkpoint the
`trust-root` hook adds the certificate as active. Every Verifier of the
network loads it on its next sync ([trust-roots.md](trust-roots.md) §7).

### 12.2 Provider delisting

A consumer proposes delisting a provider whose declared jurisdiction
contradicts its measured region, attaching the two claims. Sponsorship from
ten members of other groups opens it; `members` votes; a majority delists. The
`delist` hook appends a `delist` entry with a term; search drops the
provider's listings and the gateway stops referring to its services at that
checkpoint. The provider files an `appeal` within the governed window, with
the digest of its evidence and the place where that evidence is kept; the
appeal electorate excludes the original proposer's group and the provider's.

### 12.3 Funded-feature prioritisation

A project's backlog has open proposals with standing pledges. The
`feature-priority` ballot is continuous: at each epoch checkpoint the tally
ranks proposals by pledged weight among funders of that project, and the
`backlog` hook publishes the order. A funder who moves a pledge changes the
next epoch's order, not the current one. A proposal that has ended leaves the
backlog at the next epoch.

### 12.4 Vulnerable node image

An advisory shows that a governed node image leaks role keys. Three council
members sign a `measurement-quarantine`; at its checkpoint every node on that
image leaves its pools, standbys are promoted ([roles.md](roles.md) §8), and
its hosting roles lapse. The image's maintainers tag a fix; two builders of
different related groups reproduce it and the image-signer key signs the
measurement. A `measurement-fast-add` ballot opens with ten sponsorships,
decides in 72 hours, and the upgrade window starts. The automatic
`measurement-quarantine-ratify` ballot passes within 7 days and the old
measurement is retired.
