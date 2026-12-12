# letstrust.net — Accounts, operators and nodes

> **Status: NORMATIVE** · Scope: rows `network-admission`, `network-ca`, `trust-root-effects`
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
   consumer, an operator, a developer and a maintainer at once.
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
9. **Issuance.** Each CA-issuer seat checks the request on its own and signs
   the certificate only if every check passes (§6): the operator
   administrator's signature, bound in the fold; the affirming result of the
   assigned Verifier; the uniqueness value unused; both identity keys bound in
   the evidence. `enroll-01` returns the admission certificate, which is the
   node's network LDevID. A key change is a new admission request under the
   same uniqueness value.
10. **Admission.** The `admission` entry is appended with the uniqueness
    value, the operator, the trust root the chain ended at, and the attested
    attributes. The node is admitted only under the next co-signed
    checkpoint.
11. **Config.** The node fetches its device profile from the control plane
    over mTLS with its admission certificate, and its roles, seats and
    governed lists from the log.

```mermaid
sequenceDiagram
  autonumber
  participant Op as Operator admin (FIDO2)
  participant CP as Control plane
  participant N as Node (measured image)
  participant CA as CA-issuer seats (enroll-01)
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
  CA->>CA: each seat checks and signs (quorum)
  CA-->>N: admission certificate
  CA->>L: admission entry (operator, root, attributes)
  L-->>N: admitted under the next co-signed checkpoint
  N->>CP: fetch device profile over mTLS
  V-->>N: capability record (every appraisal)
```

| State | Enters when | Leaves when |
|---|---|---|
| Requested | The request is received | Admitted, or refused with a typed error |
| Admitted | The entry is under a co-signed checkpoint | Suspended or revoked |
| Suspended | A continuous-attestation verdict fails or passes its governed maximum age; the trust root its chain ended at is quarantined or removed ([trust-roots.md](trust-roots.md) §6); its operator is delisted | A fresh passing verdict whose chain ends at an active root, and no delisting in force; the exit is logged as `admission-reinstated` |
| Revoked | Operator withdrawal; a removal ballot outcome; a measurement retired with no upgrade within the window | Never; the hardware root stays used |

A suspended node keeps its records but holds no rule role, its seats are
suspended ([roles.md](roles.md) §1), it is not returned by search and it is
given no new unit. A node whose verdict cannot be refreshed because the
Verifier is unreachable is not suspended until the governed grace window
passes.

| Refusal | Typed error |
|---|---|
| Measurement not on the governed list | `measurement-not-admitted` |
| Hardware class not on the qualifying list | `hardware-not-qualifying` |
| Firmware below the governed floor | `firmware-below-floor` |
| Endorsement chain does not end at an active trust root of the right purpose | `trust-root-not-active` |
| The appraising Verifier's trust-root store is older than the staleness bound ([trust-roots.md](trust-roots.md) §7) | `trust-roots-stale` |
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
| Role keys (log node, co-signer, CA issuer, council) | The custody rule ([roles.md](roles.md) §4) |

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

No CA private key exists anywhere. The network CA is the set of CA-issuer
seats, and a certificate is valid when enough of them have signed it.

- **Seat keys.** Each CA-issuer seat holds its own ML-DSA-87 key in its own
  custody boundary under the custody rule ([roles.md](roles.md) §4). The
  genesis document names the genesis seat keys and the issuance quorum (row
  `network-genesis`); later seat keys come from `seat` outcomes.
- **Issuance.** Each seat checks the request on its own (§3 step 9) and signs
  the certificate's TBS with its seat key. A certificate needs signatures from
  at least the governed quorum of distinct seats.
- **Certificate profile.** An X.509 v3 certificate. Its signatureAlgorithm is
  a private identifier under the stack's arc. Its signatureValue is a DER
  SEQUENCE of (seat key ID, ML-DSA-87 signature) entries from distinct seats,
  at least the quorum. The subject public key is the node's composite key
  (§3 step 5, §9). Extensions carry the network ID, the node ID and the
  issuance checkpoint. It is valid for at most the governed verdict maximum
  age and is renewed on each affirming verdict.
- **Verification.** The network's verifier checks each signer against the
  CA-issuer seat list in the fold at the issuance checkpoint, and requires the
  quorum. Standard X.509 tools parse the certificate but cannot verify it;
  nothing outside the network needs to.
- **Size.** An ML-DSA-87 signature is about 4.6 KB, so a 3-of-5 certificate
  carries about 14 KB of signatures. Peers cache certificates by digest and,
  after first contact, present them by reference.
- **Revocation by checkpoint.** A peer accepts a certificate only if its
  `admission` entry is under a co-signed checkpoint and no later
  `admission-suspended` or `admission-revoked` entry for it is known at the
  peer's latest checkpoint.
- **Duplicate uniqueness.** Of two `admission` entries with one uniqueness
  value, the first in log order counts, and the appender refuses the later
  one.
- **Seat-key ceremonies.** Each seat-key event is logged as a `ca-ceremony`
  entry (kind `seat-key`, `seat-rotate` or `seat-retire`; the seat; the key
  digest). A new holder registers a new key; a rotated or retired key signs
  nothing after the checkpoint that carries the entry. There is no shared key
  to refresh or reshare. Seat-key lifecycle is row `network-ca`.
- **Enrolment protocol.** ACME `enroll-01` (§3 step 6), the platform's
  TCG-CSR-IDEVID ceremony with credential activation, and its DICE variant.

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
| CA-issuer seats | 5 |
| CA issuance quorum | A majority of CA-issuer seats (3 of 5) |
| CA-issuer seat key | ML-DSA-87 |
| Node identity | ML-DSA-87 and ECDSA P-384 (TPM), both required |
| One-time enrolment key lifetime | 7 days |

## 8. Control planes

A node enrols with, and takes its config from, a control plane. Both
configurations run at once on one network, matching the modes of
[modes.md](modes.md):

| Configuration | Control plane | Who issues what |
|---|---|---|
| P2P mode ([modes.md](modes.md) §4) | The network: the tenant's cell, the gateways and the trusted service | The CA-issuer seats issue the admission certificate; the cell serves the device profile |
| Hybrid mode ([modes.md](modes.md) §3) | The operator's onsite platform, with its own CA and control plane, connected to the network at the same time | The onsite platform relays the node's `enroll-01` to the CA-issuer seats and serves its tenants' config; the CA-issuer seats alone issue network identity, from the node's own evidence |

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
| CA-issuer seat keys and admission certificates | ML-DSA-87, a quorum of distinct seats | §6 |
| Node identity | Composite: ML-DSA-87 (sealed to the TPM under the measured-boot PCR policy, or in confidential-VM memory) and ECDSA P-384 (generated in the TPM, certified by the IAK) | Both halves required; node ID = digest of both public keys. Once TPMs hold ML-DSA keys, the ML-DSA key moves into the TPM and P-384 is dropped by `rule-change` |
| Transport key exchange | ML-KEM-1024 and X25519, both required | [signed-objects.md](signed-objects.md) §7 |
| Transport authentication | TLS carries the admission certificate; the handshake is signed by the TPM P-384 key; the first message is an ML-DSA-87 signature over the exporter value and the network ID | A session without that first message is closed |
| Genesis document and `trust-root-emergency` actions | ML-DSA-87 and SLH-DSA, both required | SLH-DSA rests on hash functions alone, so the anchors hold if a lattice assumption fails |
| Operator tenant and device CAs | Any pool the operator chooses | §8; never a network identity |
