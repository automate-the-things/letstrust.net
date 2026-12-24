# letstrust.net — Trust roots

> **Status: NORMATIVE** · Scope: rows `trust-root-set`, `trust-root-voting`, `trust-root-emergency`, `trust-root-effects`, `network-genesis`
> Conflicts with this document are defects. Fix them here first.
> The trust-root store, its purposes and quarantine are the stack's (go-xkms, through the platform SDK). This page states which roots the network's store holds and how the network decides it.

---

## 1. What a trust root is here

A trust root is a certificate that ends a chain of hardware or software
evidence the network accepts: a TPM manufacturer's endorsement CA, a
processor vendor's attestation root (for example the root of SEV-SNP or TDX
reports), a DICE or Android attestation root, a FIDO authenticator vendor's
attestation root, an image-signer root. Each entry
of the **network trust-root set** holds:

| Field | Meaning |
|---|---|
| `certificate` | The DER certificate and its SPKI digest with its algorithm |
| `purpose` | One purpose of the stack's trust-root taxonomy (`tcg-ek`, `idevid-issuer`, `android`, `image-signer`, `fido-attestation` for the hardware authenticators accounts register ([admission.md](admission.md) §1), a vendor evidence root of a registered evidence format) |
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
  of the registered secure-world formats (a firmware TPM in TrustZone is
  admitted as a firmware TPM, [admission.md](admission.md) §3); the GPU
  vendors' attestation roots
  of registered GPU formats), the attestation roots of the authenticator
  models on the genesis list of qualifying authenticators (purpose
  `fido-attestation`), and the stack's image-signer root for governed node
  images.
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
it; and entries span at least three jurisdictions, counting an operator's
declared jurisdiction only when the catalog flags no contradiction with the
measured region of its admitted nodes **[confirm]**. The criteria measure the
electorate, not a calendar or a launch stage. They are a governed parameter
that only `ballot-kind-change` may change, and only towards ending the
bootstrap. Each network's genesis document sets its own criteria values
(§11); the test network's are low enough to reach in stage 0.

Once the criteria hold, the bootstrap ends for good: a later fall below them
does not restore the countersignature. The same countersignature applies
during bootstrap to `seat`, `rule-change`, `measurement-fast-add` and
`ballot-kind-change` outcomes
([voting.md](voting.md) §8). Who holds the genesis key set is §10.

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
  `remove` the effect mode (§6). For an `add`, the evidence may include
  what light nodes on the unlisted root showed over the observation period
  ([light-nodes.md](light-nodes.md) §6).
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
  participant V as Verifiers and CA pool members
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

- The **security council** is the network's one elected body, five seats elected by `seat`
  ballots, from five different related groups, with role keys meeting the
  custody rule ([roles.md](roles.md) §4).
- The five-related-group rule binds every `seat` outcome for the council.
  Until the first such outcome, the five seats are held by letstrust.net's
  named custodians, recorded in the genesis document, each key in a separate
  custody boundary under the custody rule. They count as one party in
  [threat-model.md](threat-model.md) §2, and every quarantine they sign is
  listed on the network status. Council seats are the first seats opened to
  `seat` ballots.
- Three of five council signatures on a `quarantine` entry quarantine its
  scope at the first co-signed checkpoint that carries it.
- **Scope.** A quarantine names a trust root and one scope under it:

  | Scope | Matches |
  |---|---|
  | `root` | Every chain that ends at the root |
  | `model` | Chains at the root whose attested chip manufacturer and model match (the attributes of the `admission` entry, [admission.md](admission.md) §3 step 10) |
  | `firmware-range` | As `model`, with the attested firmware version inside the named range |
  | `hardware-root` | One hardware-root uniqueness value (a single leaked or cloned endorsement key) |

  A flaw in one TPM model or firmware line is quarantined at that scope, not
  by quarantining the manufacturer's whole root.
- **Effect.** A quarantine names its effect: `suspend` (§6) or `restrict`,
  under which matching nodes keep their admission and basic roles but lose
  every seat and privileged role (CA pool member, co-signer, log node,
  Verifier, gateway, token issuer, council) and may not be drawn for one
  **[confirm]**.
- **Revoked endorsement keys.** At every appraisal the Verifier checks the
  node's endorsement certificate against its manufacturer's published
  revocation list, fetched at least every 24 hours **[confirm]**, and against
  the `hardware-root` quarantines in the fold. A listed key fails the
  appraisal with `endorsement-revoked`. This is one check, the same for
  admission and for continuous attestation.
- Before signing, the council reads the impact with
  `lt trust-roots impact <scope>`: the matching nodes, the seats and pool
  members among them, and the threshold seats whose remaining holders would
  stay above their thresholds.
- **Measurements.** With the same 3 of 5 signatures the council may append a
  `measurement-quarantine` that takes one measurement off the governed list,
  for a model or firmware line as its advisory names; its effect, upgrade
  window and ratification are in [voting.md](voting.md) §7.
- The council can only quarantine. It cannot add a root, lift a quarantine or
  remove a root: trust only ever narrows on the fast path.
- Every quarantine opens a `quarantine-ratify` ballot automatically: 7 days,
  `operators`, quorum 10 % and 5 voters. Its snapshot is the last co-signed
  checkpoint before the one carrying the `quarantine` entry; nodes suspended
  by that quarantine keep their electorate entry for it. If the majority
  ratifies, the root
  stays quarantined until a `trust-root-change` removes it or lifts the
  quarantine; if it does not ratify, or the quorum fails, the quarantine
  lapses at the closing checkpoint and the root is active again.
- Co-signers whose own root is quarantined keep signing checkpoints until
  the ratify outcome counts, and no one root ends the chains of more than
  `n − t` holders of any threshold seat ([roles.md](roles.md) §1), so a
  quarantine cannot stop the checkpoints that close its own ratification.
- A council member who signs three quarantines that lapse unratified loses the
  seat by rule.

## 5a. Admission alarm

A burst of admissions under one source is the first sign of a broken chain.

- At each checkpoint every publisher computes, from the `admission` entries,
  the admissions per trust root, per chip manufacturer and per model over
  the last 24 hours, against the same scope's daily mean over the previous 7
  days. The rule is deterministic, so the publishers agree; an
  `admission-alarm` entry counts at the publisher threshold.

| Ratio to baseline | Effect |
|---|---|
| 3× | Warning on the network status; the security council is notified |
| 5× | Council review due: a quarantine, or a logged finding that the burst is legitimate |
| 10× | New admissions under that scope pause for 24 hours (`admission-paused`, refusal `admission-paused` in [admission.md](admission.md) §3) |

- A pause stops only new admissions; admitted nodes are untouched. It lapses
  at its end (`admission-pause-lapsed`) unless the council enters a
  quarantine of that scope. The council cannot lift a pause early.
- A scope with fewer admissions than the governed minimum count in the
  baseline window raises no alarm, so a new model's first nodes do not trip
  it **[confirm]**.
- The same entries feed the CA pool's monitoring ([admission.md](admission.md)
  §6.7).

Why a council and not only a fast vote: a fast vote still needs hours to reach
quorum while forged evidence admits nodes; a small, custody-bound council that
can only narrow trust is the smallest power that closes that window, and the
ratification vote keeps it accountable.

## 6. Effect on admitted nodes

| Event | Nodes in the quarantine's scope, or whose admission chain ended at the removed root |
|---|---|
| Quarantine, effect `suspend` | Suspended at the checkpoint that carries it: rule roles lapse and seats are suspended ([roles.md](roles.md) §1), capability records void, no new unit placed; running units of consumers are stopped by their own call policies ([claims.md](claims.md) §6) |
| Quarantine, effect `restrict` | Keep admission and basic roles; every seat and privileged role lapses at the checkpoint, and the node is not drawn for one while the quarantine stands |
| Ratified `hardware-root` quarantine | The admission is revoked (`admission-revoked`) |
| Quarantine lapses | Reinstated (`admission-reinstated`) on their next fresh verdict; nothing is restored automatically |
| Removal, mode `immediate` | As quarantine, then the admission is revoked |
| Removal, mode `window` | Admitted until the governed window ends; each such node may re-admit by presenting evidence that chains to another active root (a firmware TPM after a discrete TPM's vendor is removed, for example); at the window's end the rest are revoked |

The hardware-root uniqueness entry stays used in every case. A node revoked
here may be admitted again only on a different hardware root **[confirm]**.

## 7. Propagation

1. The fold of the log's outcome and quarantine entries gives the set at any
   checkpoint.
2. At each co-signed checkpoint the publishers' threshold signs a
   `trust-root-list` per purpose (purpose, entries, checkpoint) that equals
   the fold, with its list position equal to the checkpoint's tree size. The
   network agent on every Verifier and CA pool member of the network imports it
   into the deployment's trust-root store by the SDK's list sync, with the
   publishers' key set as that purpose's configured list authority, and
   records the checkpoint it synced to. The SDK's single-entry verbs
   (quarantine) are used only to apply an emergency quarantine before the
   next list arrives. A `quarantine` or `measurement-quarantine` also travels
   as a broadcast announcement, so it reaches every peer before the next
   list ([architecture.md](architecture.md) §8e, §8c.3).
3. An appraisal states the list position, that is the checkpoint, of the set
   it used. A Verifier whose
   store is older than the governed staleness bound refuses to appraise
   (`trust-roots-stale`).
4. Consumers' own Verifiers may follow the network set or their own; the
   network's catalog shows results only from admitted Verifiers following the
   network set.

## 8. Test and production networks

- Each network has its own genesis, network ID and trust-root set.
- No image-signer root, genesis key or council key is shared between them.
- The test network never carries money.
- A test-network identity is never promoted: its admission certificate,
  reputation and votes have no meaning on production, and a production
  admission starts from a fresh `admission-request`.

## 9. Audit

- Every change is a logged entry: the ballot, sponsorships, votes, outcomes,
  quarantines and lapses.
- `lt trust-roots impact <scope>` prints what a quarantine of that scope
  would touch (§5).
- The command `lt trust-roots at <checkpoint>` prints the set at any
  checkpoint and the entries that produced it; `lt trust-roots diff <a> <b>`
  prints what changed and why.
- A Verifier's appraisal can be re-checked against the set at the checkpoint
  it names.

## 10. Genesis key set

- The genesis key set is held by `n` custodians in distinct locations, each
  share under the custody rule ([roles.md](roles.md) §4), with threshold `t`
  of `n` (§11).
- A lost share is replaced by a `key-set-change` signed by the remaining
  threshold. A compromise of shares below the threshold triggers that change
  at once.
- Once the bootstrap ends, the key set signs only key-set changes,
  `emergency-pool` entries for any pool ([roles.md](roles.md) §8;
  [admission.md](admission.md) §6.8 level 3), each naming a VRF-drawn
  membership, and `pool-bootstrap` entries, each replacing one bootstrap
  holder ([launch-stages.md](launch-stages.md) §4). A `pool-change-ratify`
  ballot ratifies both afterwards ([voting.md](voting.md) §8) **[confirm]**.
- A bootstrap outcome that needs the countersignature and has none under a
  checkpoint within the governed countersignature window after it counts has
  no effect; its ballot ends Failed ([voting.md](voting.md) §4).

## 11. First values

Every value here is governed, changed only by `rule-change` (the bootstrap
criteria only by `ballot-kind-change`, §3), and part of the
`network-genesis` input.

| Parameter | First value |
|---|---|
| Bootstrap criteria, production | 25 entries; no related group above 10 %; three jurisdictions |
| Bootstrap criteria, test network | 5 entries; no related group above 34 %; one jurisdiction |
| Genesis key set | 5 custodians, threshold 3 |
| Genesis countersignature window | 7 days after the outcome counts |
| Security council | 5 seats, 3 signatures to quarantine; 3 unratified quarantines lose a seat |
| `quarantine-ratify` | 7 days; quorum 10 % and 5 voters |
| `trust-root-change` sponsorships | 10, from other related groups |
| Trust-root store staleness bound | 1 hour behind the latest co-signed checkpoint |
| Removal mode `window` period | 30 days |
| Endorsement revocation list fetch | At least every 24 hours **[confirm]** |
| Admission alarm | 3× warning, 5× council review, 10× pause for 24 hours; baseline 7 days |
| Admission alarm minimum count | 20 admissions in the baseline window **[confirm]** |
