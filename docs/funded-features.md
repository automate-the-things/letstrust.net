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
| Pledges | Signed pledges of intent, in a stated currency unit, counted as `declared` amounts | Each pledge backed by a payment-service authorisation or collected funds |
| Backlog order | By declared pledges | By backed pledges only |
| Claims, delivery, acceptance, disputes | Complete; acceptance decides reputation | Acceptance also issues the payout instruction |
| Payout, refunds | None | Through the payment service |

The no-money parts are useful on their own: a public, recountable order of
what the community wants built, and developer reputation from accepted work.

## 2. Projects

A project that accepts funded work registers with a signed
`project-registration`: the repository, the license, the maintainer set (the
accounts that accept deliveries, and how many must sign an acceptance), the
contribution rules, and the payout policy once payments exist. Changing the
maintainer set needs the current set's threshold. letstrust.net registers its
own open-source projects first.

## 3. Proposals

A `feature-proposal` names the project, a title, a description, testable
acceptance criteria (the tests or behaviours a delivery must show), an
optional estimate, and a deadline for claims. Anyone with an account may
propose; the project's maintainers may mark a proposal `out-of-scope` with a
reason, which ends it and releases its pledges.

## 4. Pledges

- A `pledge` names the proposal, an amount and currency unit, and an expiry;
  it is signed by the account's authenticator and countersigned with its
  hybrid key. A later pledge by the same account on the same proposal replaces
  the earlier one.
- Without payments, pledges are declared intent: they order the backlog and
  carry no obligation.
- With payments, a pledge counts only with a `payout-reference` to the
  payment service's authorisation or collection for it (§8).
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
  released it early.

## 6. Delivery and acceptance

1. The developer files a `delivery`: the change (a pull request or a commit
   reference), the evidence that each acceptance criterion holds (CI results,
   test names), and a signed statement of authorship.
2. The maintainers review under the project's own rules. Their threshold
   signs an `acceptance` once the change is merged on the project's main
   branch with its checks green.
3. An `acceptance-objection` ballot opens automatically for funders
   (pledge-weighted, 7 days): if more than half the pledged weight objects,
   the acceptance is blocked and goes to dispute (§7).
4. An unblocked acceptance is final. The developer's score gains the
   delivery; once payments exist, the payout instruction is issued (§9).

The maintainers accept, because they answer for the code; the funders can
block, because it is their money.

## 7. Disputes

A developer may dispute a refusal; funders may dispute an acceptance through
the objection ballot. A `dispute` ballot runs in two houses, the maintainer
set and the funders (pledge-weighted); both must agree to overturn the
current state, so a tie leaves the state as it was. The outcome is final and
logged; it moves developer and maintainer reputation and, once payments exist,
decides the payout or refund.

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
  `refund-reference` entries, and verifies them against the service's API.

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
the terms state) times the share. The instruction is a logged outcome; the
payment service executes it; the `payout-reference` closes it.

## 10. Refunds

| Event | Refund |
|---|---|
| Proposal out of scope, or deadline passed with no accepted delivery | Every pledge, in full less non-refundable service fees as the terms state |
| A pledge withdrawn before any claim | That pledge |
| A pledge withdrawn after a claim | Not refunded until the claim lapses or is refused |
| Dispute decided for the funders | Every pledge on that proposal |

## 11. Reputation effects

| Event | Developer | Maintainers |
|---|---|---|
| Accepted delivery | Up, weighted by pledged weight, capped per epoch | — |
| Claim lapsed without release | Down | — |
| Dispute lost | Down | Down if the maintainers' refusal is overturned |
| Acceptance blocked by funders and upheld | Down | Down |
