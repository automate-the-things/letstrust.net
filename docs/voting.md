# letstrust.net — The voting component

> **Status: NORMATIVE** · Scope: rows `ballots`, `ballot-rules`, `ballot-effects`, `ballot-anti-abuse` and every row that uses a ballot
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
| `subject` | What is decided, as a typed payload of the kind (a certificate, a role and holder, a listing, a project backlog) |
| `options` | Two or more named options; a kind may fix them (`yes`, `no`) |
| `electorate` | A rule (§3) evaluated at the snapshot checkpoint |
| `weight` | A rule (§3) |
| `quorum` | Minimum participation: a share of the electorate's total weight and a minimum count of distinct voters |
| `threshold` | The winning rule: a share of the weight cast on decisive options (abstain is not decisive) |
| `period` | Opening and closing checkpoints, as log positions with a minimum wall-clock span |
| `snapshot` | The checkpoint at which electorate and weights are fixed (the opening checkpoint) |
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
| `seat(role)` | The current holders of a seat role |
| `maintainers(project)` | The registered maintainer set of a project |

| Weight rule | Weight of one entry |
|---|---|
| `equal` | 1 |
| `pledge` | The amount of the entry's standing pledge on the subject at the snapshot, in the subject's currency unit as recorded by the payment service; zero before payments are enabled, when pledges count as declared amounts only ([funded-features.md](funded-features.md) §4) |
| `reputation-capped` **[new]** | The entry's reputation, capped so no entry exceeds a governed share of the total |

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
| Open | Sponsorship complete; the snapshot is the checkpoint that carries the last sponsorship | The closing checkpoint |
| Closed | The closing checkpoint | The `outcome` entry counts (decided), or the quorum was not met (failed) |
| Decided | The outcome counts | Never; a decision is changed only by a new ballot |
| Applied | The effect hook has run | Never |
| Lapsed, Failed, Withdrawn | — | Never |

```mermaid
stateDiagram-v2
  [*] --> Proposed: ballot logged
  Proposed --> Open: sponsorships complete (snapshot fixed)
  Proposed --> Lapsed: sponsorship window passes
  Proposed --> Withdrawn: proposer withdraws
  Open --> Closed: closing checkpoint
  Closed --> Decided: outcome at publisher threshold, co-signed
  Closed --> Failed: quorum not met or tie
  Decided --> Applied: effect hook runs once
  Applied --> [*]
  Lapsed --> [*]
  Failed --> [*]
  Withdrawn --> [*]
```

- **Sponsorship.** A ballot opens only with sponsorships from a governed
  number of distinct electorate entries of other related groups than the
  proposer's. Sponsorship says the question deserves a vote, not how to vote.
- **Withdrawal.** A proposer may withdraw only before the ballot opens.
- **Supersession.** Two open ballots of one kind on one subject are refused;
  the second waits.

## 5. Votes

- A `vote` names the ballot, one option (or `abstain`), and the voter's
  electorate entry; it is signed by an administrator authenticator of the
  voting account and countersigned with the account's hybrid key.
- A later vote by the same entry replaces its earlier one until the ballot
  closes; the tally counts the last vote at or before the closing checkpoint.
- A vote outside the period, from outside the electorate, on an option not
  in the ballot, or with a bad signature is refused by the log appender and,
  if present anyway, ignored by every tally.

## 6. Tally and outcome

- The tally is a pure function: ballot, snapshot state, votes between the
  opening and closing checkpoints, the kind's rule-set version.
- Publishers ([roles.md](roles.md)) each append an `outcome` with the result
  and the tally inputs' digest; the outcome counts when the governed publisher
  threshold of identical outcomes is under a co-signed checkpoint.
- Anyone runs the tally command against the log. A published outcome that
  differs from the recount is a provable fault: the recount and the log
  positions are the proof, and the publishers that signed it lose the role by
  rule ([reputation.md](reputation.md) §6).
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
| `seat` | Grants or removes a seat role holder |
| `rule` | Replaces a rule role's rule, a rule set (score, ballot kind) or a governed parameter within its bounds |
| `measurement` | Adds or retires a governed measurement |
| `delist` | Delists or reinstates a listing, a node or an operator |
| `backlog` | Re-orders a project's funded backlog |
| `acceptance` | Confirms or blocks a delivery's acceptance |
| `dispute` | Settles a dispute (reputation and, once payments exist, the payout instruction) |
| `ballot-kind` | Registers, changes or retires a ballot kind |

The `ballot-kind` hook is itself governed by the strictest kind (§8), so the
rules cannot be loosened by a weaker vote.

## 8. Registered kinds

| Kind | Electorate | Weight | Quorum | Threshold | Period | Effect |
|---|---|---|---|---|---|---|
| `trust-root-change` | `operators` | `equal` | 20 % and 10 voters | > 50 % yes | 14 days | `trust-root` |
| `quarantine-ratify` | `operators` | `equal` | 10 % and 5 voters | > 50 % yes keeps it | 7 days | `trust-root` |
| `seat` | `operators` | `equal` | 20 % and 10 voters | > 50 % | 14 days | `seat` |
| `rule-change` | `operators` | `equal` | 25 % and 10 voters | ≥ 2/3 | 21 days | `rule`, `measurement` |
| `delisting` | `members` | `equal` | 10 % and 10 voters | > 50 % | 7 days | `delist` |
| `appeal` | `members`, excluding the original proposer's group and the subject's | `equal` | 10 % and 10 voters | > 50 % to reverse | 7 days | `delist`, `dispute` |
| `feature-priority` | `funders(project)` | `pledge` | none | ranking by weight | continuous, re-tallied each epoch | `backlog` |
| `acceptance-objection` | `funders(feature)` | `pledge` | none | > 50 % of pledged weight objects | 7 days | `acceptance` |
| `dispute` | `maintainers(project)` and `funders(feature)` in two houses | `equal` and `pledge` | each house 1 voter | both houses > 50 % | 14 days | `dispute` |
| `ballot-kind-change` | `operators` | `equal` | 30 % and 20 voters | ≥ 2/3 | 28 days | `ballot-kind` |

The numbers are the first governed values **[new]**, changed only by
`rule-change`. Until the electorate meets the hand-over criteria in
[trust-roots.md](trust-roots.md) §3, an outcome of the kinds `trust-root-change`,
`seat`, `rule-change` and `ballot-kind-change` also needs the genesis key
set's countersignature.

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
| Vote spam | One counted vote per entry; replacing votes rate-limited per entry; votes outside the electorate refused at append |
| Sybil voters | Identity-based electorates count related groups once; `operators` needs an admitted hardware root with tenure and reputation; `members` needs account age and reputation ([reputation.md](reputation.md) §7) |
| Last-minute swing by new identities | Electorate and weight fixed at the snapshot |
| Bought votes | The network has no value to buy them with; trust-root, seat and rule kinds use `equal` weight; pledges weigh only funding decisions |
| A hostile majority | The `ballot-kind-change` threshold; council quarantine cannot add trust; any change to trust roots is logged and recountable, and a participant may refuse to follow the network (leave) |

## 12. Worked instances

### 12.1 Trust-root change

An operator proposes adding a TPM vendor's new endorsement CA with purpose
`tcg-ek`. Ten operators of other related groups sponsor it. It opens at the
checkpoint carrying the tenth sponsorship; electorate `operators` is fixed
there (say 180 entries). Over 14 days 61 operators vote: 40 yes, 18 no, 3
abstain. Quorum: 61 ≥ 36 (20 %) and ≥ 10; threshold: 40 / 58 > 50 %. Three
publishers append identical outcomes; at the next co-signed checkpoint the
`trust-root` hook adds the certificate as active. Every Verifier of the
network loads it on its next sync ([trust-roots.md](trust-roots.md) §7).

### 12.2 Provider delisting

A consumer proposes delisting a provider whose declared jurisdiction
contradicts its measured region, attaching the two claims. Sponsorship from
ten members of other groups opens it; `members` votes; a majority delists. The
`delist` hook appends a `delist` entry with a term; search drops the
provider's listings and the gateway stops referring to its services at that
checkpoint. The provider files an `appeal` within the governed window; the
appeal electorate excludes the original proposer's group and the provider's.

### 12.3 Funded-feature prioritisation

A project's backlog has open proposals with standing pledges. The
`feature-priority` ballot is continuous: at each epoch checkpoint the tally
ranks proposals by pledged weight among funders of that project, and the
`backlog` hook publishes the order. A funder who moves a pledge changes the
next epoch's order, not the current one.
