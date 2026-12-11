# letstrust.net — Signed objects

> **Status: NORMATIVE** · Scope: every object the network signs, stores, logs or sends
> Conflicts with this document are defects. Fix them here first.
> Formats change freely until launch stage 1 and are frozen from it ([launch-stages.md](launch-stages.md)).

---

## 1. Network identity

- The genesis document holds the network name, the genesis key set, the
  seeded trust-root set ([trust-roots.md](trust-roots.md) §2), the first
  governed lists and the first security council. Its hash, with its hash
  algorithm, is the network ID.
- The network ID is bound into every signature, every handshake and the
  checkpoint origin line. An object from another network never verifies here.
- A key-set change is signed by the previous key set's threshold and logged,
  so a client that was offline walks the chain forward from any key set it
  holds.

## 2. The envelope

Every network object is a COSE_Sign1 envelope (RFC 9052) over a protobuf
payload. Log checkpoints and co-signatures are C2SP signed notes, as the
stack's transparency log builds them. Signing and verification are the
stack's (go-xkms through the platform SDK); this repository never implements a
signature algorithm.

Protected header, every field required:

| Field | Label | Rule |
|---|---|---|
| Algorithm | `alg` (1) | A suite on the governed suite list |
| Key ID | `kid` (4) | Digest of the signer's public key, with its hash algorithm |
| Object type | `typ` (16) | One name from §5 |
| Major version | Private label `-70001` **[new]** | The payload schema's major |
| Network ID | Private label `-70002` **[new]** | Equal to the verifier's network ID |

- **Hybrid signatures.** The default suite is a composite of a classical and
  an ML-DSA signature, carried as one COSE signature under the composite
  algorithm identifier at its pinned revision; until that identifier is final,
  as two COSE_Sign1 signatures over the same payload in a COSE_Sign structure,
  both required **[confirm: the composite identifier's status at the pinned
  revision]**.
- Verifiers check the bytes as received and never re-encode.
- An unknown protected-header label is a verification failure; an unknown
  unprotected label is ignored.
- A signature by a person's FIDO2 authenticator is carried as a WebAuthn
  assertion whose challenge is the digest of the payload; `alg` names that
  form. Such a signature is classical until authenticators support a
  post-quantum suite; objects a person signs that carry lasting effect (votes,
  pledges, acceptances) are countersigned by the account's hybrid key held in
  the stack's KMS **[new]**.

## 3. Schema rule

- Protobuf payloads, one schema package per object family in this
  repository, published with test vectors.
- Fields are only added; numbers and types never change; a removed field's
  number is reserved. A protobuf breaking-change check gates CI.
- Every timestamp is UTC seconds; every digest carries its algorithm; every
  size and count field has a governed upper bound.

## 4. Sequence, expiry and replacement

- Every directory record carries `owner`, `name`, `sequence` (unsigned 64-bit,
  strictly increasing per owner and name) and `expires_at`, at most the
  governed maximum lifetime for its type after `issued_at`.
- A record with a higher sequence replaces a lower one for the same owner and
  name; an equal sequence with different bytes is equivocation, provable by
  publishing both.
- Log entries carry no expiry; their effect may (a quarantine, a delisting
  with a term).

## 5. Object types

| Type | Signer | Stored in | Page |
|---|---|---|---|
| `genesis` | Genesis key set | Published; its hash is the network ID | §1 |
| `key-set-change` | Previous key set threshold | Log | §1 |
| `admission-request` | Operator administrator | Sent to the CA; digest logged | [admission.md](admission.md) |
| `node-record` | Node | Directory | [directory.md](directory.md) |
| `service-record`, `resource-record` | Owner (operator or tenant) | Directory | [directory.md](directory.md) |
| `capability-record` | Verifier | Directory; digest logged | [claims.md](claims.md) §3 |
| `attestation-manifest` (head) | Verifier countersignature | Directory, with log receipt | [claims.md](claims.md) §4 |
| `plugin-listing` | Publisher | Directory | [posture-search.md](posture-search.md) |
| `site-list` | Genesis or current key set | Directory, images, configuration | [ingress.md](ingress.md) §5 |
| `site-referral` | Gateway | Sent to the client | [ingress.md](ingress.md) §2 |
| `announce-permit` | Role authority (outcome of the gateway seat) | Sent to the gateway | [ingress.md](ingress.md) §3 |
| `usage-record` | Provider node, countersigned by the consumer | Parties; a verifiable log | [reputation.md](reputation.md) §3 |
| `usage-summary` | Provider node, countersigned by the consumer | Log | [reputation.md](reputation.md) §3 |
| `probe-batch` | Prober | Log | [reputation.md](reputation.md) §3 |
| `score-snapshot` | Each publisher ([roles.md](roles.md)) | Log | [reputation.md](reputation.md) §5 |
| `ballot` | Proposer | Log | [voting.md](voting.md) |
| `sponsorship` | Sponsor | Log | [voting.md](voting.md) §4 |
| `vote` | Voter | Log | [voting.md](voting.md) §5 |
| `tally` | Anyone; the outcome counts only as the `outcome` entry | Log | [voting.md](voting.md) §6 |
| `outcome` | Each publisher; counts at the publisher threshold, after the tally | Log | [voting.md](voting.md) §6 |
| `quarantine` | Security council threshold | Log | [trust-roots.md](trust-roots.md) §5 |
| `delist` | Outcome of a delisting ballot, or a rule | Log | [reputation.md](reputation.md) §8 |
| `project-registration` | Maintainer set | Log | [funded-features.md](funded-features.md) §2 |
| `feature-proposal`, `pledge`, `work-claim`, `delivery`, `acceptance`, `payout-reference`, `refund-reference` | As [funded-features.md](funded-features.md) states | Log | [funded-features.md](funded-features.md) |
| `offer-record` | Operator | Directory | [resource-offering.md](resource-offering.md) §2 |
| `cell-location` | The tenant's cell | Directory | [modes.md](modes.md) §4 |
| `requirement-profile` | Tenant administrator threshold | Tenant; digest logged | [posture-search.md](posture-search.md) §4 |
| `peering-agreement` | Both parties' administrator thresholds | Parties; digest logged | [peering.md](peering.md) §1 |
| `failover-decision` | Health quorum or the owner's administrator threshold | Log | [peering.md](peering.md) §4 |
| `failover-drill` | The owner and the peer | Log | [peering.md](peering.md) §5 |
| `erasure-statement` | The peer environment's measured erasure routine | Log | [peering.md](peering.md) §6 |
| `contribution-notice` | Publishers' threshold | Log; sent to the group | [contribution-rule.md](contribution-rule.md) §6 |
| `storage-lease` | Per-object capability key | Provider; batch digest logged | [secure-storage.md](secure-storage.md) §9 |
| `erasure-claim` | Node's measured erasure routine | Log (digest) | [secure-storage.md](secure-storage.md) §9 |
| `storage-token` | Token issuer (blind) | Redeemed at the provider; spent set kept by providers | [secure-storage.md](secure-storage.md) §6 |
| `rate-hint` | Gateway | Exchanged between gateways; not logged | [ddos-protection.md](ddos-protection.md) §5.8 |

## 6. Log entry kinds

Every network entry is an `external` entry of the stack's transparency log,
appended under the network's identity, whose body is one envelope from §5 or a
digest of one. This repository publishes each kind's schema; its reader
refuses an unknown kind or major.

| Kind | Body | Effect |
|---|---|---|
| `admission`, `admission-revoked`, `admission-suspended` | Admission certificate digest, operator, hardware-root uniqueness value, attested attributes | [admission.md](admission.md) |
| `capability-digest` | Capability record digest | [claims.md](claims.md) |
| `verifier-admitted`, `verifier-removed` | Verifier identity and operator | [roles.md](roles.md) |
| `ballot`, `sponsorship`, `vote`, `outcome` | As §5 | [voting.md](voting.md) |
| `quarantine`, `quarantine-lapsed` | Trust-root digest, reason class | [trust-roots.md](trust-roots.md) |
| `probe-batch`, `usage-summary`, `score-snapshot`, `dispute-outcome` | As §5 | [reputation.md](reputation.md) |
| `delist`, `delist-lifted` | Subject, reason class, term | [reputation.md](reputation.md) §8 |
| `project-registration`, `feature-proposal`, `pledge`, `work-claim`, `delivery`, `acceptance`, `payout-reference`, `refund-reference` | As §5 | [funded-features.md](funded-features.md) |
| `peering-agreement` (digest), `failover-decision`, `failover-drill`, `erasure-statement` | As §5 | [peering.md](peering.md) |
| `requirement-profile` (digest) | As §5 | [posture-search.md](posture-search.md) |
| `contribution-notice`, `contribution-frozen`, `contribution-restored` | Group, class, epoch | [contribution-rule.md](contribution-rule.md) |

An effect counts only under a checkpoint co-signed by the governed co-signer
threshold.

## 7. Transport

- QUIC (RFC 9000) with TLS 1.3, hybrid ML-KEM key exchange through the
  stack's QUIC configuration. Peer authentication is the admission
  certificate; until the TLS stack supports post-quantum certificates, a
  classical certificate is used with a post-quantum signature over the
  session's exporter value sent as the first message, and a session without
  it is closed **[confirm: the Go standard library's post-quantum certificate
  status at build time]**.
- One ALPN identifier per protocol major. A node accepts its current and
  previous major.

## 8. Algorithm agility and limits

- Suites live in the governed suite list; identifiers carry their algorithm;
  checkpoints are co-signed in every active suite.
- Record sizes, lifetimes, quotas, rate limits, thresholds and periods are
  governed parameters. First values are set from the stage 0 load tests and
  voted onto the list.

## 9. Proof

- Committed test vectors for every object and entry kind.
- A fuzz target for every parser.
- A current-with-previous compatibility matrix in CI for every protocol.
