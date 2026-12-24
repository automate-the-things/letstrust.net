# letstrust.net — Accounts, operators and nodes

> **Status: NORMATIVE** · Scope: rows `network-admission`, `network-ca`, `trust-root-effects`, `tenant-onboarding`
> Conflicts with this document are defects. Fix them here first.
> Identities, factors, certificates and appraisal are the stack's, reached through the platform SDK; this page states the flows the network runs over them.

---

## 1. Accounts

An account is a tenant of the network's deployment with its first
administrator. There is no account without a hardware authenticator.

1. A person reaches a gateway on the anycast address ([ingress.md](ingress.md)).
2. They register a FIDO2 authenticator as the account's first administrator
   through the platform's IAM. A platform authenticator or a password is
   refused: votes, pledges and destructive operations need a hardware-key
   signature. Qualifying authenticators are a governed list (authenticator
   model identifiers and their attestation roots, under trust-root purpose
   `fido-attestation`, [trust-roots.md](trust-roots.md) §1). Registration
   requires an attestation statement that chains to an active root of that
   purpose; `none` attestation is refused.
3. The account receives a hybrid signing key in the stack's KMS, bound to the
   account, used to countersign what its administrators sign
   ([signed-objects.md](signed-objects.md) §2) **[confirm]**.
4. Account kinds are attributes, not separate accounts: an account may be a
   consumer, an operator, a developer and a maintainer at once. An account
   may also certify light identities for devices that cannot be admitted
   ([light-nodes.md](light-nodes.md) §2), and its administrators sign in to
   the browser gateway with a WebAuthn assertion
   ([browser-gateway.md](browser-gateway.md) §5).
5. Every registration, removal and recovery is logged
   ([signed-objects.md](signed-objects.md) §6: `account`,
   `authenticator-added`, `authenticator-removed`, `account-key`,
   `account-recovered`). A signature by an account counts only if its
   authenticator and account key are bound in the fold at the checkpoint it
   is verified against.

| Failure | Result |
|---|---|
| The authenticator is not a hardware authenticator, or registration fails | No account |
| The attestation does not chain to an active `fido-attestation` root, or is `none` | `authenticator-not-qualifying` |
| At stage 0, the account is not on the governed `invited` list ([launch-stages.md](launch-stages.md) §3) | `not-invited` |
| Account-creation limit for the client address, prefix or attestation certificate reached | Refused before any work ([ddos-protection.md](ddos-protection.md) §5.2) |
| An adaptive puzzle is required and missing or wrong | Refused before any work ([ddos-protection.md](ddos-protection.md) §5.2) |

Recovery: another administrator adds a replacement authenticator. With every
authenticator lost, the account's recovery shares (split at creation, held by
its administrators) enrol a new one. With both lost, the account is lost; its
logged history stays.

## 2. Operators

- An operator is an account whose administrators sign node admission
  requests. Every admission names its operator, so roles, scores and delist
  entries apply per node and per operator.
- An operator accepts the operator terms before its first node is admitted;
  the accepted terms version is logged with the first admission. A request
  from an operator without accepted terms is refused
  (`operator-terms-not-accepted`).
- Operator identity for reputation and votes is the account. Accounts linked
  by a shared administrator authenticator, a shared recovery share holder or a
  declared affiliation are one **related group**
  ([reputation.md](reputation.md) §6, [voting.md](voting.md) §3). Related
  groups are the fold, at a checkpoint, of the logged account entries (§1)
  and the `affiliation-declared` and `affiliation-merged` entries
  ([signed-objects.md](signed-objects.md) §6).

## 3. Nodes

A node is admitted on a hardware root of trust used once per network. An
operator sets up a network node the way a device is set up on a self-run
platform: register, log in, define the device, boot the image, enrol, pull
the config. The control plane it enrols with is the network or the
operator's own platform (§8).

1. **Account and operator.** The operator's account exists (§1) and has
   accepted the operator terms (§2).
2. **Device profile.** An administrator, logged in with a FIDO2
   authenticator, creates a device profile from one of the platform's canned
   templates or a custom one: the node's resources, services and local
   settings. The profile is the operator's config. Network roles, seats and
   governed lists are never in it; they always come from the log.
3. **Admission request.** The administrator signs an `admission-request`
   naming the operator, the network ID and the profile digest, and either a
   prestaged chip identity (the EK or DeviceID public key, when the operator
   holds the hardware) or a one-time enrolment key with an expiry, which the
   node presents when it enrols.
4. **Boot.** The node boots the supported image or ISO for its hardware. Its
   measurement is on the governed measurement list, and it carries the trust
   bootstrap: the network ID, the genesis key set and the control plane's
   address.
5. **Identity keys.** In its measured runtime the node generates its
   composite identity; both halves are always required (§9):
   - an ML-DSA-87 key, sealed to the TPM under the measured-boot PCR policy
     (in a confidential VM, held in its encrypted memory);
   - an ECDSA P-384 key generated in the TPM, which never leaves it, and
     certified by the IAK with TPM2_Certify (on a DICE device, by the DICE
     alias key).

   The node ID is the digest of both public keys.
6. **Enrolment.** The node runs ACME `enroll-01` against the control plane.
   It is the platform's TCG-CSR-IDEVID ceremony: the IAK, a CSR carrying both
   identity public keys and the request digest, the EK certificate or the EK
   endorsement below, and a TPM quote over a nonce from the CA. Credential
   activation follows: the CA encrypts a challenge to the EK with
   MakeCredential, bound to the IAK's name, and only the TPM holding both
   keys recovers it with ActivateCredential. This proves that the IAK, the
   quote and the P-384 key live in the TPM whose EK was endorsed.

   | Root of trust | How the EK is endorsed | Evidence format |
   |---|---|---|
   | Discrete or firmware TPM 2.0, a firmware TPM in Arm TrustZone included | The EK certificate chains to the manufacturer's root (trust-root purpose `tcg-ek`) | `tpm` |
   | vTPM inside a SEV-SNP, TDX or CCA confidential VM | The confidential VM's report, whose report data binds the vTPM's EK public key, chains to the processor vendor's root | `sev-snp`, `tdx` or `cca`, with `tpm` |
   | DICE device | The DICE variant of `enroll-01`: the DeviceID certificate chains to the vendor's root, the alias key stands in for the IAK, and a signature by the alias key over the CA's challenge stands in for credential activation | `dice` |

   SEV-SNP, TDX and CCA (Arm's Confidential Compute Architecture, the Armv9
   Realms) have no credential activation and no sealing of their own. They
   endorse the vTPM that runs inside the confidential VM, and the TPM flow
   runs on it unchanged.
7. **Appraisal.** An admitted Verifier of another related group than the
   node's operator, assigned by the checkpoint ([claims.md](claims.md) §3),
   appraises the evidence against the governed lists (measurement,
   qualifying hardware, firmware floor) and against the network's trust-root
   set at the current checkpoint ([trust-roots.md](trust-roots.md)). Every
   certificate in the endorsement chain must chain to an active root of the
   purpose the evidence format names.
8. **Uniqueness.** The hardware-root uniqueness value is checked against the
   log. A root already admitted on this network is refused. The value is a
   network-scoped digest, digest(network ID ‖ format ‖ chip identity), with
   one admission per physical processor or chip:

   | Evidence format | Chip identity |
   |---|---|
   | `tpm` | The EK public key |
   | `sev-snp` | CHIP_ID |
   | `tdx` | The platform instance identifier of the PCK certificate |
   | `cca` | The platform instance ID claim |
   | `dice` | The DeviceID public key |
   | vTPM inside a confidential VM | The processor's value above |

   One machine carrying two roots (a discrete and a firmware TPM, for
   example) is admitted once. A TCB or firmware update does not change the
   value. Confidential guests beyond the first on one processor run as units,
   not as nodes.
9. **Issuance.** The CA pool issues (§6). Each pool member that takes part
   checks the request on its own and gives its FROST signature share only if
   every check passes: the operator administrator's signature, bound in the
   fold; the affirming result of the assigned Verifier; the uniqueness value
   unused; both identity keys bound in the evidence. At least `t` shares make
   the classical half, a FROST-Ed448 signature by the current issuing key.
   The certificate then joins the open issuance batch. When the batch closes
   at the next checkpoint, at least `t` members sign its Merkle root with
   their ML-DSA-87 member keys, and the certificate receives its inclusion
   proof: the post-quantum half. `enroll-01` returns the admission
   certificate with both halves; it is the node's network LDevID. A key
   change is a new admission request under the same uniqueness value.
10. **Admission.** The `admission` entry is appended with the uniqueness
    value, the operator, the trust root the chain ended at, and the attested
    attributes (among them the chip manufacturer, model and firmware version
    the evidence states, which narrowed quarantines match,
    [trust-roots.md](trust-roots.md) §5). The node is admitted only once its
    `admission` entry and its batch root are under a co-signed checkpoint.
11. **Config.** The node fetches its device profile from the control plane
    over mTLS with its admission certificate, and its roles, pool
    memberships and governed lists from the log.

```mermaid
sequenceDiagram
  autonumber
  participant Op as Operator admin (FIDO2)
  participant CP as Control plane
  participant N as Node (measured image)
  participant CA as CA pool (enroll-01)
  participant V as Verifier (another related group)
  participant L as Transparency log (co-signed)
  Op->>CP: log in, create device profile from a template
  Op->>CP: sign admission-request (operator, network ID, profile digest)
  N->>N: boot supported image, generate ML-DSA-87 and TPM P-384 keys
  N->>CA: enroll-01 (IAK, CSR, EK endorsement, quote)
  CA->>N: MakeCredential challenge to the EK
  N-->>CA: ActivateCredential answer
  CA->>V: appraise evidence
  V->>V: governed lists, trust-root set at checkpoint
  V->>L: uniqueness value already used?
  V-->>CA: affirming result
  CA->>CA: each member checks, t FROST shares (classical half)
  Note over CA,L: batch closes at the next checkpoint
  CA->>CA: t members sign the batch root (ML-DSA-87)
  CA->>L: batch root
  CA->>L: admission entry (operator, root, attributes)
  CA-->>N: admission certificate with inclusion proof
  L-->>N: admitted once both entries are under a co-signed checkpoint
  N->>CP: fetch device profile over mTLS
  V-->>N: capability record (every appraisal)
```

| State | Enters when | Leaves when |
|---|---|---|
| Requested | The request is received | Admitted, or refused with a typed error |
| Admitted | The entry is under a co-signed checkpoint | Suspended or revoked |
| Suspended | A continuous-attestation verdict fails or passes its governed maximum age; the trust root its chain ended at is quarantined or removed ([trust-roots.md](trust-roots.md) §6); its operator is delisted | A fresh passing verdict whose chain ends at an active root, and no delisting in force; the exit is logged as `admission-reinstated` |
| Revoked | Operator withdrawal; a removal ballot outcome; a measurement retired with no upgrade within the window; a ratified `hardware-root` quarantine of its hardware root; the removal of its trust root, at once or at the end of the removal window ([trust-roots.md](trust-roots.md) §6) | Never; the hardware root stays used |

A suspended node keeps its records but holds no rule role, its pool seats
are suspended ([roles.md](roles.md) §1), it is not returned by search and it is
given no new unit. A node whose verdict cannot be refreshed because the
Verifier is unreachable is not suspended until the governed grace window
passes.

| Refusal | Typed error |
|---|---|
| Measurement not on the governed list | `measurement-not-admitted` |
| Hardware class not on the qualifying list | `hardware-not-qualifying` |
| Firmware below the governed floor | `firmware-below-floor` |
| Endorsement chain does not end at an active trust root of the right purpose | `trust-root-not-active` |
| The appraising Verifier's trust-root store is older than the staleness bound ([trust-roots.md](trust-roots.md) §11) | `trust-roots-stale` |
| Evidence older than the governed freshness bound, or replayed | `evidence-stale` |
| Hardware root already admitted | `hardware-root-used` |
| Request not signed by an administrator of the named operator | `operator-signature-invalid` |
| Operator has not accepted the operator terms | `operator-terms-not-accepted` |
| At stage 0, the operator is not on the governed `invited` list | `not-invited` |
| Network ID mismatch | `wrong-network` |
| Operator's admissions in this epoch at its governed limit | `admission-rate-limited` |
| Operator delisted | `operator-delisted` |
| One-time enrolment key unknown, expired or already used, or the prestaged chip identity does not match | `enrolment-credential-invalid` |
| Credential activation fails, or the DICE challenge signature does not verify | `credential-activation-failed` |
| An identity key is not certified by the IAK (or the DICE alias key), or not named in the CSR | `identity-key-not-bound` |
| A vTPM's EK is not bound in the report data of an appraised confidential VM | `vtpm-not-endorsed` |
| The EK, DeviceID or an intermediate certificate is on its vendor's revocation list, or the hardware root is under a `hardware-root` quarantine ([trust-roots.md](trust-roots.md) §5) | `endorsement-revoked` |
| Admissions under the chain's trust root, manufacturer or model are paused by an admission alarm ([trust-roots.md](trust-roots.md) §5a) | `admission-paused` |
| The CA pool's pending queue is full; the error carries a retry time (§6.9) | `ca-busy` |
| The CA pool is degraded and issues no new admission (§6.8) | `ca-degraded` |

### 3.1 Hardware replacement

A node whose TPM, processor or board fails is replaced by a new node that
keeps the old node's history. What happens to its offers and the data it
held is in [resource-offering.md](resource-offering.md) §3b.

- **Entry.** A `node-migration` entry names the old node ID, the new node ID
  and the reason (`tpm-failure`, `board-failure`, `processor-failure`,
  `planned`). The operator's administrators sign it at their usual
  threshold, and the old node signs with its identity key when it can still
  run. The new node's `admission-request` names the old node.
- **Admission.** The new node passes `enroll-01` on its own hardware root
  with a fresh uniqueness value; the old hardware root stays used and is
  never reusable. The new node belongs to the same operator
  (`migration-operator-mismatch`), and no pool seat moves with it.
- **History.** At the checkpoint of the entry the old node is revoked. The
  new node carries the old node's tenure and the migration score carry of
  its node score (§7), under the migration probation (§7), in which it holds
  no pool seat and is not drawn for one ([roles.md](roles.md) §6). An upheld
  violation during probation extends the probation by its length
  **[confirm]**.
- **Rate.** A node identity migrates at most once per migration period (§7;
  `migration-too-soon`). The migration count is in the node record.
- **Leases and tokens** bound to the old node ID are remapped by the entry
  ([resource-offering.md](resource-offering.md) §3b).

## 4. Qualifying hardware

Which classes qualify is a governed list. A class is a value from the stack's
registry of evidence formats; a new platform is a new registered format with
its trust anchor (a trust-root purpose) and reference values, with no change
to admission.

| Role need | First list content |
|---|---|
| Admission (any node) | Trusted classes: a discrete or firmware TPM 2.0 with a vendor endorsement chain, DICE devices (a firmware TPM in Arm TrustZone is a firmware TPM); confidential classes: SEV-SNP, TDX, Arm CCA; a virtual TPM only inside an appraised confidential VM, endorsed by its report (§3 step 6) |
| Trusted host, storage host, network host | Any trusted or confidential class |
| Confidential host, cell host | A confidential class (`sev-snp`, `tdx`, `cca`) |
| GPU host | A registered GPU evidence format for `gpu-confidential`; GPU inventory in the launch register for `gpu-trusted` |
| Role keys (log node, co-signer, CA pool member, council) | The custody rule ([roles.md](roles.md) §4) |
| CA pool member | A discrete TPM 2.0 or a confidential class, with the custody rule; a firmware TPM alone does not qualify **[confirm]** (§6.1) |

A cloud provider's vTPM qualifies only inside an appraised confidential VM
(cloud SEV-SNP or TDX); its upper-layer claims are class `endorsed` and never
satisfy a predicate or role rule that asks for `measured`. A plain cloud
vTPM instance is refused with `hardware-not-qualifying`.

## 5. Continuous attestation

A node's verdict is refreshed for as long as it is admitted, at the governed
interval, and each affirming appraisal yields a new capability record
([claims.md](claims.md) §3). A failed verdict suspends the node at once and
voids its capability record; the platform's admit-on-fresh-verdict pattern is
the mechanism.

## 6. Network CA

The network CA is a hybrid threshold CA held by the **CA pool**. No CA
private key exists in one place: the classical half of every certificate is
a FROST threshold signature, and the post-quantum half is a Merkle batch
whose root at least `t` pool members sign with ML-DSA-87. Both halves are
always required. The CA pool also holds the network zone's key-signing key,
a separate long-lived FROST group key ([dns.md](dns.md) §6).

### 6.1 The CA pool

- **Size.** `n = clamp(round(p × N), floor, cap)`, where N is the number of
  nodes admitted at the epoch's checkpoint and p falls with network size
  (§7). The pool rules every pool role shares are in
  [roles.md](roles.md): sizing (§5), VRF selection, tenure and probation
  (§6), diversity caps (§7), standby and failover (§8), and duty metrics and
  alarms (§11).
- **Threshold.** `t = ceil(2n/3)`, for the FROST groups and for batch roots
  alike. A certificate is forged only by `t` colluding members; availability
  comes from the standby set, the staggered groups and the renewal grace
  rule (§6.8), not from a low threshold.
- **Selection.** Members are drawn by a VRF over the epoch's co-signed
  checkpoint from the eligible nodes: operator score at least the CA minimum,
  at least 180 days admitted, the uptime floor, and a discrete TPM 2.0 or a
  confidential class with the custody rule ([roles.md](roles.md) §4)
  **[confirm]**. A draw that breaks a diversity cap skips to the next VRF
  candidate; no one trust root ends the admission chains of `n − t` or more
  members.
- **Epochs and terms.** A membership epoch is 30 days. A member serves at
  most 2 consecutive epochs, then sits out 1. A first epoch is probationary:
  the member serves as a standby only. At most 10 % of the pool turns over in
  one epoch. No ballot grants a pool seat by name; a removal ballot can
  remove a member.
- **Regional pools.** From 100M admitted nodes the CA splits into regional
  pools, one per governed region, each sized by the same rule with its own
  cap. A regional pool draws from its region's eligible nodes (the measured
  region of the node) and issues for its region's nodes. A region whose pool
  misses 3 consecutive rotations hands issuance to the adjacent region's
  pool until it recovers. Verification is the same in every region: the
  fold names each regional pool's members.
- **Bootstrap.** While N is too small to meet the floor, the genesis document
  names the bootstrap pool and its member keys
  ([signed-objects.md](signed-objects.md) §1), and the bootstrap phases of
  [launch-stages.md](launch-stages.md) §4 set the minimum operators and ASNs
  the pool spans.

### 6.2 Member keys and shares

Each pool member holds:

- **Its member key.** A long-term ML-DSA-87 key in its custody boundary
  under the custody rule, registered by a `ca-ceremony` entry of kind
  `member-key` when the member is drawn and retired by `member-retire` when
  it leaves. A retired member key signs nothing after the checkpoint that
  carries the entry. A lost member key is never restored; the member leaves
  and the next standby is promoted.
- **Its FROST shares.** A share of each issuing group's current key and of
  the pool's recovery key (§6.3), kept in the node's KMS and sealed to the
  TPM under the measured-boot policy (in a confidential VM, in its encrypted
  memory). The KMS refuses share use above the governed signing-rate cap.

The classical suite is FROST (RFC 9591) with ciphersuite FROST(Ed448,
SHAKE256), the strongest suite RFC 9591 defines; the suite is governed. A
FROST(Ed448) signature verifies as an ordinary Ed448 signature (RFC 8032)
under the group public key. Every key comes from a distributed key generation
(DKG) among the members, with no trusted dealer: Pedersen DKG with proofs of
possession, its messages carried over node-to-node sessions (ML-KEM-1024 and
X25519). A participant whose commitment or share fails verification is named
by a logged complaint and excluded; the DKG continues with the rest if at
least `t` remain.

### 6.3 Issuing groups, rotation, refresh and reshare

- **Issuing groups.** The pool runs four issuing groups, A1, A2, B1 and B2,
  each with its own FROST key over the whole pool's membership at threshold
  `t`. A1 and A2 rotate on the hour, B1 and B2 on the half hour, so two groups
  issue while the other two rotate and issuance never stops. Requests are
  spread across the healthy groups.
- **Hourly rotation.** Each group's issuing key rotates every hour. The DKG
  for the next key starts 15 minutes before the rotation and finishes in
  about 10 minutes. The new key issues from the rotation for one hour; a
  signing session already started under the outgoing key finishes under it
  within the governed overlap (first value 5 minutes).
- **Recovery key.** Each pool also holds one long-lived FROST(Ed448) key,
  shared among the members and the standby set at threshold `t`. It signs
  only a rotation certificate after an emergency DKG, in place of an outgoing
  key that can no longer sign (§6.8). It never signs a node certificate.
- **Refresh.** A refresh renews shares and keeps the group public key. The
  recovery key's member shares are refreshed every 30 days and its standby
  shares every 7 days. An issuing key that keeps issuing past its hour under
  recovery level 1 (§6.8) is refreshed at each rotation it misses. Each
  refresh is a `ca-ceremony` entry of kind `refresh`.
- **Reshare.** Any membership change (a lapse, a promotion, a removal, the
  epoch's turnover) triggers a reshare of every current issuing key, of
  the recovery key and of the network zone's key-signing key
  ([dns.md](dns.md) §6) to the new membership, keeping their public keys. A
  departed member's old shares are then useless. Each reshare is a
  `ca-ceremony` entry of kind `reshare`.

```mermaid
gantt
  title Issuing groups: hourly rotation, DKG 15 minutes ahead
  dateFormat HH:mm
  axisFormat %H:%M
  section A1 and A2
  Issue key k        :a0, 00:00, 60m
  DKG for key k+1    :crit, ad1, 00:45, 10m
  Issue key k+1      :a1, 01:00, 60m
  DKG for key k+2    :crit, ad2, 01:45, 10m
  section B1 and B2
  Issue key k        :b0, 00:30, 60m
  DKG for key k+1    :crit, bd1, 01:15, 10m
  Issue key k+1      :b1, 01:30, 60m
```

### 6.4 The rotation certificate

A rotation certificate (a `ca-rotation-certificate`,
[signed-objects.md](signed-objects.md) §5) binds:

- the pool, the group and the rotation number;
- the new group public key and its issuing window;
- the digest of the `dkg` entry that produced the key.

It is signed by the outgoing group key (FROST-Ed448) **and** by the ML-DSA-87
member keys of at least `t` members in the fold at its checkpoint. The first
key of a group, and a key from an emergency DKG, carry the recovery key's
signature in place of the outgoing key's (§6.8); the genesis DKG's first
rotation certificates carry the bootstrap members' ML-DSA-87 signatures
alone. The rotation certificate is logged as a `ca-ceremony` entry of kind
`rotate`. Peers fetch it once and cache it by digest: one large object per
group per rotation.

### 6.5 The node certificate

An X.509 v3 certificate. The subject public key is the node's composite key
(§3 step 5, §9). Extensions carry the network ID, the node ID, the issuance
checkpoint, the pool, the group and the rotation number. Its
signatureAlgorithm is a private identifier under the stack's arc. Its
signatureValue is a DER SEQUENCE of both halves, each required:

| Half | Content | Signed by |
|---|---|---|
| Classical | A FROST-Ed448 threshold signature over the TBS | The group's issuing key in force at issuance, from at least `t` members' shares |
| Post-quantum | The digest of the batch root, the leaf index and the Merkle inclusion proof of the TBS digest | The batch root, signed by the ML-DSA-87 member keys of at least `t` members |

- **Batches.** Every certificate the pool issues between two checkpoints is a
  leaf of one issuance batch. The batch closes at the checkpoint; admission
  already waits for a checkpoint. A member signs the batch root
  (a `ca-batch-root`, [signed-objects.md](signed-objects.md) §5) only after
  checking every request in the batch as §3 step 9 states; the checks are
  deterministic over logged and fetched objects, so honest members agree.
  The batch root carries the pool, the batch number, the checkpoint, the
  leaf count, the root and each member's count of FROST shares given in the
  batch. It is logged as a `ca-batch-root` entry.
- **Validity.** At most the governed verdict maximum age; renewed on each
  affirming verdict. A certificate stays valid under the rotation
  certificate in force at its issuance until its own expiry; a later
  rotation does not void it.
- **Size.** The certificate carries one FROST-Ed448 signature (114 bytes)
  and an inclusion proof that grows with the logarithm of the batch size. The
  ML-DSA-87 signatures (about 4.6 KB each) sit only in the rotation
  certificates and batch roots, so the CA adds about 4.6 KB × `t` per batch
  and per rotation, never per certificate: about 64 KB at the floor
  (`t` = 14) and about 620 KB at the cap (`t` = 134). Peers cache batch roots
  and rotation certificates by digest and, after first contact, present
  certificates by reference.
- **When a vetted threshold ML-DSA scheme exists**, it replaces the Merkle
  batch as the post-quantum half by `rule-change`.

### 6.6 Verification

A peer accepts a node certificate only if every step passes:

1. The FROST-Ed448 signature verifies over the TBS under the group public key
   that the named rotation certificate binds, and the issuance checkpoint
   falls in that key's issuing window.
2. The rotation certificate verifies: the outgoing key's signature (the
   recovery key's after an `emergency-dkg` or for a new group; none for a
   genesis rotation certificate), and ML-DSA-87 signatures from at least `t` distinct
   members whose member keys are in the fold at its checkpoint.
3. The inclusion proof leads from the TBS digest to the batch root the
   certificate names.
4. The batch root carries ML-DSA-87 signatures from at least `t` distinct
   members whose member keys are in the fold at the batch's checkpoint.
5. The certificate's `admission` entry, the batch root and the rotation
   certificate are under co-signed checkpoints, and no later
   `admission-suspended` or `admission-revoked` entry for it is known at the
   peer's latest checkpoint (revocation by checkpoint; its latency is in
   [architecture.md](architecture.md) §8c.3).
6. The certificate is within its validity, or within the renewal grace of
   §6.8.

A verified rotation certificate or batch root is cached by digest and not
verified again. Standard X.509 tools parse the certificate and can check the
classical half alone; nothing outside the network needs to verify it.

**Duplicate uniqueness.** Of two `admission` entries with one uniqueness
value, the first in log order counts, and the appender refuses the later one.

**Who must be compromised to forge a certificate:** at least `t` colluding
members, or a quantum attacker who also holds at least `t` members' ML-DSA-87
keys. No smaller group can forge one.

### 6.7 Ceremonies and transparency

- **Certificate transparency.** Every certificate is an `admission` entry;
  every batch root and every rotation certificate is logged. A certificate
  without both entries under a co-signed checkpoint is refused.
- **`ca-ceremony` entries**, each signed by the ML-DSA-87 member keys of at
  least `t` members unless stated. A pool replaced at recovery level 3
  (§6.8) is named by a standalone `emergency-pool` entry
  ([roles.md](roles.md) §8), not a `ca-ceremony` kind:

| Kind | Body | Signed by |
|---|---|---|
| `member-key` | Pool, member node, member-key digest, custody evidence digest, epoch | The drawn member; counts only if the fold's VRF draw names the node |
| `member-retire` | Pool, member, reason (term end, lapse, removal, lost key) | The member, or the rule that lapsed it |
| `dkg` | Pool, group or recovery key, rotation number, participants, complaints, transcript digest, group public key | At least `t` participants |
| `rotate` | The rotation certificate (§6.4) | As §6.4 |
| `refresh` | Pool, key, participants, new commitments digest | At least `t` holders |
| `reshare` | Pool, key, old and new membership, new commitments digest | At least `t` old holders |
| `emergency-dkg` | As `dkg`, with the trigger and recovery level (§6.8) | At least `t` members of the new membership |

- **Proven faults.** A member lapses by rule ([roles.md](roles.md) §8,
  §11), with a
  reputation penalty on its operator ([reputation.md](reputation.md) §6),
  for: a share or a batch-root
  signature on a request that fails the §3 step 9 checks; two different
  batch roots for one batch number or two rotation certificates for one
  group and rotation (equivocation); a proven DKG complaint against it; the
  governed count of missed or late duties. Each proof is a pair of logged or
  signed objects that anyone can check.
- **Monitoring.** Duty metrics per member (shares given, missed and late;
  batch roots signed and missed; DKG rounds completed) are read from the
  batch roots and ceremony entries. The alarms of [roles.md](roles.md) §11
  (correlated signing patterns, issuance spikes) and the admission-spike
  alarm per trust root, manufacturer and model
  ([trust-roots.md](trust-roots.md) §5a) read the same log.

### 6.8 Health, degraded mode and recovery

Pool health is the share of members that answered the governed heartbeat
within the failure-detection window.

| Health | Action |
|---|---|
| At least `t` + 10 % of `n` | Normal; a member that misses its governed duty count lapses and the next standby is promoted |
| Below `t` + 10 % of `n` | Standbys are promoted at once, then a reshare to the new membership |
| Below `t` | Emergency reshare from the reachable holders if at least `t` of them answer; otherwise an emergency DKG with the promoted standbys, within the recovery target of 1 hour |

Recovery levels:

| Level | Trigger | Action |
|---|---|---|
| 1. Outgoing key extension | A group's DKG fails before its rotation | The outgoing key keeps issuing, refreshed at each missed rotation, for at most the governed extension; the other groups carry the load; the DKG is retried at the next head start |
| 2. Emergency DKG | Health below `t`, or 3 consecutive failed DKGs of one group | Standbys promoted; an emergency DKG (timeout 5 minutes; on abort, restarted with 80 % of the reachable members); its rotation certificate carries the recovery key's signature and `t` member signatures of the new membership; logged as `emergency-dkg` |
| 3. Emergency pool change | The pool cannot regain `t` within the governed outage period, or more than 50 % of it is excluded for proven faults within 24 hours | The genesis key set signs an `emergency-pool` entry naming a new membership drawn by the VRF over the latest co-signed checkpoint from the eligible nodes; it chooses no member by name. The new pool runs a DKG and a new recovery key; a `pool-change-ratify` ballot ([voting.md](voting.md) §4) ratifies the change afterwards |
| 4. Partition | The pool's threshold is unreachable for 1 hour while more than a third of known nodes are unreachable ([architecture.md](architecture.md) §8b) | The minority side issues nothing; renewals ride on the grace rule; the pool resumes on the side holding `t` when the partition heals |

- **Degraded.** A pool is degraded at a checkpoint when none of its issuing
  groups has a `rotate` entry within the governed degraded mark (first value
  2 hours). Anyone reads this from the log. A degraded pool issues no new
  admission (`ca-degraded`).
- **Renewal grace.** While the node's pool is degraded, a peer accepts a node
  certificate past its expiry for at most the governed renewal grace (first
  value 72 hours after the pool became degraded) if the node holds a fresh
  affirming capability record ([claims.md](claims.md) §3) and no later
  `admission-suspended` or `admission-revoked` entry for it is known. New
  admissions never use the grace. So losing the pool's threshold stops
  admissions, not the network.

### 6.9 Requests across rotation

- Each pool keeps a pending queue of at most 10,000 requests, each at most 5
  minutes old. A request over either bound is refused with `ca-busy`, which
  carries a retry time.
- A request pending at a rotation moves to the new key; a signing session in
  progress finishes under the outgoing key within the overlap or is
  restarted under the new one.
- `enroll-01` is retried by the node with backoff on `ca-busy`; its evidence
  must still meet the freshness bound (§7).

### 6.10 Enrolment protocol

ACME `enroll-01` (§3 step 6), the platform's TCG-CSR-IDEVID ceremony with
credential activation, and its DICE variant. Its timeouts are those of
[architecture.md](architecture.md) §8e.1, and the clock-skew allowance on
its evidence freshness is the clock rule of
[architecture.md](architecture.md) §8c.1.

## 7. First values

Every value here is governed, changed only by `rule-change`, and part of the
`network-genesis` input.

| Parameter | First value |
|---|---|
| Continuous-attestation interval | 1 hour |
| Verdict maximum age (and admission-certificate validity) | 24 hours |
| Verifier-unreachable grace window | 6 hours |
| Evidence freshness bound | 5 minutes |
| Operator admissions per epoch | 20 nodes |
| Upgrade window after a measurement is retired | 30 days |
| CA pool size | `n = clamp(round(p × N), 20, 200)` per pool; p = 5 % below 10K nodes, 2 % to 100K, 1 % to 1M, 0.5 % to 10M, 0.1 % to 100M, 0.05 % to 1B, 0.01 % above **[confirm]** |
| Regional CA pools | From 100M admitted nodes, one per governed region |
| CA threshold | `t = ceil(2n/3)`, for FROST signing and batch roots |
| CA member eligibility | Operator score at least 0.9, 180 days admitted, 95 % uptime, a discrete TPM 2.0 or a confidential class **[confirm]** |
| CA standby set | 20 % of `n` |
| Issuing groups per pool | 4, two rotating on the hour and two on the half hour |
| Issuing-key rotation | 1 hour |
| DKG head start | 15 minutes before rotation (DKG takes about 10 minutes) |
| Signing overlap at rotation | 5 minutes |
| Recovery-key refresh | 30 days for members, 7 days for standbys; and on every reshare |
| Level 1 outgoing-key extension | At most 24 hours **[confirm]** |
| Emergency DKG timeout | 5 minutes; restart with 80 % of reachable members |
| CA recovery target | 1 hour from health below `t` |
| Outage period before an emergency pool change | 24 hours **[confirm]** |
| Degraded mark | No `rotate` entry for 2 hours |
| Renewal grace while degraded | 72 hours after the degraded mark **[confirm]** |
| Issuance batch | One per pool per checkpoint |
| Pending queue | 10,000 requests, 5 minutes maximum age |
| Share signing-rate cap per member | Set by the KMS policy **[confirm]** |
| Issuance latency | P50 150 ms; alarm at P99 above 2 s |
| FROST suite | FROST(Ed448, SHAKE256), RFC 9591 |
| CA member key | ML-DSA-87 |
| Node identity | ML-DSA-87 and ECDSA P-384 (TPM), both required |
| One-time enrolment key lifetime | 7 days |
| Migration score carry | 0.5 of the old node's node score **[confirm]** |
| Migration probation | 90 days **[confirm]** |
| Migration period | At most one migration per node identity per 180 days **[confirm]** |

## 8. Control planes

A node enrols with, and takes its config from, a control plane. Both
configurations run at once on one network, matching the modes of
[modes.md](modes.md):

| Configuration | Control plane | Who issues what |
|---|---|---|
| P2P mode ([modes.md](modes.md) §4) | The network: the tenant's cell, the gateways and the trusted service | The CA pool issues the admission certificate; the cell serves the device profile |
| Hybrid mode ([modes.md](modes.md) §3) | The operator's onsite platform, with its own CA and control plane, connected to the network at the same time | The onsite platform relays the node's `enroll-01` to the CA pool and serves its tenants' config; the CA pool alone issues network identity, from the node's own evidence |

- The onsite CA issues the operator's tenant and device certificates, from
  any pool the operator chooses (P-256, P-384, Ed25519, ML-DSA or a hybrid),
  in either configuration. The network admission profile (§9) is fixed.
- The onsite CA never issues a network identity. A certificate from an
  onsite CA is refused on every node-to-node ALPN.
- Network roles, seats and governed lists come from the log in both
  configurations, never from a control plane.

## 9. Key and signature profile

The network's own keys are post-quantum, and a classical half appears only
where hardware needs it, always paired.

| Use | Algorithm | Notes |
|---|---|---|
| Admission certificates | FROST(Ed448) threshold signature and an ML-DSA-87 batch quorum, both required | Classical half: FROST-Ed448 by `t` members' shares; post-quantum half: Merkle inclusion in a batch root signed by `t` ML-DSA-87 member keys (§6.5). A vetted threshold ML-DSA scheme replaces the batch by `rule-change` |
| CA pool member keys | ML-DSA-87, in the member's custody boundary | §6.2; sign batch roots, rotation certificates and `ca-ceremony` entries |
| Node identity | Composite: ML-DSA-87 (sealed to the TPM under the measured-boot PCR policy, or in confidential-VM memory) and ECDSA P-384 (generated in the TPM, certified by the IAK) | Both halves required; node ID = digest of both public keys. Once TPMs hold ML-DSA keys, the ML-DSA key moves into the TPM and P-384 is dropped by `rule-change` |
| Transport key exchange | ML-KEM-1024 and X25519, both required | [signed-objects.md](signed-objects.md) §7 |
| Transport authentication | TLS carries the admission certificate; the handshake is signed by the TPM P-384 key; the first message is an ML-DSA-87 signature over the exporter value and the network ID | A session without that first message is closed |
| Genesis document and `trust-root-emergency` actions | ML-DSA-87 and SLH-DSA, both required | SLH-DSA rests on hash functions alone, so the anchors hold if a lattice assumption fails |
| Operator tenant and device CAs | Any pool the operator chooses | §8; never a network identity |
