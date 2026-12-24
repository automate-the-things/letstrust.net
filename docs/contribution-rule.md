# letstrust.net — The contribution rule

> **Status: NORMATIVE** · Scope: rows `contribution-rule`, `contribution-enforcement`, `contribution-allowance`, `class-substitution`
> Conflicts with this document are defects. Fix them here first.
> A member that consumes under the barter arrangement gives the network back a multiple of what it consumes, so capacity grows with load. The multiple is a governed parameter. This page states the rule, the arithmetic behind its value, and how it is enforced without ever destroying stored data.

---

## 1. The rule

For every related group `g` consuming resource class `c` under barter, at each
epoch:

```
proven_offered(g, c)  ≥  M(c) × allocated(g, c)
```

- `allocated(g, c)` is what the network actually holds or runs for `g` in
  class `c`, measured **raw**: every replica, parity block and reserved unit
  the consumer's redundancy setting causes counts against the consumer. A
  consumer storing 20 GB with three replicas is allocated 60 GB. It is a fold
  of the logged usage summaries and, for secure storage, of the token
  issuer's `storage-issuance` entries ([secure-storage.md](secure-storage.md)
  §6a).
- `proven_offered(g, c)` is the capacity `g`'s nodes offer in class `c` and
  that capacity proofs covered over the epoch, time-averaged, including
  capacity already used by other consumers ([resource-offering.md](resource-offering.md) §4).
  Offered capacity nobody consumes yet counts in full once proven.
- `M(c)` is the multiple, first value **2** for every class.
- Capacity offered by `g` never serves `g` itself (anti-affinity), so the rule
  can only be met by capacity others can use.

## 2. The arithmetic

Let `N` be the raw bytes per logical byte of the consumer's storage profile
([secure-storage.md](secure-storage.md) §3a): the replica count, or for a
dispersed object `(n / k) × r × (1 + decoy ratio)`; `o` the storage overhead for metadata and
rebalancing headroom, `u` the fill ceiling the network keeps on any node so
it can absorb failures, and `a` the share of offered capacity online and
proven at a given time. First estimates **[new; to be measured in the stage 0
load tests]**: `o = 0.10`, `u = 0.80`, `a = 0.90`.

Raw capacity the network needs per logical byte stored:

```
R = N × (1 + o) / (u × a)
```

| Storage profile | N | R |
|---|---|---|
| `replicated` (3 replicas) | 3.00 | 3 × 1.1 / 0.72 = **4.58** |
| 2 replicas (owner profile) | 2.00 | 2 × 1.1 / 0.72 = **3.06** |
| `archive` (AONT-RS 10 of 14, decoys 0.10) | 1.54 | 1.54 × 1.1 / 0.72 = **2.35** |
| `standard` (AONT-RS 6 of 10, decoys 0.25; the default) | 2.08 | 2.08 × 1.1 / 0.72 = **3.18** |
| `sensitive` (AONT-RS 7 of 12, decoys 0.50) | 2.57 | 2.57 × 1.1 / 0.72 = **3.93** |
| `critical` (AONT-RS 6 of 10, `r = 2`, decoys 0.25) | 4.17 | 4.17 × 1.1 / 0.72 = **6.37** |

**If the multiple were applied to logical bytes** (the 20 GB example with
40 GB offered), a 2x rule would supply 2 raw bytes per logical byte against
the 2.35 to 6.37 needed across the named profiles: the network would run out of
capacity as it grew. Even 3x falls short with three replicas.

**Applied to raw allocation** (this page's rule), the network needs only
enough to cover overhead, fill ceiling and availability:

```
M_min = (1 + o) / (u × a) = 1.1 / 0.72 = 1.53
```

Any `M ≥ 1.53` is self-sustaining whatever redundancy each consumer chooses,
because the consumer's own redundancy choice is already in its allocation.
The surplus above `M_min` pays for members who consume without hosting
(§5). If a share `s` of all allocation comes from members who offer nothing:

```
M × (1 − s) ≥ 1.53   ⇒   s ≤ 1 − 1.53 / M
```

| Multiple | Non-hosting share the network can carry | Cost to a hosting member |
|---|---|---|
| 2x | 23.5 % | Offers twice its raw allocation |
| 3x | 49.0 % | Offers three times; a member storing 20 GB at three replicas offers 180 GB |

**The rule is 2x on raw allocation.** It is self-sustaining with margin,
it carries about a quarter of the load from phones, laptops and other
non-hosting members, and it keeps the entry cost low. A ballot raises it to 3x
when the share of non-hosting allocation approaches 20 % or proven free
capacity falls below 25 % of proven capacity; both figures are published each
epoch on the network status page.

## 3. Units and substitution between classes

- The rule is per class: storage offsets storage, compute offsets compute.
- **Substitution**: a governed table lets a group cover at most
  50 % of one class's obligation with surplus proven capacity of another
  class, at a fixed ratio per pair (for example GPU-hours against
  storage byte-months). The ratios are set and changed only by `rule-change`
  ballots, are published, and apply only to meeting the rule. They are not an
  exchange: nothing is traded, transferred or priced, and the cap keeps every
  class's supply tied to its own demand.
- Substitution is allowed with the 50 % cap, so a member with GPUs
  and no spare disk can still store data, while storage supply still grows
  with storage demand.

## 4. Newcomers

- A new member consumes within the allowance (§5) once it is at the
  allowance floor; before that only through pooling or premium.
- Its offered capacity counts as soon as the first epoch's proofs cover it
  (one epoch, first value one day); offered capacity does not have to be used
  by anyone to count.
- A newcomer grace of seven epochs from its first allocation: a shortfall in
  that window throttles nothing.

## 5. Members who cannot host

| Way | How |
|---|---|
| Allowance | Each related group with an account at the allowance floor (a governed account age and reputation, first values those of the `delisting` electorate) gets one small governed allowance per class (first values: 5 GB storage raw, 10 vCPU-hours a month) that needs no offer. The total of all allowances is capped at a governed share of (surplus above `M_min` − frozen bytes carried), so allowances and frozen data together never exceed the surplus; frozen bytes carried are published on the network status page next to the non-hosting share |
| Pooling in a related group | An organisation or household is one related group: its server's offer covers its phones and laptops |
| Premium | The member pays a provider through the payment service ([resource-offering.md](resource-offering.md) §6); premium allocation is outside the rule |
| Provider-hosted service | A provider runs a trusted service for the member under premium terms |

There is no sponsorship across related groups: it would make capacity
transferable, which §7 of the offering page forbids.

## 6. Enforcement

| State | Enters when | Effect |
|---|---|---|
| Compliant | The rule holds | None |
| Short | The rule fails at an epoch | Existing allocations continue; the shortfall is covered by the group's available balance first ([resource-offering.md](resource-offering.md) §7, and below); new allocations in the class are refused (`contribution-short`) once available reaches zero; renewals of existing secure-storage leases are not new allocations ([secure-storage.md](secure-storage.md) §9) |
| Notice | Short for a governed number of epochs (first value 7) | A signed notice to the group's administrators; allocations stop growing; 30 days to restore |
| Frozen | Notice period ends without compliance; or the member is revoked or delisted, for its own data ([resource-offering.md](resource-offering.md) §3a) | Data becomes read-only and export-only; replicas are kept at the minimum durable factor (first value 2 across two operators), and a dispersed secure-storage object keeps its `n` fragments at its chosen `r`; running units are stopped and their state kept; new allocations in every class refused; the frozen bytes are carried by the network surplus and shown in the group's reputation |
| Restored | The rule holds again | Frozen data is writable again and re-replicated to its chosen factor |

**Covering a shortfall.** Covering a shortfall of `x` units for one epoch
consumes `x × epoch length` from the balance. The fold subtracts covered
shortfall over the horizon:

```
available = served − consumed − covered
```

The balance covers nothing once available reaches zero.

**Data safety.** No accounting state deletes or corrupts stored data. Data
leaves the network only by its owner's signed deletion, by the end of an
agreement whose term the owner signed ([peering.md](peering.md)), by expiry
of a lease whose term the owner signed ([secure-storage.md](secure-storage.md)
§9), or by a legal order handled under the network's terms. Export is always available in
every state.

## 7. Gaming

| Attack | Defence |
|---|---|
| Offering junk or phantom capacity | Placement-backed proofs: only capacity written to and read back counts; a failed proof lowers proven capacity to what the node still holds, and lowers reputation |
| Offering, then withdrawing after the check | Proven capacity is time-averaged over the epoch; withdrawal of capacity holding replicas before an announced drain completes triggers re-placement and a delivered-versus-stated penalty; an orderly drain is not penalised ([resource-offering.md](resource-offering.md) §3a) |
| Self-consumption loops | Own offers never serve own allocations; usage within a related group earns nothing |
| Barter loops between two groups | Symmetric loops net to zero in both balances; reputation counts reciprocal usage once |
| Sybil splitting for allowances | Allowance only at the allowance floor (account age and reputation), one per related group, total capped |
| Holding data hostage by deleting replicas | Challenges catch it within an epoch; replicas re-placed from others; the provider's score and offer fall |

## 8. Changing the multiple

`M(c)`, the substitution table, the allowance, the grace and notice lengths
and the minimum durable factor are governed parameters, changed only by a
`rule-change` ballot (two-thirds, 21 days). A change applies from the next
epoch; a raised multiple starts every group in the notice state's clock only
after a transition period equal to the notice period.

## 9. Accounting flow

```mermaid
flowchart LR
  subgraph Log["Transparency log (public, co-signed)"]
    PB[probe-batch: capacity proven]
    US[usage-summary: served / consumed, countersigned]
    SI[storage-issuance: secure-storage byte-epochs issued]
    GP[governed parameters: M, table, allowance]
  end
  PB --> PO[proven_offered per group, class]
  US --> AL[allocated per group, class]
  SI --> AL
  US --> BAL[available balance = served - consumed - covered, 12-month horizon]
  GP --> RULE{proven_offered at least M times allocated?}
  PO --> RULE
  AL --> RULE
  BAL --> RULE
  RULE -->|yes| OK[compliant: may allocate]
  RULE -->|no| SH[short, then notice, then frozen: export always allowed, no deletion]
```
