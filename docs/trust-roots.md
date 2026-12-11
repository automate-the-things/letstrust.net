# letstrust.net — Trust roots

> **Status: NORMATIVE** · Scope: rows `trust-root-set`, `trust-root-voting`, `trust-root-emergency`, `trust-root-effects`, `network-genesis`
> Conflicts with this document are defects. Fix them here first.
> The trust-root store, its purposes and quarantine are the stack's (go-xkms, through the platform SDK). This page states which roots the network's store holds and how the network decides it.

---

## 1. What a trust root is here

A trust root is a certificate that ends a chain of hardware or software
evidence the network accepts: a TPM manufacturer's endorsement CA, a
processor vendor's attestation root (for example the root of SEV-SNP or TDX
reports), a DICE or Android attestation root, an image-signer root. Each entry
of the **network trust-root set** holds:

| Field | Meaning |
|---|---|
| `certificate` | The DER certificate and its SPKI digest with its algorithm |
| `purpose` | One purpose of the stack's trust-root taxonomy (`tcg-ek`, `idevid-issuer`, `android`, `image-signer`, a vendor evidence root of a registered evidence format) |
| `formats` | The registered evidence formats that may end at this root |
| `state` | `active`, `quarantined` or `removed` |
| `since` | The log position of the outcome or quarantine that set the state |
| `origin` | `genesis` or the ballot that added it |

A root that is not `active` ends no chain. Purposes do not mix: a root active
for `tcg-ek` does not end an image signature.

## 2. The seeded set

- letstrust.net publishes the genesis document with the seeded set: the
  roots of every hardware class on the genesis qualifying-hardware list (the
  TPM vendors whose endorsement chains the stack's verifiers accept; AMD's
  SEV-SNP root; Intel's TDX root; Arm's CCA root; the TrustZone device roots
  of the registered secure-world formats; the GPU vendors' attestation roots
  of registered GPU formats) and the stack's image-signer root for governed
  node images.
- Each seeded entry has a written rationale (vendor, source of the
  certificate, how its fingerprint was confirmed out of band) in the genesis
  ceremony record.
- The test network's seed is disjoint: it adds the test vendors and software
  roots the test network needs and never shares an image-signer root with
  production (§8).

## 3. Who decides, and when control passes

| Phase | Changes to the set | Why |
|---|---|---|
| Bootstrap | By `trust-root-change` ballot, with the genesis key set's countersignature required on the outcome | The electorate is small and mostly the founding operator's peers; the vote runs from the first day so the mechanism is proven, but a captured early electorate cannot add a root |
| Community | By `trust-root-change` ballot alone; a simple majority of decisive votes (abstain is not decisive) decides whether a certificate is in the set | The network's own decision, as the founding design requires |

The bootstrap phase ends, and the countersignature requirement lapses, at the
first checkpoint at which all of these hold: the `operators`
electorate has at least 25 entries; no related group holds more than 10 % of
it; and entries span at least three jurisdictions. The criteria measure the
electorate, not a calendar or a launch stage. They are a governed parameter
that only `ballot-kind-change` may change, and only towards ending the
bootstrap.

## 4. The vote that changes the set

- Kind `trust-root-change` ([voting.md](voting.md) §8): electorate `operators`,
  weight `equal`, quorum 20 % and 10 voters, threshold more than half of the
  decisive votes, period 14 days.
- Who may propose: any account in the `operators` electorate with reputation
  at or above the proposer floor; the ballot needs ten sponsorships from other
  related groups.
- What a proposal carries: the certificate, the purpose and formats, the
  action (`add`, `remove`, `repurpose`, `lift-quarantine`), the evidence for it
  (vendor publication, fingerprint confirmation, incident report), and for
  `remove` the effect mode (§6).
- Votes are trust decisions, so weight is never pledged money or reputation.

```mermaid
sequenceDiagram
  autonumber
  participant O as Proposing operator
  participant S as Sponsors (10, other groups)
  participant L as Transparency log (co-signed)
  participant E as Operators electorate (snapshot)
  participant Pu as Publishers
  participant G as Genesis key set (bootstrap only)
  participant V as Verifiers and CA nodes
  O->>L: ballot trust-root-change (certificate, purpose, evidence)
  S->>L: sponsorships
  Note over L: opens, electorate and weights fixed
  E->>L: signed votes (14 days)
  Pu->>L: outcome (identical, threshold)
  G->>L: countersignature (only while bootstrap criteria unmet)
  L-->>V: co-signed checkpoint carries outcome
  V->>V: sync trust-root store, appraisals name the checkpoint
```

## 5. Emergency quarantine

A compromised root (a leaked vendor key, a broken chain) cannot wait 14 days.

- The **security council** is a seat role of five holders, elected by `seat`
  ballots, from five different related groups, with role keys meeting the
  custody rule ([roles.md](roles.md) §4). At genesis the seats are held by
  letstrust.net's named custodians.
- Three of five council signatures on a `quarantine` entry quarantine a root
  at the first co-signed checkpoint that carries it.
- The council can only quarantine. It cannot add a root, lift a quarantine or
  remove a root: trust only ever narrows on the fast path.
- Every quarantine opens a `quarantine-ratify` ballot automatically: 7 days,
  `operators`, quorum 10 % and 5 voters. If the majority ratifies, the root
  stays quarantined until a `trust-root-change` removes it or lifts the
  quarantine; if it does not ratify, or the quorum fails, the quarantine
  lapses at the closing checkpoint and the root is active again.
- A council member who signs three quarantines that lapse unratified loses the
  seat by rule.

Why a council and not only a fast vote: a fast vote still needs hours to reach
quorum while forged evidence admits nodes; a small, custody-bound council that
can only narrow trust is the smallest power that closes that window, and the
ratification vote keeps it accountable.

## 6. Effect on admitted nodes

| Event | Nodes whose admission chain ended at the root |
|---|---|
| Quarantine | Suspended at the checkpoint that carries it: roles lapse, capability records void, no new unit placed; running units of consumers are stopped by their own call policies ([claims.md](claims.md) §6) |
| Quarantine lapses | Re-admitted on their next fresh verdict; nothing is restored automatically |
| Removal, mode `immediate` | As quarantine, then the admission is revoked |
| Removal, mode `window` | Admitted until the governed window ends; each such node may re-admit by presenting evidence that chains to another active root (a firmware TPM after a discrete TPM's vendor is removed, for example); at the window's end the rest are revoked |

The hardware-root uniqueness entry stays used in every case. A node revoked
here may be admitted again only on a different hardware root.

## 7. Propagation

1. The fold of the log's outcome and quarantine entries gives the set at any
   checkpoint.
2. The network agent on every Verifier and CA node of the network syncs the
   deployment's trust-root store to that set through the SDK (import, quarantine,
   remove by purpose) at every new co-signed checkpoint, and records the
   checkpoint it synced to.
3. An appraisal states the checkpoint of the set it used. A Verifier whose
   store is older than the governed staleness bound refuses to appraise
   (`trust-roots-stale`).
4. Consumers' own Verifiers may follow the network set or their own; the
   network's catalog shows results only from admitted Verifiers following the
   network set.

## 8. Test and production networks

- Each network has its own genesis, network ID and trust-root set.
- No image-signer root, genesis key or council key is shared between them.
- A test-network identity is never promoted: its admission certificate,
  reputation and votes have no meaning on production, and a production
  admission starts from a fresh `admission-request`.

## 9. Audit

- Every change is a logged entry: the ballot, sponsorships, votes, outcomes,
  quarantines and lapses.
- The command `lt trust-roots at <checkpoint>` prints the set at any
  checkpoint and the entries that produced it; `lt trust-roots diff <a> <b>`
  prints what changed and why.
- A Verifier's appraisal can be re-checked against the set at the checkpoint
  it names.
