# letstrust.net — Secure storage

> **Status: NORMATIVE** · Scope: rows `secure-storage-operation`, `dispersal-placement`, `anonymous-storage-capabilities`, `oblivious-relay`, `block-leases`, `secure-storage-proofs`, `secure-storage-repair`, `manifest-backup`, `secure-storage-metering`
> Conflicts with this document are defects. Fix them here first.
> A member stores an object so that it is split into blocks, encrypted, dispersed with decoys across independent providers, and recoverable only with a manifest the member alone holds. No single participant, nor any coalition that stays within the placement limits, holds enough to reconstruct it, even holding a key. This page states each property and exactly what it rests on.

---

## 1. Properties and what each rests on

| Property | Holds because | Rests on |
|---|---|---|
| Confidentiality | The object is encrypted with an authenticated cipher under an object key that only the manifest key unwraps | The cipher; the manifest key staying in the owner's hardware |
| Threshold | The ciphertext passes through an all-or-nothing transform and is erasure-coded into `n` fragments, any `k` of which recover it; fewer than `k` fragments reveal nothing about the object **even to someone holding the object key** | The all-or-nothing transform (computational: the hash and cipher it uses) and the placement limits (§4) keeping every party below `k` |
| No single holder | Placement, run by the owner's agent (§4), puts at most `t < k` distinct fragments of an object on any provider, related group, site or jurisdiction, and at most `n − k` on nodes whose admission chain ends at any one trust root, at write and at every repair | Related-group detection ([admission.md](admission.md) §2), the honesty of declared site and jurisdiction, cross-checked by probes, and the owner's agent applying §4 |
| Unlinkable blocks | Every block is re-encrypted under one of `X` block keys chosen at random, has a random identifier, and is indistinguishable from a decoy | The block cipher; random identifiers |
| Untraceable to the owner (as far as §6 states) | Writes and reads are authorised by anonymous tokens and travel through an oblivious relay | The token scheme's unlinkability; relays of other related groups; §6 lists what is not hidden |
| Integrity | Blocks have random identifiers; each block's ciphertext digest and sub-chunk Merkle root are in its lease and listed in the manifest; blocks are authenticated per block | The hash and the AEAD |
| Availability | `n − k` fragment losses are tolerated, each fragment has `r` replicas, probes prove per-block retrievability, the owner's agent repairs | Enough independent providers; probes; the owner's agent (or the repair service it names) coming online in time; §7 |
| Deletion | Expiring leases, signed erasure claims and crypto-shredding of the manifest key | Providers' compliance for erasure; the cryptography for shredding |

## 2. The operation

Write (`lt secure put`):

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

| Scheme | Fewer than `k` placements reveal | With the key and fewer than `k` placements | Storage overhead (`k = 6`, `n = 10`) |
|---|---|---|---|
| **AONT-RS**: all-or-nothing transform, then erasure code | Nothing (computationally) | Nothing: the transform's internal key is recoverable only from a complete package | `n/k` = 1.67, plus one block per object |
| Secret-share the key, erasure-code the ciphertext (computational secret sharing) | Nothing without `k` key shares | Plaintext of the fragments held, for a systematic code: fails "even with the key" | 1.67 plus key shares |
| Secret-share the data itself (information-theoretic) | Nothing, unconditionally | Nothing | `n` = 10 |
| Key-share partitioning (the retired design: `K` partitions, one key each) | A whole partition's plaintext once its key falls | One partition's plaintext | 1.0 |

**Recommended: AONT-RS** with defaults `k = 6`, `n = 10`, `r = 1` replica per
fragment and a decoy ratio of 0.25. Raw storage per logical byte:

```
raw = (n / k) × r × (1 + decoy_ratio) = 1.67 × 1 × 1.25 = 2.08
```

With `r = 2` it is 4.17. The member chooses `r` (the owner's "number of
replicas of a block"); `n − k` already tolerates four lost fragments, so
`r = 1` is the durable default and `r = 2` makes repair a pure copy (§7).

## 4. Placement constraints

```mermaid
flowchart LR
  F[n fragments of one object] --> C{owner's agent: for every provider, related group, site, jurisdiction, trust root: distinct fragments within the limit?}
  C -->|yes| Place[place blocks and replicas]
  C -->|no| Next[choose another candidate]
  Place --> Re[re-checked at every repair and migration]
  Re --> C
```

- At most `t` distinct fragments of an object per provider, per related group
  and per site (default `t = 1`), and at most `k − 1` per jurisdiction, so no
  single legal order reaches a threshold, and at most `n − k` distinct
  fragments of an object on nodes whose admission chain ends at any one trust
  root, so one trust-root quarantine cannot take out more fragments than the
  code tolerates. Replicas of a fragment count as that fragment wherever they
  sit.
- Only offers with `accepts_secure_storage` set
  ([resource-offering.md](resource-offering.md) §2) are candidates.
- Decoys follow the same rules, so where decoys sit says nothing.
- If the network cannot satisfy the constraints, the write is refused
  (`placement-unsatisfiable`); it is never weakened silently. The member may
  choose smaller `n` (never `t ≥ k`).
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
  token issuer (a seat role), authenticated as itself; the issuer charges the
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
- **Issuer keys.** Each token-issuer seat publishes its public key for each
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
  agent coming online before more than `n − k` fragments are lost.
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
  is in the manifest and drives the lease terms.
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
| letstrust.net | The §4 placement rules and the directory records they read, the token issuance policy against the contribution rule, the oblivious relay, leases, per-block proofs, metering, and the member's operation, in which the owner's agent places and repairs (§4, §7); all through the platform SDK, with no transform, erasure code or block cipher of its own |
