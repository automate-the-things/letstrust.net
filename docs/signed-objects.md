# letstrust.net — Signed objects

> **Status: NORMATIVE** · Scope: every object the network signs, stores, logs or sends
> Conflicts with this document are defects. Fix them here first.
> Formats change freely until launch stage 1 and are frozen from it ([launch-stages.md](launch-stages.md)).

---

## 1. Network identity

- The genesis document holds the network name; the genesis key set with its
  size and threshold; the bootstrap CA pool, its member nodes, their member
  keys (ML-DSA-87) and the pool threshold `t` ([admission.md](admission.md)
  §6.1), whose first DKG and rotation certificates are the first
  `ca-ceremony` entries; the bootstrap holders of every pool (log node,
  co-signer with the co-signer threshold, Verifier, gateway, token issuer, publisher;
  [launch-stages.md](launch-stages.md) §4), and the five security council seats held by
  letstrust.net's named custodians, [trust-roots.md](trust-roots.md) §5); the
  seeded trust-root set ([trust-roots.md](trust-roots.md) §2); the first
  governed lists; and the first value of every governed parameter (§8). Its
  hash, with its hash algorithm, is the network ID.
- The network ID is bound into every signature, every handshake and the
  checkpoint origin line. An object from another network never verifies here.
- A key-set change is signed by the previous key set's threshold and logged
  **[confirm]**, so a client that was offline walks the chain forward from any
  key set it holds.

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
| Major version | Private label `-70001` | The payload schema's major |
| Network ID | Private label `-70002` | Equal to the verifier's network ID |

- **Hybrid signatures.** The default suite is a composite of a classical and
  an ML-DSA signature, carried as one COSE signature under the composite
  algorithm identifier at its pinned revision; until that identifier is final,
  as a COSE_Sign with two COSE_Signature entries over the same payload, each
  with its own `alg` and `kid`, both required; the private labels are in the
  body's protected header **[confirm: the composite identifier's status at the
  pinned revision]**.
- Verifiers check the bytes as received and never re-encode.
- An unknown protected-header label is a verification failure; an unknown
  unprotected label is ignored.
- A signature by a person's FIDO2 authenticator is carried as a WebAuthn
  assertion whose challenge is the digest of the payload; `alg` names that
  form with the private value `-70010` (WebAuthn assertion). Such a signature
  is classical until authenticators support a post-quantum suite; objects a
  person signs that carry lasting effect (votes, pledges, acceptances) are
  countersigned by the account's hybrid key held in the stack's KMS
  **[confirm]**.

### 2.1 Verification order

A verifier runs these steps in order; each failure refuses the object with a
typed error.

1. Decode the protected header; refuse an unknown label.
2. The network ID equals the verifier's.
3. The `typ` is known and its major is supported.
4. The `alg` is on the suite list at the reference checkpoint.
5. The `kid` resolves to a key bound at the reference checkpoint: the
   checkpoint the object names, else the verifier's latest co-signed one.
   For an account, the authenticator and the account key must both be bound
   in the fold at that checkpoint (§6).
6. The signer is authorised for the `typ` at that checkpoint, as §5's Signer
   column states.
7. Every signature verifies over the bytes as received: both components of a
   hybrid signature, and for a person both the authenticator assertion and
   the account-key countersignature.
8. Decode the payload and check its bounds (§3).
9. Check `expires_at` and `sequence` (§4).
10. Check the log receipt where §5 requires one.

A later revocation of a key voids only the objects whose reference checkpoint
is after it.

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
| `key-set-change` | Previous key set threshold **[confirm]** | Log | §1 |
| `genesis-countersignature` | Genesis key set threshold, over an outcome digest; ends the ballot's "Awaiting countersignature" state | Log | [voting.md](voting.md) §4, [trust-roots.md](trust-roots.md) §3 |
| `account`, `authenticator-added`, `authenticator-removed`, `account-key` | An administrator authenticator of the account, countersigned by the account key | Log | [admission.md](admission.md) §1 |
| `account-recovered` | The account's recovery-share quorum | Log | [admission.md](admission.md) §1 |
| `affiliation-declared` | An administrator of each account joined | Log | [admission.md](admission.md) §2 |
| `affiliation-merged` | Each publisher, from a related-group rule or a `dispute-outcome`; counts at the publisher threshold | Log | [admission.md](admission.md) §2, [reputation.md](reputation.md) §6 |
| `admission-request` | Operator administrator | Sent to the CA pool; digest logged | [admission.md](admission.md) |
| `node-record` | Node; carries `region` and `asn` (declared, checked against the addresses probes reach) | Directory | [directory.md](directory.md) §2 |
| `service-record`, `resource-record` | Owner (operator or tenant); a `service-record` carries `terms_ref`, `client_eligibility` and `sla` like an offer | Directory | [directory.md](directory.md), [resource-offering.md](resource-offering.md) §6a–§6c |
| `capability-record` | Verifier | Directory; digest logged | [claims.md](claims.md) §3 |
| `attestation-manifest` (head) | Verifier countersignature | Directory, with log receipt | [claims.md](claims.md) §4 |
| `plugin-listing` | Publisher | Directory | [posture-search.md](posture-search.md) |
| `trust-root-list` | Publishers' threshold, at each co-signed checkpoint; equals the fold for one purpose | Directory, with its checkpoint | [trust-roots.md](trust-roots.md) §7 |
| `role-key-change` | The seat holder's operator administrators | Log; effective at its checkpoint | [roles.md](roles.md) §4 |
| `site-list` | Genesis or current key set **[confirm]**; carries the `key-set-change` chain from the genesis key set | Directory, images, configuration | [ingress.md](ingress.md) §5 |
| `site-referral` | Gateway referral key, certified by the network CA | Sent to the client | [ingress.md](ingress.md) §2 |
| `announce-permit` | Publisher threshold, over the gateway's membership in the counted gateway `pool-roster` at a co-signed checkpoint; names the gateway node, that checkpoint and its steering weight; expires within the governed permit lifetime (first value one hour) | Sent to the gateway | [ingress.md](ingress.md) §3 |
| `log-fork` | Anyone; carries two co-signed checkpoints of one size with different roots, or a failed consistency proof | Log; shown on the network status | [architecture.md](architecture.md) §8a |
| `usage-record` | Provider node, countersigned by the consumer | Parties; a verifiable log | [reputation.md](reputation.md) §3 |
| `usage-summary` | Provider node, countersigned by the consumer; for secure storage, by the token issuer over the redeemed tokens' totals | Log | [reputation.md](reputation.md) §3, [secure-storage.md](secure-storage.md) §6a |
| `probe-batch` | Prober | Log | [reputation.md](reputation.md) §4 |
| `score-snapshot` | Each publisher ([roles.md](roles.md)) | Log | [reputation.md](reputation.md) §5 |
| `dispute-outcome` | Each publisher, from a panel verdict or the outcome of a `complaint` ballot; counts at the publisher threshold | Log | [disputes.md](disputes.md) §12, [reputation.md](reputation.md) §6, [voting.md](voting.md) §8 |
| `dispute-filing`, `dispute-evidence`, `witness-attestation`, `panel-enrol`, `panel-commit`, `panel-reveal`, `panel-draw`, `panel-verdict`, `dispute-appeal`, `assistant-triage` | As [disputes.md](disputes.md) §12 states | Log; evidence and triage bodies by digest | [disputes.md](disputes.md) §12 |
| `ballot` | Proposer | Log | [voting.md](voting.md) |
| `sponsorship` | Sponsor | Log | [voting.md](voting.md) §4 |
| `vote` | Voter | Log | [voting.md](voting.md) §5 |
| `vote-reveal` | Voter; the option and salt matching the entry's last commitment | Log | [voting.md](voting.md) §5 |
| `tally` | Anyone; the outcome counts only as the `outcome` entry | Log | [voting.md](voting.md) §6 |
| `outcome` | Each publisher; counts at the publisher threshold, after the tally | Log | [voting.md](voting.md) §6 |
| `quarantine` | Security council threshold; names its scope (a trust root, a TPM model, a firmware range of a model, or one hardware root) and its effect (`suspend` or `restrict`) | Log | [trust-roots.md](trust-roots.md) §5 |
| `measurement-quarantine` | Security council, 3 of its 5 members; names a measurement on the governed list and the advisory; only narrows the list | Log | [voting.md](voting.md) §7 |
| `admission-alarm` | Each publisher; counts at the publisher threshold; names the scope, the ratio to the 7-day baseline and the alarm level | Log; shown on the network status | [trust-roots.md](trust-roots.md) §5a |
| `ca-rotation-certificate` | The outgoing group key (FROST-Ed448), or the recovery key after an emergency DKG, **and** the ML-DSA-87 member keys of at least `t` pool members | Log, as a `rotate` entry; cached by digest | [admission.md](admission.md) §6.4 |
| `ca-batch-root` | The ML-DSA-87 member keys of at least `t` pool members; carries pool, batch number, checkpoint, leaf count, Merkle root and each member's count of FROST shares given | Log; cached by digest | [admission.md](admission.md) §6.5 |
| `pool-ticket` | The candidate's VRF key; its ECVRF output and proof (RFC 9381) over draw seed, role and epoch | Log | [roles.md](roles.md) §6 |
| `pool-roster` | Each publisher; counts at the publisher threshold; active members, standbys, ranked succession and key digests of one pool | Log | [roles.md](roles.md) §6 |
| `pool-change` | Each publisher; counts at the publisher threshold; a lapse, removal or promotion | Log | [roles.md](roles.md) §8 |
| `emergency-pool` | Genesis key set threshold; names a membership drawn by the VRF over the latest co-signed checkpoint from the eligible nodes, never a member by choice, and the trigger; a `pool-change-ratify` ballot ratifies it | Log | [roles.md](roles.md) §8, [admission.md](admission.md) §6.8 |
| `pool-bootstrap` | Genesis key set threshold; replaces a bootstrap holder; a `pool-change-ratify` ballot ratifies it once the voting component is on | Log | [launch-stages.md](launch-stages.md) §4 |
| `pool-alarm` | Each publisher; counts at the publisher threshold; names the alarm and the entries it rests on | Log; shown on the network status | [roles.md](roles.md) §11 |
| `role-ban` | Each publisher, from a penalty rule or a `dispute-outcome`; counts at the publisher threshold; names the subject, its hardware roots, its related group, the class and the term | Log | [reputation.md](reputation.md) §8 |
| `partition`, `partition-healed` | Each publisher, from the probe batches of one checkpoint; counts at the publisher threshold | Log; shown on the network status | [architecture.md](architecture.md) §8b.1 |
| `regional-checkpoint` | A regional log's checkpoint, co-signed by the region's co-signer pool; appended to the global log | Global log | [architecture.md](architecture.md) §8d.2 |
| `delist` | Outcome of a delisting ballot, or a rule | Log | [reputation.md](reputation.md) §8 |
| `project-registration` | Maintainer set | Log | [funded-features.md](funded-features.md) §2 |
| `feature-proposal`, `pledge`, `work-claim`, `delivery`, `acceptance`, `payout-reference`, `refund-reference` | As [funded-features.md](funded-features.md) states | Log | [funded-features.md](funded-features.md) |
| `out-of-scope` | Maintainer threshold, with a reason | Log | [funded-features.md](funded-features.md) §3 |
| `claim-release` | The claiming developer | Log | [funded-features.md](funded-features.md) §5 |
| `delivery-refusal` | Maintainer threshold, with a reason | Log | [funded-features.md](funded-features.md) §6, §7 |
| `payout-instruction` | An outcome: each publisher, counting at the publisher threshold | Log; sent to the payment service | [funded-features.md](funded-features.md) §9 |
| `offer-record` | Operator; carries `region`, `asn`, `terms_ref`, `client_eligibility` and `sla` | Directory | [resource-offering.md](resource-offering.md) §2, §6a–§6c |
| `sla-breach` | Each publisher, in the same recount as the score snapshot; counts at the publisher threshold; names the offer, the term, the measured value, the target and the `probe-batch` roots | Log | [resource-offering.md](resource-offering.md) §6c |
| `maintenance` | Operator; announced at least 1 epoch ahead | Log | [resource-offering.md](resource-offering.md) §6c |
| `node-migration` | The operator's administrators, and the old node's identity keys when it can still run | Log | [resource-offering.md](resource-offering.md) §3b, [admission.md](admission.md) §3 |
| `cell-location` | The tenant account key, used inside the cell | Directory | [modes.md](modes.md) §4 |
| `requirement-profile` | Tenant administrator threshold | Tenant; digest logged | [posture-search.md](posture-search.md) §4 |
| `peering-agreement` | Both parties' administrator thresholds | Parties; digest logged | [peering.md](peering.md) §1 |
| `failover-decision` | Health quorum or the owner's administrator threshold | Log | [peering.md](peering.md) §4 |
| `failover-drill` | The owner and the peer | Log | [peering.md](peering.md) §5 |
| `erasure-statement` | The peer environment's measured erasure routine | Log | [peering.md](peering.md) §6 |
| `contribution-notice` | Publishers' threshold | Log; sent to the group | [contribution-rule.md](contribution-rule.md) §6 |
| `storage-lease` | Per-object capability key | Provider; batch digest logged as `lease-batch` | [secure-storage.md](secure-storage.md) §9 |
| `erasure-claim` | Node's measured erasure routine | Log (digest) | [secure-storage.md](secure-storage.md) §9 |
| `storage-token` | Token-issuer pool, by threshold blind signature of at least `t` members | Redeemed at the one provider whose node ID the owner put in the blinded message; that provider refuses a token not bound to it and keeps its own spent set | [secure-storage.md](secure-storage.md) §6, §6a |
| `token-issuer-key` | Token-issuer pool, its threshold key for one epoch | Log; providers accept only keys in the fold | [secure-storage.md](secure-storage.md) §6a |
| `storage-issuance` | Token issuer, each epoch, per related group | Log | [secure-storage.md](secure-storage.md) §6a |
| `repair-record` | The owner's agent | Sealed to the repair service the owner names; never in the directory or the log | [secure-storage.md](secure-storage.md) §7 |
| `block-corrupt` | Provider node; names the lease digest | Log | [secure-storage.md](secure-storage.md) §7b |
| `rate-hint` | Gateway | Exchanged between gateways; not logged | [ddos-protection.md](ddos-protection.md) §5.8 |
| `withdrawal-notice` | Gateway; the reason, the time of withdrawal and 5 alternate gateways from at least 3 regions of the current roster | Broadcast; not logged | [ingress.md](ingress.md) §9 |
| `home-region` | The record's `owner`; names its home region | Directory, two-level structure only | [directory.md](directory.md) §2, §8 |
| `light-identity` | An administrator authenticator of the controlling account, with the account key; light key, device class, expiry | Log | [light-nodes.md](light-nodes.md) §2 |
| `light-revoked` | The account, or the penalty rule | Log | [light-nodes.md](light-nodes.md) §5 |
| `agent-certificate` | Host node key, countersigned by the controlling account key | Digest logged | [agents.md](agents.md) §2 |
| `agent-revocation` | As the revocation type states: an administrator of the controlling account, the host node, or the security council threshold | Log | [agents.md](agents.md) §10 |
| `agent-reinstated` | An administrator of the controlling account | Log | [agents.md](agents.md) §9 |
| `agent-audit` | Host node, per agent each epoch | Log | [agents.md](agents.md) §8.2 |
| `task-result` | The agent | Parties | [agents.md](agents.md) §6 |
| `agent-listing` | The agent, with the `standard` scope | Directory | [agents.md](agents.md) §4 |
| `dns-record` | The name's controller | Directory | [dns.md](dns.md) §3 |
| `domain-ownership` | Each publisher, from at least three checkers' reports or the parent controller's signed grant; states a current or an ended ownership; counts at the publisher threshold | Log | [dns.md](dns.md) §5.1 |
| `org-identity` | Each publisher, from the checkers' reports; counts at the publisher threshold | Log | [federation.md](federation.md) §2.1 |
| `org-link`, `org-unlink` | An organization administrator and the account | Log | [federation.md](federation.md) §2.1 |
| `federation-agreement` | Both organizations' administrators, with their account keys | Parties; digest logged | [federation.md](federation.md) §3 |
| `federation-revoke` | An organization administrator | Log | [federation.md](federation.md) §3.1 |
| `idp-link` | The account key, asserted by its hardware authenticator | Log | [federation.md](federation.md) §5 |
| `org-listing` | An organization administrator | Directory | [federation.md](federation.md) §3 |

## 6. Log entry kinds

Every network entry is an `external` entry of the stack's transparency log,
appended under the network's identity, whose body is one envelope from §5 or a
digest of one. This repository publishes each kind's schema; its reader
refuses an unknown kind or major.

| Kind | Body | Effect |
|---|---|---|
| `key-set-change`, `genesis-countersignature` | As §5 | §1, [trust-roots.md](trust-roots.md) §3 |
| `account`, `authenticator-added`, `authenticator-removed`, `account-key`, `account-recovered` | Account ID; authenticator credential digest (with its attestation certificate digest) or account-key digest; signer | [admission.md](admission.md) §1 |
| `affiliation-declared`, `affiliation-merged` | The accounts joined, reason class | [admission.md](admission.md) §2 |
| `admission-request` (digest) | As §5 | [admission.md](admission.md) |
| `admission`, `admission-revoked`, `admission-suspended` | Admission certificate digest, operator, hardware-root uniqueness value, attested attributes | [admission.md](admission.md) |
| `admission-reinstated` | Admission certificate digest, verdict digest, trust root | [admission.md](admission.md) §3 |
| `ca-ceremony` | Kind (`member-key`, `member-retire`, `dkg`, `rotate`, `refresh`, `reshare` or `emergency-dkg`), pool, and the body and signers [admission.md](admission.md) §6.7 states; a `rotate` entry carries the `ca-rotation-certificate` | [admission.md](admission.md) §6 |
| `ca-batch-root` | As §5 | [admission.md](admission.md) §6.5 |
| `capability-digest` | Capability record digest | [claims.md](claims.md) |
| `record-published` | Kind, owner, name, sequence, record digest; appended by the publisher when it puts an `offer-record`, `service-record`, `resource-record`, `attestation-manifest` or `plugin-listing` | [posture-search.md](posture-search.md) §1 |
| `verifier-admitted`, `verifier-removed` | Verifier identity and operator | [roles.md](roles.md) |
| `pool-ticket`, `pool-roster`, `pool-change`, `pool-alarm` | As §5 | [roles.md](roles.md) §6, §8, §11 |
| `emergency-pool` | Pool, the membership drawn by the VRF, the checkpoint drawn over, the trigger; ratified by `pool-change-ratify` ([voting.md](voting.md) §4) | [roles.md](roles.md) §8, [admission.md](admission.md) §6.8 |
| `pool-bootstrap` | Pool, the holder replaced and its replacement's key digests | [launch-stages.md](launch-stages.md) §4 |
| `partition`, `partition-healed`, `regional-checkpoint` | As §5 | [architecture.md](architecture.md) §8b.1, §8d.2 |
| `role-key-change` | Pool role, old and new key digests, signer | [roles.md](roles.md) §4 |
| `log-fork` | As §5 | [architecture.md](architecture.md) §8a |
| `ballot`, `sponsorship`, `vote`, `vote-reveal`, `tally`, `outcome` | As §5 | [voting.md](voting.md) |
| `measurement-quarantine` | As §5 | [voting.md](voting.md) §7 |
| `quarantine`, `quarantine-lapsed` | Trust-root digest, scope (root, model, firmware range or hardware root), effect, reason class | [trust-roots.md](trust-roots.md) §5 |
| `admission-alarm`, `admission-paused`, `admission-pause-lapsed` | Scope, ratio to baseline, level; a pause names its end | [trust-roots.md](trust-roots.md) §5a |
| `probe-batch`, `usage-summary`, `score-snapshot`, `dispute-outcome` | As §5 | [reputation.md](reputation.md) |
| `delist`, `delist-lifted` | Subject, reason class, term | [reputation.md](reputation.md) §8 |
| `role-ban` | As §5 | [reputation.md](reputation.md) §8 |
| `dispute-filing`, `dispute-evidence` (digest), `witness-attestation`, `panel-enrol`, `panel-commit`, `panel-reveal`, `panel-draw`, `panel-verdict`, `dispute-appeal`, `assistant-triage` (digest) | As [disputes.md](disputes.md) §12 | [disputes.md](disputes.md) |
| `sla-breach`, `maintenance`, `node-migration` | As §5 | [resource-offering.md](resource-offering.md) §3b, §6c |
| `project-registration`, `feature-proposal`, `pledge`, `work-claim`, `delivery`, `acceptance`, `payout-reference`, `refund-reference`, `out-of-scope`, `claim-release`, `delivery-refusal`, `payout-instruction` | As §5 | [funded-features.md](funded-features.md) |
| `peering-agreement` (digest), `failover-decision`, `failover-drill`, `erasure-statement` | As §5 | [peering.md](peering.md) |
| `requirement-profile` (digest) | As §5 | [posture-search.md](posture-search.md) |
| `contribution-notice`, `contribution-frozen`, `contribution-restored` | Group, class, epoch | [contribution-rule.md](contribution-rule.md) |
| `storage-issuance` | Token issuer, related group, class, byte-epochs issued, epoch; folded into `allocated` | [secure-storage.md](secure-storage.md) §6a, [contribution-rule.md](contribution-rule.md) §1 |
| `token-issuer-key` | Token-issuer pool, epoch, threshold public key | [secure-storage.md](secure-storage.md) §6a |
| `lease-batch` | Digest of a provider's batch of `storage-lease` objects for one epoch | [secure-storage.md](secure-storage.md) §9 |
| `erasure-claim` (digest) | As §5 | [secure-storage.md](secure-storage.md) §9 |
| `block-corrupt` | As §5 | [secure-storage.md](secure-storage.md) §7b |
| `light-identity`, `light-revoked` | As §5 | [light-nodes.md](light-nodes.md) |
| `agent-certificate` (digest), `agent-revocation`, `agent-reinstated`, `agent-audit` | As §5 | [agents.md](agents.md) |
| `domain-ownership` | As §5 | [dns.md](dns.md) §5.1 |
| `org-identity`, `org-link`, `org-unlink`, `federation-agreement` (digest), `federation-revoke`, `idp-link` | As §5 | [federation.md](federation.md) |

An effect counts only under a checkpoint co-signed by the governed co-signer
threshold. A signature by an account (a vote, a pledge, an acceptance) counts
only if its authenticator is an administrator of the account and its account
key is bound, both in the fold of these entries at the checkpoint it is
verified against (§2.1 step 5); related groups are the fold of the account
and affiliation entries at a checkpoint.

## 7. Transport

- QUIC (RFC 9000) with TLS 1.3. Key exchange is ML-KEM-1024 and X25519,
  both required, through the stack's QUIC configuration.
- **Who authenticates.** Node-to-node protocols authenticate both sides with
  the admission certificate, accepted only as [admission.md](admission.md) §6
  states. First-contact protocols on anycast authenticate the server only.
  Account and administrator sessions authenticate the client with the account
  key or a WebAuthn assertion over the exporter value. Device sessions use the
  device's enrolment credential.
- TLS carries the admission certificate, and the handshake is signed by the
  node's TPM P-384 key. The first message is an ML-DSA-87 signature by the
  node's ML-DSA key over the session's exporter value and the network ID; a
  session without it is closed ([admission.md](admission.md) §9).
- One ALPN identifier per protocol major. A node accepts its current and
  previous major; the previous major is refused from the epoch
  [voting.md](voting.md) §7 sets for it.

## 8. Algorithm agility and limits

- Suites live in the governed suite list, which holds only hybrid or
  post-quantum suites; an outcome adding a classical-only suite is refused by
  the `rule` hook. Identifiers carry their algorithm; checkpoints are
  co-signed in every active suite **[confirm: a post-quantum C2SP cosignature
  algorithm]**.
- Classical exceptions, each listed here and in
  [threat-model.md](threat-model.md) §4: FIDO2 assertions (countersigned by
  the account key), the TPM P-384 half of a node's identity, always paired
  with its ML-DSA-87 half ([admission.md](admission.md) §9), the
  FROST-Ed448 half of an admission certificate, always paired with its
  ML-DSA-87 batch half ([admission.md](admission.md) §6.5), blind storage tokens, the network zone's Ed448 key-signing key
  ([dns.md](dns.md) §6), and hardware evidence chains **[confirm]**.
- Anchors: the genesis document and `trust-root-emergency` actions are
  signed with ML-DSA-87 and SLH-DSA, both required
  ([admission.md](admission.md) §9).
- Record sizes, lifetimes, quotas, rate limits, thresholds and periods are
  governed parameters. First values are in each network's genesis document:
  the test network's from the design pages, production's from the stage 0
  load tests; later changes are by `rule-change`.

## 9. Proof

- Committed test vectors for every object and entry kind.
- A fuzz target for every parser.
- A current-with-previous compatibility matrix in CI for every protocol.
