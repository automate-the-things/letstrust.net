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

A node is admitted on a hardware root of trust used once per network.

1. The node boots a release whose measurement is on the governed measurement
   list.
2. It builds an `admission-request` naming its operator, signed by an operator
   administrator, and enrols with the network CA by ACME `device-attest-01`
   (§6), presenting its evidence.
3. An admitted Verifier of another related group than the node's operator,
   assigned by the checkpoint ([claims.md](claims.md) §3), appraises the
   evidence against the governed lists (measurement, qualifying hardware,
   firmware floor) and against the network's trust-root set at the current
   checkpoint ([trust-roots.md](trust-roots.md)). Every certificate in the
   endorsement chain must chain to an active root of the purpose the
   evidence format names.
4. The hardware-root uniqueness value is checked against the log. A root
   already admitted on this network is refused. The value is a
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
5. The network CA issues the admission certificate (§6). The node's identity
   keys (classical, and post-quantum while certificates are classical) are
   generated inside its custody boundary and named in the evidence's report
   data. The admission certificate carries both public keys, the
   post-quantum key in an extension, and the network ID. The node ID is the
   digest of the classical key. A key change is a new admission request
   under the same uniqueness value.
6. The `admission` entry is appended with the uniqueness value, the operator,
   the trust root the chain ended at, and the attested attributes. The node is
   admitted only under the next co-signed checkpoint.

```mermaid
sequenceDiagram
  autonumber
  participant Op as Operator admin (FIDO2)
  participant N as Node (measured image)
  participant CA as Network CA (ACME device-attest-01)
  participant V as Verifier (another related group)
  participant L as Transparency log (co-signed)
  Op->>N: sign admission-request (operator, network ID)
  N->>CA: enrol with evidence
  CA->>V: appraise evidence
  V->>V: governed lists, trust-root set at checkpoint
  V->>L: uniqueness value already used?
  V-->>CA: affirming result
  CA-->>N: admission certificate
  CA->>L: admission entry (operator, root, attributes)
  L-->>N: admitted under the next co-signed checkpoint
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

## 4. Qualifying hardware

Which classes qualify is a governed list. A class is a value from the stack's
registry of evidence formats; a new platform is a new registered format with
its trust anchor (a trust-root purpose) and reference values, with no change
to admission.

| Role need | First list content |
|---|---|
| Admission (any node) | Trusted classes: a discrete or firmware TPM 2.0 with a vendor endorsement chain, DICE devices; confidential classes: SEV-SNP, TDX, Arm CCA; secure-world: Arm TrustZone; a virtual TPM only inside an appraised confidential VM |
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

- **Key.** The network CA is a threshold CA whose shares are held by the
  CA-issuer seats under the custody rule ([roles.md](roles.md) §4). Its key
  comes from a `threshold-ca` key generation among the genesis CA-issuer
  holders, recorded in the genesis document (row `network-genesis`).
  Issuance needs the governed quorum of CA-issuer seats.
- **Hybrid signature.** The classical half is a FROST threshold signature of
  the CA-issuer group key. The post-quantum half is ML-DSA signatures by at
  least the governed quorum of CA-issuer seat keys, carried in the
  certificate's extension. A verifier requires both halves and checks the
  ML-DSA signers against the seat list at the certificate's checkpoint.
- **Certificate profile.** An admission certificate carries the network ID,
  the node ID and the node's two public keys (§3 step 5). It is valid for at
  most the governed verdict maximum age and is renewed on each affirming
  verdict.
- **Revocation by checkpoint.** A peer accepts a certificate only if its
  `admission` entry is under a co-signed checkpoint and no later
  `admission-suspended` or `admission-revoked` entry for it is known at the
  peer's latest checkpoint.
- **Duplicate uniqueness.** Of two `admission` entries with one uniqueness
  value, the first in log order counts, and the appender refuses the later
  one.
- **Ceremonies.** Each distributed key generation, share refresh and
  resharing is logged as a `ca-ceremony` entry (kind `dkg`, `refresh` or
  `reshare`; participants; group key digest). Refresh, and resharing when a
  CA-issuer seat changes, are row `network-ca`.
- **Enrolment protocol.** ACME `device-attest-01` is adopted at a pinned
  revision **[confirm]**.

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
| CA issuance quorum | A majority of CA-issuer seats (3 of 5) |
