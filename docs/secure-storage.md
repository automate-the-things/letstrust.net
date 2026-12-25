# letstrust.net — Secure storage

> **Status: NORMATIVE** · Scope: rows `secure-storage-operation`, `dispersal-placement`, `anonymous-storage-capabilities`, `oblivious-relay`, `block-leases`, `secure-storage-proofs`, `secure-storage-repair`, `manifest-backup`, `secure-storage-metering`, `storage-profiles`, `fragment-rotation`, `storage-scrub`, `storage-region-spread`
> Conflicts with this document are defects. Fix them here first.
> A member stores an object so that it is split into blocks, encrypted, dispersed with decoys across independent providers, and recoverable only with a manifest the member alone holds. No single participant, nor any coalition that stays within the placement limits, holds enough to reconstruct it, even holding a key. This page states each property and exactly what it rests on.

---

## 1. Properties and what each rests on

| Property | Holds because | Rests on |
|---|---|---|
| Confidentiality | The object is encrypted with an authenticated cipher under an object key that only the manifest key unwraps | The cipher; the manifest key staying in the owner's hardware |
| Threshold | The ciphertext passes through an all-or-nothing transform and is erasure-coded into `n` fragments, any `k` of which recover it; fewer than `k` fragments reveal nothing about the object **even to someone holding the object key** | The all-or-nothing transform (computational: the hash and cipher it uses) and the placement limits (§4) keeping every party below `k` |
| No single holder | Placement, run by the owner's agent (§4), puts at most `t < k` distinct fragments of an object on any provider, related group or site, at most `k − 1` in any jurisdiction, and at most `n − k` on any one region, ASN or trust root, at write, at every repair and at every rotation (§7a) | Related-group detection ([admission.md](admission.md) §2), the honesty of declared site, region, ASN and jurisdiction, cross-checked by probes, and the owner's agent applying §4 |
| Unlinkable blocks | Every block is re-encrypted under one of `X` block keys chosen at random, has a random identifier, and is indistinguishable from a decoy | The block cipher; random identifiers |
| Untraceable to the owner (as far as §6 states) | Writes and reads are authorised by anonymous tokens and travel through an oblivious relay | The token scheme's unlinkability; relays of other related groups; §6 lists what is not hidden |
| Integrity | Blocks have random identifiers; each block's ciphertext digest and sub-chunk Merkle root are in its lease and listed in the manifest; blocks are authenticated per block | The hash and the AEAD |
| Availability | `n − k` fragment losses are tolerated, and so is the loss of any one region or ASN; each fragment has `r` replicas; probes prove per-block retrievability; providers scrub; the owner's agent repairs within the repair deadline | Enough independent providers; probes; the owner's agent (or the repair service it names) acting within the deadline; §7, §7b |
| Deletion | Expiring leases, signed erasure claims and crypto-shredding of the manifest key | Providers' compliance for erasure; the cryptography for shredding |

## 2. The operation

Write (`lt secure put`):

0. Resolve the object's storage profile (§3a) from its tag; the profile
   gives `k`, `n`, `r`, the decoy ratio, the region spread, rotation,
   retention and manifest backup. An unknown tag is refused
   (`profile-unknown`).
1. Generate an object key; encrypt the object (AEAD, suite from the governed
   list, hybrid by policy for any key wrapping).
2. Pad to a size class so lengths leak only the class.
3. Apply the all-or-nothing transform (AONT) to the ciphertext, then
   Reed-Solomon-encode the package into `n` fragments with threshold `k`
   (the AONT-RS construction **[confirm: pinned reference]**).
4. Split each fragment into fixed-size blocks; encrypt each block under one of
   `X` block keys picked uniformly at random, the keys derived from a
   per-object seed; give each block a random 256-bit identifier.
5. Generate decoy blocks (random bytes of the block size, encrypted the same
   way) at the chosen decoy ratio; shuffle real and decoy blocks.
6. Place: for each fragment's blocks, `r` replicas on providers satisfying §4;
   decoys placed the same way.
7. Store each block under an expiring lease authorised by anonymous tokens,
   through an oblivious relay (§6).
8. Write the manifest: object identifier, size class, AONT and code
   parameters, each block's identifier, digest, fragment, position, block-key
   index, decoy flag and replica locators, lease terms, retention policy; the
   object key and the block-key seed wrapped under the manifest key. The
   manifest is encrypted under the manifest key and kept by the owner (§8).

Read (`lt secure get`): fetch any `k` fragments' blocks plus a governed share
of spare fragments and decoys (so observers cannot tell which were needed),
verify each block's digest, decrypt blocks, reassemble fragments, decode,
invert the transform, decrypt and check the object.

```mermaid
sequenceDiagram
  autonumber
  participant O as Owner (manifest key in owner hardware)
  participant I as Token issuer (sees identity, not blocks)
  participant R as Oblivious relay (other group: sees owner address, not blocks)
  participant P as Providers (each below threshold: see blocks, not owner)
  participant L as Transparency log
  O->>I: blinded token request, charged to contribution allowance
  I-->>O: blind-signed tokens
  O->>O: encrypt, AONT, erasure-code n of k, per-block keys, decoys, shuffle
  O->>R: encrypted block + token + lease (per block, jittered)
  R->>P: forward (no owner address)
  P->>P: verify token bound to P and unspent here, store under random ID, lease
  P->>L: lease-batch digest (no owner)
  O->>O: seal manifest under manifest key
  Note over O,P: Read goes owner via relay to providers for k fragments plus spares and decoys, only the owner decodes
```

## 3. Choosing the threshold scheme

| Scheme | Fewer than `k` placements reveal | With the key and fewer than `k` placements | Storage overhead (profile `standard`: `k = 6`, `n = 10`) |
|---|---|---|---|
| **AONT-RS**: all-or-nothing transform, then erasure code | Nothing (computationally) | Nothing: the transform's internal key is recoverable only from a complete package | `n/k` = 1.67, plus one block per object |
| Secret-share the key, erasure-code the ciphertext (computational secret sharing) | Nothing without `k` key shares | Plaintext of the fragments held, for a systematic code: fails "even with the key" | 1.67 plus key shares |
| Secret-share the data itself (information-theoretic) | Nothing, unconditionally | Nothing | `n` = 10 |
| Key-share partitioning (the retired design: `K` partitions, one key each) | A whole partition's plaintext once its key falls | One partition's plaintext | 1.0 |

**Recommended: AONT-RS.** Every dispersed object uses it; the parameters
come from the object's storage profile (§3a). The default profile is
`standard`: `k = 6`, `n = 10`, `r = 1` replica per fragment and a decoy
ratio of 0.25. Raw storage per logical byte:

```
raw = (n / k) × r × (1 + decoy_ratio) = 1.67 × 1 × 1.25 = 2.08
```

With `r = 2` (profile `critical`) it is 4.17. `n − k` already tolerates four
lost fragments, so `r = 1` is the durable default and `r = 2` makes repair a
pure copy (§7).

## 3a. Storage profiles

A **storage profile** is a named set of storage parameters. An object is
stored under a profile by its tag; nobody sets `k`, `n` or `r` per write
unless the profile allows an override. The owner's agent applies the
profile at write, repair, rotation and migration.

### Named profiles (first values)

| Profile | For | Scheme | `k` | `n` | `r` | Decoy ratio | Raw per logical byte | Region spread | Rotation (§7a) | Availability target | Manifest backup (§8) |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `replicated` | Public content, and data its consumer already encrypted; **not** secure storage, with no threshold property | Whole-object replicas | — | — | 3 | 0 | 3.00 | At most 2 replicas per region, so at least 2 regions | Off | None | Not applicable |
| `standard` (default) | Most private data | AONT-RS | 6 | 10 | 1 | 0.25 | 2.08 | At most 4 fragments (`n − k`) per region, so at least 3 regions | Off | None | Any |
| `archive` | Large, cold objects | AONT-RS | 10 | 14 | 1 | 0.10 | 1.54 | At most 4 per region, so at least 4 regions | Off | None | Any |
| `sensitive` | High-value or regulated data | AONT-RS | 7 | 12 | 1 | 0.50 | 2.57 | At most 5 per region, so at least 3 regions | On | None | Hardware-bound or split among peers only **[confirm]** |
| `critical` | Data that must stay readable | AONT-RS | 6 | 10 | 2 | 0.25 | 4.17 | At most 4 per region, so at least 3 regions | Off | 99.9 % of reads per epoch within the profile's latency target **[confirm]** | Any; a named repair service (§7) is required |

`archive` is the 10 data + 4 parity code that
[resource-offering.md](resource-offering.md) §3 and
[contribution-rule.md](contribution-rule.md) §2 cite. `standard` is the
default wherever a page names a default dispersal. A profile's region spread
is never weaker than §4. The named profiles are governed parameters, changed
by `rule-change`.

### Owner profiles

- **Fields.** Name; scheme; `k`, `n`, `r`; decoy ratio and read decoy share
  (§5); minimum regions; rotation share and period (§7a); retention policy
  and renewal grace (§9); manifest backup methods (§8); the named repair
  service, if any (§7); an availability and latency target, if any; which
  fields a write may override.
- **Held and logged.** An owner profile is a signed object the owner holds,
  logged by digest like a requirement profile
  ([posture-search.md](posture-search.md) §4). The network learns that a
  profile exists, never which objects use it.
- **Bounds.** A profile is refused (`profile-invalid`) if `t ≥ k`, if
  `n − k < 2`, or if its region spread is weaker than §4.
- **Default.** A write with no tag uses the owner's default profile, which is
  `standard` until the owner names another.
- **Availability target.** With a target set, the owner's agent (or the named
  repair service) reads the probe results of the object's providers each
  epoch. When the measured availability or latency misses the target for a
  governed number of epochs (first value 2), it adds replicas or moves
  fragments to providers that meet it, within §4.

### Changing a profile

| Change | Takes effect |
|---|---|
| Strengthening (higher `k` or `n − k`, higher `r` or decoy ratio, more regions, rotation on, longer retention) | At once |
| Weakening (any change the other way, or a weaker manifest backup) | After the weakening delay (first value 24 hours) from a change signed by an administrator of the account; any administrator may cancel it within the delay |
| A change of tag on an object | As above, by the direction of the change |

The owner's agent migrates objects to the profile in force within the
migration window (first value 7 days). A change of `r`, decoys or region
spread moves or copies blocks; a change of `k` or `n` re-encodes the object
in the owner's agent and replaces its leases. Retention under object lock is
never shortened by a profile change.

### Copies and consistency by stored class

| Stored class | Copies | Consistency |
|---|---|---|
| Data blocks and decoys | By profile: `n` fragments, `r` copies of each | Immutable: any copy whose digest matches the lease is correct |
| Public content (`replicated`) | 3, raised by popularity ([resource-offering.md](resource-offering.md) §8) | Immutable, content-addressed |
| Leases | One at its provider; lease-batch digests in the log | One writer, the object capability; the highest sequence wins; the log orders batches |
| Manifest, network backup | A secure-storage object under `standard` or stronger | One writer, the owner's agent; each version carries a sequence signed by the capability, and a reader takes the highest sequence it can recover |
| Repair record | At the named repair service | One writer, the owner's agent; the highest sequence wins |
| Owner profiles | The owner; digest in the log | Log order |

## 4. Placement constraints

```mermaid
flowchart LR
  F[n fragments of one object] --> C{owner's agent: for every provider, related group, site, jurisdiction, region, ASN, trust root: distinct fragments within the limit?}
  C -->|yes| Place[place blocks and replicas]
  C -->|no| Next[choose another candidate]
  Place --> Re[re-checked at every repair, rotation and migration]
  Re --> C
```

- At most `t` distinct fragments of an object per provider, per related group
  and per site (default `t = 1`), and at most `k − 1` per jurisdiction, so no
  single legal order reaches a threshold, and at most `n − k` distinct
  fragments of an object on nodes whose admission chain ends at any one trust
  root, so one trust-root quarantine cannot take out more fragments than the
  code tolerates. Replicas of a fragment count as that fragment wherever they
  sit.
- **Region and ASN spread.** At most `n − k` distinct fragments of an object
  per region and per ASN, so the loss of one region, or of one network
  provider, takes no more fragments than the code tolerates. An object
  therefore spans at least `ceil(n / (n − k))` regions (3 for `standard`, 4
  for `archive`); a profile may require more. Region and ASN are the labels
  of the provider's records, cross-checked by probes like site.
- Only offers with `accepts_secure_storage` set
  ([resource-offering.md](resource-offering.md) §2) are candidates.
- Decoys follow the same rules, so where decoys sit says nothing.
- If the network cannot satisfy the constraints, the write is refused
  (`placement-unsatisfiable`); it is never weakened silently. The member may
  choose another profile (never `t ≥ k`).
- **Where placement runs.** Placement, the per-object limits and repair run
  in the owner's agent, or in a confidential trusted service the owner names
  (§7), from directory records. The network sees only individual leases;
  it never holds the map from blocks to fragments and objects. Probes check
  per-block retrievability, not per-object limits. The owner's agent applies
  the constraints at write, at repair and at every migration; a violation it
  finds (for example a provider's site record changing) is repaired by moving
  fragments, never tolerated.

## 5. Decoys

| Decoys defend against | Decoys do not hide |
|---|---|
| Inferring an object's size and block count from what a provider holds | That a write happened, and its time |
| Telling which blocks of a read were needed (reads fetch decoys and spares too) | The total volume of tokens an owner bought (§6) |
| Correlating blocks by count across providers | Anything against an observer of the owner's own link at the time of access |

Cost: storage and write bandwidth rise by the decoy ratio; read bandwidth by
the read decoy share (default: fetch spares and decoys equal to 25 % of the
needed blocks).

## 6. Untraceability

The network needs admitted identities, quotas and the contribution rule; the
owner needs blocks that do not point back to it. Both hold:

- **Anonymous tokens.** The owner requests blinded tokens from the network's
  token-issuer pool ([roles.md](roles.md) §5), authenticated as itself; the issuer charges the
  issued volume to the owner's storage obligation under the contribution rule
  and allowance, and signs blind. A token authorises one block for one lease
  term at one provider (§6a); renewal redeems a new token. At write, each
  block carries one token; the provider verifies the issuer's signature, that
  the token is bound to it and that it is unspent, and cannot link it to the
  issuance (Privacy Pass issuance and redemption,
  **[confirm: pinned RFC revisions; no standardised post-quantum blind
  signature exists today, so tokens are classical: a future quantum adversary
  could forge tokens (quota abuse) but learns nothing about content]**).
- **Pseudonymous leases.** Each object has a fresh capability key pair (hybrid
  signatures); leases, renewals and deletions are signed by it, so they link
  the blocks of one object to each other only for parties that see several,
  which placement limits.
- **Oblivious relay.** Writes and reads go through a relay node of another
  related group: the relay sees the owner's address but not the block or its
  destination's content; the provider sees the relay, not the owner. Uploads
  are jittered in time.

What remains linkable, stated plainly:

| Who | Learns |
|---|---|
| The token issuer | That the owner bought a volume of tokens, and when |
| A relay | That the owner sent a volume of traffic, and when |
| A provider | Blocks it holds, their sizes (one block size), lease times, the relay they came through |
| A coalition of the owner's relay and providers | Timing correlation of writes; mitigated by jitter, not prevented |
| A global network observer | Timing and volume correlation between the owner's link and providers: not defended |
| The owner's own node operator | Everything, unless the owner runs the operation on a confidential node or its own device |

## 6a. Tokens: binding, issuer keys and issued volume

- **Bound to one provider.** The owner puts the redeeming provider's node ID
  in the blinded message, so the token's redemption context names that
  provider. A provider refuses a token not bound to it and keeps its own spent set of token digests; a token is spendable once, at
  one provider only. There is no network-wide spent register.
- **Issuer pool.** The token issuers are a pool with threshold
  `t = ceil(2n/3)` ([roles.md](roles.md) §5). A token is issued by threshold
  blind signature: at least `t` members each give a blind share and the
  requesting member combines them, so no single member can mint a token, and no member
  sees the unblinded token.
- **Issuer keys.** The pool publishes its threshold public key for each
  epoch as a logged `token-issuer-key` entry. Providers accept only keys in the fold at a
  co-signed checkpoint, so every owner sees the same keys (key consistency)
  and an issuer cannot tag an owner with a key of its own.
- **Issued volume.** Each epoch the token issuer logs a `storage-issuance`
  entry per related group: the group, the class and the byte-epochs issued.
  `allocated` folds it ([contribution-rule.md](contribution-rule.md) §1), so
  secure storage is charged in the same public fold as every other class.
  The publishers check each issuer's issued volume per epoch against the
  summed obligations, which bounds what a compromised issuer can mint without
  charge.
- **Served credit.** A provider's usage summary for secure storage is
  countersigned by the token issuer over the redeemed tokens' totals, and
  earns served credit against the issuer, never against a member.

## 7. Integrity, proofs and repair

- **Integrity.** A block's identifier is random; its digest and a Merkle root
  over its sub-chunks are in the lease, so any party can check a returned
  block or sub-chunk.
- **Proofs.** Probers challenge random sub-chunks of random leased blocks with
  their Merkle paths ([resource-offering.md](resource-offering.md) §4); they
  need no secret and learn nothing about content.
- **Who repairs.** The network cannot see which blocks are replicas of one
  fragment, or where an object's other fragments sit, and never holds that
  map. Repair is driven by the owner's agent, which watches the logged
  `probe-batch` failures and drains by lease digest. The owner may instead
  hand a sealed repair record (`repair-record`: the block-to-fragment map and the locators, no
  keys) to a confidential trusted service it names, which does the copies and
  the §4 re-checks. With the owner's agent alone, durability depends on the
  agent coming online before more than `n − k` fragments are lost; profile
  `critical` therefore requires a named repair service.
- **Repair check and deadline.** At each repair check (first value every 4
  hours) the owner's agent, or the named repair service, reads the log since
  its last check for events naming its providers: `probe-batch` failures,
  `block-corrupt` notices (§7b), suspensions, revocations, drains and
  `node-migration` entries. A lost or failed block is repaired within the
  repair deadline (first value 24 hours) from the first logged event that
  shows it. When an object is down to `k + 1` readable fragments, repair is
  immediate. Past the deadline the owner's agent alerts the owner's
  administrators, and a named repair service, if any, takes the repair over.
- **Repair.** When a provider fails proofs or leaves: with `r ≥ 2`, the
  owner's agent (or the named repair service) uses the object capability to
  copy a surviving replica of the same fragment to a new provider that keeps
  §4 true; nobody reconstructs anything. With `r = 1`, the lost fragment is
  regenerated only by the owner's agent, or by a trusted service the owner
  names running in a confidential unit, which holds `k` fragments only inside
  its custody boundary and erases them after; the network never assembles `k`
  fragments elsewhere. Repairs re-encrypt nothing and change the manifest's
  locators, which only the owner's agent (and the repair record it seals)
  holds.

## 7a. Fragment rotation

Fragments that stay on the same providers for a lease's whole life let a
patient adversary that acquires providers over time collect them, and make
placement predictable once observed. Rotation bounds both.

- **What moves.** Each rotation period (first value 30 epochs) the owner's
  agent moves a share of each object's fragments (first value 20 %, at least
  one fragment) to new providers. The fragments and destinations are drawn
  with a function of the period's first co-signed checkpoint root and a
  per-object secret in the manifest, so no provider can predict which
  fragments leave or where they go, and the owner can show the draw was not
  chosen.
- **How.** A moved block is fetched, re-encrypted under another block key of
  the object, given a new random identifier and stored under a new lease
  through the relay, so the old and new providers cannot link the two
  copies. The old lease is then deleted, with its erasure claim (§9). The
  destinations satisfy §4 against the object's other fragments.
- **When.** On in profile `sensitive`; an owner profile may turn it on. A
  fragment moves at most once per period, and rotation never runs while the
  object is below `n` readable fragments (repair first).
- **Cost.** Moved bytes are written with tokens like any write and count in
  `allocated` ([contribution-rule.md](contribution-rule.md) §1).

## 7b. Scrubs and recovery

| Who | Checks | Cadence (first values) |
|---|---|---|
| Provider | Every block it holds against its lease digest and sub-chunk Merkle root | A full pass every 7 epochs, and every block on each read |
| Owner's agent | A sample of its objects' blocks, read and decoded; every stored copy of its manifests | A governed sample at each repair check; manifests every 7 epochs |
| Probers | Per-block retrievability (§7) | Each epoch |

A provider whose scrub finds a corrupt block logs a `block-corrupt` notice
naming the lease digest and erases the block. The notice counts as a failed
proof for capacity ([resource-offering.md](resource-offering.md) §4) but
carries a smaller reputation effect than a failure probes find, so reporting
corruption early pays.

Recovery, in order:

1. **Copy.** With `r ≥ 2`, copy a surviving replica of the fragment to a new
   provider (§7).
2. **Regenerate.** Rebuild the fragment from `k` others in the owner's agent
   or the named confidential repair service, and store it under §4.
3. **Restore the manifest.** If the manifest is lost or fails its check,
   restore it from a backup (§8), then go back to step 1.
4. **Report the loss.** If fewer than `k` fragments survive, the object
   cannot be recovered from the network. The owner's agent tells the owner,
   names the object and the leases whose failed proofs caused it, and the
   owner restores from its own copy, if it kept one.

## 8. The manifest

The manifest is the single point of loss. It is never on the network in the
clear. Backups the owner chooses (any combination):

| Backup | How |
|---|---|
| Hardware-bound | The manifest key lives in the owner's TPM, HSM or hardware key store through the stack's key service; manifests are encrypted under it |
| Network, encrypted | Manifests are themselves stored as secure-storage objects; a root manifest key locates and opens them |
| Split among peers | The root manifest key is split by threshold secret sharing, through the platform SDK, among peers under a peering agreement, each share named in the agreement's `recovery_shares` ([peering.md](peering.md) §1); any `m` of them restore it, none alone can. Default `m = 2` of 3 holders. When an agreement ends, its share is erased and the owner reshares among the remaining holders ([peering.md](peering.md) §6) |
| Printable recovery | The root manifest key as a recovery code the owner prints and keeps offline |

## 9. Lifecycle, retention and deletion

- The object's retention policy (the stack's lifecycle and retention rules:
  by age, by prefix, archive or delete, object lock for a minimum retention)
  comes from its storage profile (§3a), may be narrowed per object where the
  profile allows, is in the manifest and drives the lease terms. The named
  profiles set no expiry by default (leases renewed until deletion); an
  owner profile sets the rest.
- **Retention.** Leases run for the retention period and are renewed by the
  owner's agent with the object capability; a lease under minimum retention
  cannot be shortened or deleted early by anyone, the owner included. Leases
  default to the retention period.
- **Renewal is never a new allocation.** In the short, notice and frozen
  states of the contribution rule ([contribution-rule.md](contribution-rule.md)
  §6), the issuer still issues renewal tokens for existing leases; only new
  leases are refused. In the frozen state a dispersed object keeps its `n`
  fragments at its chosen `r`.
- **Renewal grace.** Each lease carries a renewal grace: an unrenewed lease is
  kept for a governed number of epochs past expiry (the owner may set a
  longer grace) before erasure, so an owner whose device is lost has time to
  recover before the data goes.
- **Expiry and deletion.** An expired or deleted lease obliges the provider to
  erase; its node's measured erasure routine signs an erasure claim logged by
  digest. A claim from a trusted-class node is the operator's statement; from
  a confidential node it is the measured routine's.
- **Crypto-shredding.** Destroying the manifest key (and the root key, if the
  object is in a root manifest) makes every copy unreadable regardless of
  what any provider keeps. This is the deletion that does not depend on
  anyone's compliance.

## 10. Abuse and providers

Providers hold content they cannot inspect. What a provider can prove: what it
stored (block digests), when, under which lease and which token issuer, and
that it erased on expiry. What it may refuse: blocks above its offered
capacity, blocks without valid tokens, and, by its own policy, all secure
storage, by clearing `accepts_secure_storage` on its offer
([resource-offering.md](resource-offering.md) §2). What it can never do is identify content or its owner. The
acceptable-use terms, the response to legal orders (which can reach the
owner, not the content) and the provider's liability are the terms' subject.

## 11. Layering

| Project | Part |
|---|---|
| go-objstore | The generic dispersal engine: chunking, AONT and erasure coding, per-block encryption through its `Encrypter` interface with keys and randomness supplied by the caller, decoys, shuffling, the manifest format, per-backend-group fragment limits, retrievability proofs, repair by copy; lifecycle and retention applied to dispersed objects |
| go-xkms | The key side: the manifest key in hardware, object-key and block-seed wrapping, the key provider for the engine's interface, crypto-shredding, the anonymous-token issuer and verifier primitives |
| go-qrdb | Its storage API exposes the dispersed store as a backend option |
| go-quicbaas | The tenant-facing secure storage service: verbs, policy, IAM, manifest export |
| go-trusted-platform | SDK re-export of the service, the dispersal engine, the manifest format, retrievability-proof verification and the dispersal key provider; console and CLI |
| letstrust.net | The §4 placement rules and the directory records they read, the token issuance policy against the contribution rule, the oblivious relay, leases, per-block proofs, metering, the named storage profiles (§3a), and the member's operation, in which the owner's agent places, repairs, rotates and scrubs (§4, §7, §7a, §7b); all through the platform SDK, with no transform, erasure code or block cipher of its own |
