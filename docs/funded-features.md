# letstrust.net — Funded features

> **Status: NORMATIVE** · Scope: rows `projects`, `feature-proposals`, `feature-pledges`, `work-claims`, `feature-acceptance`, `feature-disputes`, `payment-service`, `feature-payouts`, `pledge-refunds`
> Every part is built in the initial release. The money parts (§8 to §10) are built to the payment-service seam and proven by a conformance suite against a test double of that seam; they are **Dev complete, externally blocked** only on the outside party: a contracted payment service and the terms that govern it.
> Conflicts with this document are defects. Fix them here first.

---

Users fund the features they want; the funding orders the backlog;
developers on the network take the work and are paid from the funds pledged
to it. The network carries the decisions and the evidence. It never holds
money, keeps balances or issues anything of value: money moves only through a
third-party payment service, and the network records references to what that
service did.

## 1. What works before the payment service is connected

| Part | Without money | With money |
|---|---|---|
| Projects and maintainer sets | Complete | Unchanged |
| Proposals and acceptance criteria | Complete | Unchanged |
| Pledges | Signed pledges of intent, in the project's currency unit, counted as `declared` amounts | Each pledge backed by a payment-service authorisation or collected funds |
| Backlog order | By declared pledges | By backed pledges only |
| Claims, delivery, acceptance, disputes | Complete; acceptance decides reputation | Acceptance also issues the payout instruction |
| Payout, refunds | None | Through the payment service |

The no-money parts are useful on their own: a public, recountable order of
what the community wants built, and developer reputation from accepted work.

**Switch-over.** Payments are on from the checkpoint of the `rule-change`
outcome that sets the payment-service flag (the `payment-service` row). At
that checkpoint declared pledges stop counting. Funders have the governed
backing window (first value 30 days) to back them with a payment-service
authorisation. A claim open at that checkpoint is paid only from pledges
backed by its acceptance.

## 2. Projects

A project that accepts funded work registers with a signed
`project-registration`: the repository, the license, the maintainer set (the
accounts that accept deliveries, and how many must sign an acceptance), the
contribution rules, the currency unit for pledges, and the payout policy
once payments exist. Changing the
maintainer set needs the current set's threshold. letstrust.net registers its
own open-source projects first.

## 3. Proposals

A `feature-proposal` names the project, a title, a description, testable
acceptance criteria (the tests or behaviours a delivery must show), an
optional estimate, and a deadline for claims. Anyone with an account may
propose; the project's maintainers may mark a proposal with an
`out-of-scope` entry, signed by their threshold with a reason, which ends it
and releases its pledges: from that entry's position in the log on, they
count nowhere.

## 4. Pledges

- A `pledge` names the proposal, an amount and currency unit, and an expiry;
  it is signed by the account's authenticator and countersigned with its
  hybrid key. A later pledge by the same account on the same proposal replaces
  the earlier one; withdrawal is a later pledge of amount zero.
- A pledge counts only if its authenticator is an administrator of the
  account and its account key is bound, in the fold at the pledge's
  checkpoint ([voting.md](voting.md) §5).
- A pledge in a currency unit other than the project's is refused.
- Without payments, pledges are declared intent: they order the backlog and
  carry no obligation **[confirm]**.
- With payments, a pledge counts only with a `payout-reference` to the
  payment service's authorisation or collection for it (§8). The pledge itself
  has no payment field: the `payout-reference` is an entry of its own, refused
  until the payment service ships.
- **Backlog order** is the continuous `feature-priority` ballot
  ([voting.md](voting.md) §12.3): at each epoch, proposals ranked by pledged
  weight; the `backlog` hook publishes the order. The order is advice the
  maintainers publish against; it never forces a merge.

## 5. Claims

- A developer account claims a proposal with a `work-claim`: the plan, the
  share split if several developers work together, and an exclusivity window
  (governed bounds).
- A developer's open claims are limited by developer score
  ([reputation.md](reputation.md) §7). Claims on one proposal are exclusive
  within the window; a maintainer may allow parallel claims on a proposal.
- A claim lapses at the end of its window without a delivery; a lapsed claim
  counts against the developer's score (abandonment), unless the developer
  released it early with a `claim-release` signed by the developer.

## 6. Delivery and acceptance

1. The developer files a `delivery`: the change (a pull request or a commit
   reference), the evidence that each acceptance criterion holds (CI results,
   test names), and a signed statement of authorship.
2. The maintainers review under the project's own rules. Their threshold
   signs an `acceptance` that carries the merge commit identifier and the
   check results. The threshold signature asserts the merge; the network
   checks only that signature and the identifier's form, since the
   repository is outside the log. An acceptance below the maintainer
   threshold or without a merge commit identifier is refused. To refuse a
   delivery, the threshold signs a `delivery-refusal` with a reason.
3. The delivery's objection window opens: an `acceptance-objection` ballot
   opens automatically for funders (pledge-weighted, 7 days), and nothing is
   final or paid while it runs. If more than half of the total pledged weight
   objects, the acceptance is blocked and a dispute opens automatically (§7).
4. An unblocked acceptance is final. The developer's score gains the
   delivery; once payments exist, the payout instruction is issued (§9).

The maintainers accept, because they answer for the code; the funders can
block, because it is their money.

## 7. Disputes

A developer may dispute a refusal; funders may dispute an acceptance through
the objection ballot. The developer files a dispute within the governed
delivery-dispute window after a `delivery-refusal` (first value 14 days); a blocked
acceptance opens one automatically. A `dispute` ballot runs in two houses,
the maintainer set and the funders (pledge-weighted); both must agree to
overturn the current state, so a tie leaves the state as it was
**[confirm]**. The current state after a refusal is refused; after a blocking
objection it is blocked. If the dispute fails, the state stays as it was,
and a block that stands is "decided for the funders" in §10. The outcome is
final and logged, and has no appeal; it moves developer and maintainer reputation and, once
payments exist, decides the payout or refund. Evidence, conflict exclusion
and the penalty for disputes filed in bad faith follow
[disputes.md](disputes.md); the two-house ballot above is how this page's
disputes are decided.

## 8. Payments

The network never holds funds. The design assumes a third-party payment
service with connected accounts and held funds (a marketplace payment
product), in which:

- funders pay into the service, which holds the funds for the proposal;
- developers complete the service's identity and tax checks before they claim
  paid work;
- the service pays developers and refunds funders on instructions the network
  issues from logged outcomes;
- the network stores only the service's references (authorisation,
  collection, transfer, refund identifiers) in `payout-reference` and
  `refund-reference` entries, and verifies them against the service's API
  **[confirm]**.

**The seam.** One interface in this repository, `PaymentService`: authorise
or collect a pledge, transfer a payout, refund, and read a reference's state.
A conformance suite runs every flow of §8 to §10 against a test double of the
interface; the adapter for the chosen service passes the same suite against
that service's test environment.

Which service, who is the merchant of record, how funds are held, fees, tax
reporting, sanctions screening, chargebacks and the terms are recorded in
this section before the payment rows are built **[confirm: holding and paying
out other people's money may need money-transmission or escrow licensing
depending on the model and the jurisdiction; a processor's marketplace
product is designed to carry much of that, but the operator's obligations
under it must be confirmed by counsel]**.

## 9. Payout

On a final acceptance, the network issues one payout instruction per claim
share: amount = the proposal's collected pledges (less the service's fees, as
the terms state) times the share. The instruction is a logged
`payout-instruction`, appended as the outcome of the acceptance or dispute
that made the acceptance final; the payment service executes it; the
`payout-reference` closes it.

## 10. Refunds

| Event | Refund |
|---|---|
| Proposal out of scope, or deadline passed with no accepted delivery | Every pledge, in full less non-refundable service fees as the terms state |
| A pledge expires before any claim | That pledge |
| A pledge withdrawn before any claim | That pledge |
| A pledge withdrawn during a claim | Paid out if that claim's delivery is accepted; refunded if the claim lapses or is refused |
| Dispute decided for the funders | Every pledge on that proposal |

- A pledge's expiry cannot fall inside an open claim: it extends to the
  claim's end.
- A payment-service authorisation is collected when the proposal is
  claimed; a failed collection drops the pledge, which then counts nothing.

## 11. Reputation effects

| Event | Developer | Maintainers |
|---|---|---|
| Accepted delivery | Up, weighted by pledged weight, capped per epoch | — |
| Claim lapsed without release | Down | — |
| Dispute lost | Down | Down if the maintainers' refusal is overturned |
| Acceptance blocked by funders and upheld | Down | Down |
