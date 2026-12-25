# letstrust.net — Disputes

> **Status: NORMATIVE** · Scope: rows `dispute-filing`, `dispute-panels`, `dispute-verdicts`, `dispute-appeals`, `dispute-abuse`, `dispute-assistant`
> Conflicts with this document are defects. Fix them here first.
> A dispute is decided by people who read the evidence: a small panel drawn at random from distinct groups, with one appeal. No token, no coin, no blockchain ledger: what is at risk is reputation, and every outcome is a logged entry anyone can recompute.

---

## 1. What a dispute is

A dispute is a typed claim by one party that another broke a duty the network
can check. It is decided by a panel (§5), not by a vote of all members. The
`complaint` ballot remains only for escalation and removal (§8).

| Kind | Claim | Typical respondent | Typical evidence |
|---|---|---|---|
| `service` | A service, offer or capacity was not delivered as stated, in whole or in part | Operator, provider node | Usage records, probe batches, attestation manifests, the stated terms ([trusted-services.md](trusted-services.md)) |
| `peering-breach` | A peer broke its agreement: drill, RPO, RTO, posture drift | Peer | Drill and failover entries ([peering.md](peering.md)) |
| `affiliation` | Two accounts or groups are related but undeclared | Accounts | Shared keys, addresses, organization proof, signing patterns ([admission.md](admission.md) §2) |
| `agent` | An agent acted outside its scopes or broke an engagement | The agent's controlling account | Agent audit records ([agents.md](agents.md) §8) |
| `naming` | A name or domain was hijacked or misused | Domain holder, record signer | DNS records and proofs ([dns.md](dns.md) §5) |
| `panel-conduct` | A panel member broke the rules of §10 | Panel member | Panel commits, reveals, verdicts, conflict declarations |

Funded-feature disputes between a developer and funders keep their own
two-house `dispute` ballot ([funded-features.md](funded-features.md) §7,
[voting.md](voting.md) §8). This page does not change them. They have no
appeal: the one appeal of this page is against a panel's verdict.

## 2. Principles

1. **Evidence only.** A panel decides on signed, logged evidence. An
   unproven accusation moves no score.
2. **People decide.** A verdict is signed by panel members, each with a
   hardware authenticator that proves a person was present. An assistant
   may sort and summarise (§11); it never signs a verdict.
3. **Independence.** Panels are drawn by a commit-reveal VRF over a
   co-signed checkpoint, under the same diversity caps as every pool,
   with conflicts excluded.
4. **Reputation at risk.** The losing side, a false accuser and a panel
   member whose verdict is overturned each take a reputation penalty. No
   deposit, no fee, no stake.
5. **One appeal.** Every verdict can be appealed once, to a larger and
   stricter panel. After that it is final, except escalation (§8).
6. **Bounded harm.** Rate limits per party and escalating penalties make
   repeated or coordinated filings expensive in reputation.

## 3. Filing and evidence

### 3.1 Filing

- A party files a `dispute-filing` within the dispute window after the
  event it names: kind, respondent, claimed severity (§4), the event's log
  entries or record digests, and the requested outcome.
- The filer is an account in its own name, or the account that controls
  the node, agent or service involved. The filer must meet the `members`
  electorate floor ([voting.md](voting.md) §8).
- **Acceptance window.** A consumer that has received a service holds its
  acceptance until the acceptance window ends: within it, the consumer may
  withhold its countersignature on the `usage-summary`
  ([reputation.md](reputation.md) §3) and file. After the window, the usage
  counts as accepted, and only a `service` filing with new evidence is
  admissible.
- **Automatic filings.** A measured miss of an offer's or service's
  service-level terms produces an `sla-breach` entry automatically, with no
  filing ([resource-offering.md](resource-offering.md) §6c). Beyond that, a
  probe-proven shortfall against signed service terms below the
  automatic-filing threshold (§4.2) files a `service` dispute on the
  consumer's behalf. The consumer may withdraw it within the response
  window.
- **Appeal of an `sla-breach`.** The provider appeals an `sla-breach` as a
  `service` dispute with itself as filer, within the `sla-breach` appeal
  window (§13).
- The respondent may answer within the response window with its own
  evidence. Silence is not an admission; the panel decides on what it has.

### 3.2 Evidence

Every piece of evidence is a `dispute-evidence` object: its digest goes to
the log, and its body is encrypted to the dispute's panel and the parties.

| Field | Meaning |
|---|---|
| Dispute | The filing's digest |
| Submitter | The party that submits it |
| Collector | The admitted node that collected it, and its capability-record digest at collection |
| Collected at | The median of the witness times (§3.3) |
| Content | Encrypted body, or log entry references for evidence already public |
| Witnesses | The `witness-attestation` objects (§3.3) |

- **Attested collection.** Evidence a node collects (probe results, request
  logs, measured responses) is signed by that node's role key under the
  custody rule ([roles.md](roles.md) §4) while its attestation verdict
  affirms. Evidence signed by a node whose verdict failed at that time is
  refused with `collector-not-attested`.
- **Party statements** are accepted, signed by an account key, and weigh
  only as statements: a panel cannot uphold a claim on statements alone.
- **Storage.** Bodies are kept in secure storage
  ([secure-storage.md](secure-storage.md)) as three replicas in different
  related groups for the evidence retention period, then deleted. Their
  digests stay in the log.

### 3.3 Witness timestamps

- Each evidence digest is countersigned by three witnesses: admitted nodes
  of three related groups other than the parties', assigned from the
  checkpoint like probers ([reputation.md](reputation.md) §4). Each signs
  the digest and its own clock reading in a `witness-attestation`.
- The evidence time is the median of the three readings. Readings more
  than the witness tolerance from the median are discarded; with fewer
  than two left, the evidence is refused with `witness-disagreement`.
- **No backdating.** An evidence time earlier than the dispute event
  minus the tolerance, or a digest first seen in the log more than one
  checkpoint interval after its evidence time, is refused with
  `evidence-backdated`.

### 3.4 Corroboration

A claim of a given severity needs that many corroborations: evidence from
admitted nodes of distinct related groups, other than the filer's, that
independently show the same fault.

| Severity | Corroborations needed |
|---|---|
| Minor | 0 |
| Moderate | 2 |
| Major | 3 |
| Severe | 5 |
| Critical | 5 |

A claim short of its count is decided at the highest severity its
corroborations support.

## 4. Severity and partial delivery

### 4.1 Severity

| Severity | Examples | Respondent's penalty weight if upheld | Further effect |
|---|---|---|---|
| Minor | Late response, short outage within the terms' tolerance | 0.05 | — |
| Moderate | Repeated outages, a stated attribute contradicted by probes | 0.15 | — |
| Major | Service not delivered, peering drill skipped, undeclared affiliation | 0.30 | — |
| Severe | Data loss, a false statement about custody or hardware | 0.30 | A `delisting` ballot opens automatically; rule roles held by the respondent's nodes lapse |
| Critical | Key or data exfiltration, a forged object | 0.30 | As Severe, and the security council is notified for quarantine review ([trust-roots.md](trust-roots.md) §5) |

A penalty weight enters the respondent's dispute component as a failure of
that weight in the epoch the outcome counts, and decays with the disputes
half-life ([reputation.md](reputation.md) §5).

### 4.2 Partial delivery

A `service` panel finds the delivered share, not only "delivered or not".

| Level | Delivered share | Outcome |
|---|---|---|
| Near-complete | 90 % to 99 % | Upheld as Minor if below the minimum acceptable share, else dismissed |
| Substantial | 70 % to 89 % | Upheld as Minor |
| Partial | 50 % to 69 % | Upheld as Moderate |
| Minimal | 25 % to 49 % | Upheld as Major |
| Negligible | Below 25 % | Upheld as Major, or as the claimed severity if corroborated |

- The minimum acceptable share and the automatic-filing threshold are
  governed (§13).
- A `service` outcome also records the delivered share in the
  `dispute-outcome`, so usage that was delivered still counts for the
  respondent at that share.
- A `service` outcome over an epoch that already carries an `sla-breach`
  entry replaces the automatic reputation effect of that entry instead of
  adding to it ([resource-offering.md](resource-offering.md) §6c).

## 5. Panels

### 5.1 The panel pool

The panel pool is a rule role ([roles.md](roles.md) §1):
an account that opts in and meets the rule is in the pool.

| Rule | First value |
|---|---|
| `member` score | ≥ 0.80 |
| Account age | ≥ 90 days |
| Controlled nodes' uptime, if any | ≥ 99 % |
| Active disputes at once | At most 10 |
| Open penalties | None as respondent or false accuser within the disputes half-life |
| Hardware authenticator | Required for every verdict (user presence) |
| Panel VRF key | Registered by a `panel-enrol` entry, signed by the account key |

### 5.2 The draw

The draw is a commit-reveal VRF, seeded by the first co-signed checkpoint
after the filing.

1. **Snapshot.** The eligible set is the panel pool at the filing's
   checkpoint, minus excluded accounts (§5.3).
2. **Commit.** During the commit window, each eligible account that is
   willing to serve appends a `panel-commit`: the digest of its VRF output
   over (dispute digest ‖ seed checkpoint root) and a 32-byte blinding
   value. Accounts cannot see the seed's effect on others before
   committing.
3. **Reveal.** Reveals open only after the next co-signed checkpoint
   following the commit window. Each committer appends a `panel-reveal`:
   the VRF output, its proof and the blinding value. A commit with no
   matching reveal in the reveal window is a missed duty (§10).
4. **Rank and cap.** Valid reveals are ranked by VRF output. The draw takes
   candidates in rank order; a candidate that would break a cap (§5.4) is
   skipped for the next. The first panel-size candidates form the panel;
   the next ones form its standby, in order.
5. **Record.** The `panel-draw` entry lists the panel, the standby, the
   seed checkpoint and the skipped candidates with the cap each would have
   broken. Anyone recomputes it from the log.

```mermaid
sequenceDiagram
  autonumber
  participant F as Filer
  participant L as Transparency log
  participant P as Eligible accounts
  participant R as Anyone (recompute)
  F->>L: dispute-filing
  L-->>P: next co-signed checkpoint = seed
  P->>L: panel-commit (digest of VRF output and blinding), commit window
  L-->>P: next co-signed checkpoint closes commits
  P->>L: panel-reveal (VRF output, proof, blinding), reveal window
  L->>L: rank reveals, apply caps and exclusions
  L-->>F: panel-draw (panel, standby, skipped with reason)
  R->>L: read entries, verify proofs, recompute the draw
```

### 5.3 Conflict exclusion

These accounts are never eligible for a dispute:

- the parties, and every account in the parties' related groups;
- accounts linked to the same organization as a party
  ([federation.md](federation.md) §2);
- accounts that served on a panel in a dispute between the same two
  parties within the pair cooldown;
- accounts that filed or answered a dispute against a party within the
  disputes half-life;
- accounts still in their panel cooldown after their last verdict;
- for an appeal, every member of the first panel.

A panel member who finds an undeclared conflict declares it and is replaced
by the next standby. An undeclared conflict found later is panel misconduct
(§10).

### 5.4 Diversity caps

The caps of every pool apply to a panel, each as a share of the panel
with at least one seat ([roles.md](roles.md) §7): related group,
organization and /24 or /48 at most one seat; ASN and country at most the
greater of their share and two seats; TPM or chip manufacturer of the
members' controlled nodes at most 30 %; trust roots fewer than the panel
size minus its quorum. A panel spans at least two countries, and no country
holds more than 60 % of it.

### 5.5 Panel size and fallback

| Attempt | Panel | Quorum |
|---|---|---|
| First | 7 | 5 |
| Not enough eligible candidates under the caps | 5 | 3 |
| Still not enough | 3 | 2 |
| Still not enough | Escalation (§8) | — |

An appeal panel is the first panel's size plus two (§7).

## 6. Deliberation and verdict

- The panel reads the evidence, may request one more submission from each
  party within the response window, and may ask the assistant for a
  triage summary (§11).
- Each member appends a `panel-verdict` within the verdict deadline:
  uphold or dismiss, the severity, the delivered share for `service`, and a
  short reason class. The verdict is signed with the member's account key
  and asserted with its hardware authenticator, so a person approved it.
- **Outcome.** When the quorum of verdicts is in, the majority decides. A
  tie dismisses. The outcome is a `dispute-outcome` entry, appended by each
  publisher and counted at the publisher threshold within the outcome
  window, like every outcome ([voting.md](voting.md) §6).
- **Replacement.** A member that has not voted by half the verdict
  deadline is replaced by the next standby, and the member misses a duty.
  If the quorum cannot be reached by the deadline, the dispute escalates
  (§8).
- Verdicts are public as outcome, severity and reason class. Evidence
  stays at the member disclosure level ([reputation.md](reputation.md) §9).

```mermaid
flowchart TD
  F[dispute-filing within the dispute window] --> E[evidence: attested collection, witnesses, corroboration]
  E --> D[panel draw: commit-reveal VRF, caps, exclusions]
  D -->|panel formed| V[verdicts by quorum, user presence]
  D -->|no panel at size 3| X[escalation: complaint ballot]
  V --> O[dispute-outcome at the publisher threshold]
  O --> A{appeal within the appeal window?}
  A -->|no| R[final: reputation inputs]
  A -->|yes| AP[appeal panel: size plus two, stricter floor]
  AP -->|upheld| R
  AP -->|reversed| RV[outcome reversed; majority of first panel penalised]
  RV --> R
  V -->|split, or assistant flags a hard case| X
  X --> R
```

## 7. Appeal

- Either party may file one `dispute-appeal` within the appeal window
  after the outcome counts. Grounds: new evidence that was not available
  in time, a procedural error (a broken cap, an undeclared conflict, a
  missed window), bias shown by a pattern of verdicts, or a clear error on
  the evidence.
- The appeal panel is drawn as in §5.2, excludes the first panel, has two
  more seats than the first panel, and needs a `member` score of at least
  0.90.
- **Reversal.** An appeal that reverses the outcome appends a new
  `dispute-outcome` that replaces the first one from its checkpoint on. Each
  member of the first panel's majority takes the overturned-verdict penalty
  (§10).
- **No second appeal.** The appeal outcome is final, except escalation of a
  Critical dispute (§8).

## 8. Escalation and removal

The `complaint` ballot of all members ([voting.md](voting.md) §8) is used
only here: to escalate what a panel cannot decide and to remove.

| Trigger | What happens |
|---|---|
| No panel can be formed at size 3 | A `complaint` ballot opens automatically on the dispute |
| A panel splits with no majority of the quorum by the deadline | As above |
| A panel member or the assistant flags a hard case and two members agree | As above |
| A Critical outcome after appeal | The security council may open a `complaint` ballot to confirm a removal |
| Repeat offender: upheld disputes against the same subject reach the repeat count within the repeat window | Each further penalty is multiplied by the repeat multiplier, and a `delisting` ballot opens automatically |
| A panel member reaches the removal rule (§10) | The member is removed from the pool; a `complaint` ballot confirms a permanent removal |

- A `complaint` outcome appends a `dispute-outcome`.
- **Automatic kinds.** The `complaint` and `delisting` ballots opened here
  are automatic kinds of [voting.md](voting.md) §8: they need no
  sponsorship, and both are commit-then-reveal ([voting.md](voting.md) §5).
- **Human review.** Escalation always ends with people: a panel, a member
  ballot, or the security council. No automatic rule upholds a Severe or
  Critical claim without a panel or ballot.

## 9. False accusations

A dismissed filing found to be without basis (the panel marks it
`unfounded`, not merely unproven) costs the filer reputation. Sponsors of a
`complaint` or `delisting` ballot that someone proposed share the filer's
penalty when it fails; a ballot that opens automatically has no sponsors.

| Offence count within the repeat window | Filer's penalty weight | Filing suspension |
|---|---|---|
| 1 | 0.05 | — |
| 2 | 0.10 | — |
| 3 | 0.15 | 24 hours |
| 4 | 0.20 | 7 days |
| 5 or more | 0.30 | 30 days |

| Pattern | Detection | Effect |
|---|---|---|
| Rapid filing | More than 3 filings in one hour by one related group | Filings beyond the limit are refused with `filing-rate`; the group's next unfounded filing counts double |
| Repeated pair | A second filing between the same two parties within the pair cooldown | Needs one more corroboration than its severity |
| Coordinated accusers | Filings against one respondent from groups whose filing times on the log correlate above the governed bound of this page's own measure | Filings are merged into one dispute; if dismissed as unfounded, every filer takes the penalty |

## 10. Panel members: reputation at risk

Serving on a panel is a role with duties. A panel member puts its `member`
score at risk on every verdict. This replaces any deposit by judges.

| Fault | Evidence | Effect |
|---|---|---|
| Verdict overturned on appeal | The appeal's `dispute-outcome` | Penalty weight 0.10 and removal from the pool for the removal term; a second overturn within the repeat window removes it for good |
| Missed duty (no reveal, no verdict in time) | Missing entries | Penalty weight 0.05; misses in 3 of the last 10 draws remove it for the removal term |
| Undeclared conflict | A conflict of §5.3 shown later | 30-day removal; the verdict is reopened by appeal without a window |
| Biased pattern | Verdicts that deviate from the final outcome in a governed share of the last 20, and an appeal panel finding of bias | 90-day removal |
| Collusion | Correlated verdicts or communication with a party shown by evidence | Permanent removal, confirmed by `complaint` |

A member also observes a panel cooldown between verdicts, and serves on at
most the governed number of panels per week and per month.

## 11. Assistant

An assistant may help a panel. It decides nothing.

- **What it may do.** Check evidence signatures, witness times and
  corroboration counts; summarise each side; point to the entries and
  terms that matter; propose a severity and a delivered share with a
  confidence value.
- **What it may not do.** Sign or append a verdict; see evidence before
  the panel is drawn; contact a party; act on any dispute without a panel.
- **Measured.** It runs as a measured unit on a confidential host
  ([roles.md](roles.md) §1) whose model and code are on the governed
  measurement list. Its output is signed by that unit and carries the
  model's digest. Output from an unlisted measurement is refused with
  `assistant-not-listed`.
- **Hard cases.** A confidence below the escalation confidence is shown to
  the panel as a hard case; two panel members may then escalate (§8).
- **Bias audit.** For each listed model, publishers compute a chi-squared
  test of the agreement between its proposals and final outcomes across
  respondent classes over the last audit sample of decisions. A statistic
  above the critical value is a violation; three violations remove the model
  from the list by rule.
- **Approval.** A model joins the list by `rule-change`
  ([voting.md](voting.md) §8) after a trial: a governed number of past
  disputes, including a governed share of adversarial cases, with agreement
  with the panels' outcomes at or above the trial agreement. At least two
  model architectures stay on the list, so one model's blind spot is not
  every panel's.

## 12. Records

| Object or entry | Signer | Stored in |
|---|---|---|
| `dispute-filing` | Filer's account key | Log |
| `dispute-evidence` | Submitter; collector's role key for collected evidence | Digest in the log; body in secure storage |
| `witness-attestation` | Witness node's role key | Log |
| `panel-enrol` | Account key; registers the panel VRF key | Log |
| `panel-commit`, `panel-reveal` | Panel VRF key, under the account | Log |
| `panel-draw` | Each publisher; counts at the publisher threshold | Log |
| `panel-verdict` | Panel member's account key, with authenticator assertion | Log |
| `dispute-appeal` | Appellant's account key | Log |
| `assistant-triage` | The assistant unit's key, with model digest | Digest in the log; body encrypted to the panel |
| `dispute-outcome` | Each publisher; counts at the publisher threshold | Log ([signed-objects.md](signed-objects.md) §5) |

Typed refusals: `dispute-window-closed`, `filer-below-floor`,
`collector-not-attested`, `witness-disagreement`, `evidence-backdated`,
`filing-rate`, `panel-conflict`, `assistant-not-listed`,
`appeal-window-closed`, `appeal-exhausted`.

## 13. First values

Every value below is governed, changed only by `rule-change`, and part of
the `network-genesis` input. Values marked **[confirm]** are proposed here
and wait for the network to settle them.

| Parameter | First value |
|---|---|
| Dispute window | 48 hours after the event; bounds 24 hours to 7 days |
| Acceptance window | 72 hours (3 epochs) after delivery **[confirm]**; [resource-offering.md](resource-offering.md) §6d uses the same value |
| `sla-breach` appeal window | 1 epoch after the entry **[confirm]** |
| Response window | 72 hours after the filing **[confirm]** |
| Evidence retention | 1 year, three replicas |
| Witnesses per evidence, tolerance | 3; 5 seconds from the median |
| Corroborations by severity | 0, 2, 3, 5, 5 (§3.4) |
| Penalty weights by severity | 0.05, 0.15, 0.30, 0.30, 0.30 (§4.1) |
| Minimum acceptable delivered share | 80 % |
| Automatic-filing threshold | Below 50 % delivered |
| Panel size and quorum | 7 and 5; fallback 5 and 3, then 3 and 2 |
| Panel pool rule | §5.1 |
| Commit window, reveal window | 10 minutes each, reveal after the next co-signed checkpoint **[confirm]** |
| Blinding value | 32 bytes |
| Panel VRF | ECVRF-EDWARDS25519-SHA512-TAI (RFC 9381) **[confirm]** |
| Verdict deadline | 72 hours after the draw |
| Pair cooldown | 7 days |
| Panel cooldown | 48 hours; at most 5 panels per week and 15 per month |
| Country spread | At least 2 countries; at most 60 % from one |
| Appeal window | 72 hours after the outcome counts |
| Appeal panel floor | `member` 0.90; first panel's size plus two |
| Repeat window, repeat count, multiplier | 90 days; 3 upheld disputes; 1.5× **[confirm]** |
| False-accusation weights | 0.05, 0.10, 0.15, 0.20, 0.30 (§9) |
| Rapid-filing limit | 3 filings per hour per related group |
| Overturned-verdict penalty and removal term | 0.10; 90 days **[confirm]** |
| Assistant escalation confidence | 0.70 |
| Bias audit | 1,000 decisions; critical value 3.841 (one degree of freedom, 5 %); 3 violations remove |
| Model trial | 1,000 past disputes, 10 % adversarial, 95 % agreement; at least 2 architectures listed |

## 14. Built on

- Panels draw from the log's co-signed checkpoints
  ([architecture.md](architecture.md) §8a) and the diversity caps of
  [roles.md](roles.md) §7.
- Outcomes count at the publisher threshold of [voting.md](voting.md) §6
  and feed the dispute component of [reputation.md](reputation.md) §5.
- Escalation uses the `complaint`, `delisting` and `appeal` ballots of
  [voting.md](voting.md) §8.
- Evidence bodies live in [secure-storage.md](secure-storage.md); the
  assistant is a measured unit under [roles.md](roles.md) §1.
- This page is owned by the network's maintainers; its rows are in
  [SPEC.md](SPEC.md).
