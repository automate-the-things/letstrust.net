# letstrust.net — Accounts, operators and nodes

> **Status: NORMATIVE** · Scope: rows `network-admission`, `trust-root-effects`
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
   signature.
3. The account receives a hybrid signing key in the stack's KMS, bound to the
   account, used to countersign what its administrators sign
   ([signed-objects.md](signed-objects.md) §2).
4. Account kinds are attributes, not separate accounts: an account may be a
   consumer, an operator, a developer and a maintainer at once.

| Failure | Result |
|---|---|
| The authenticator is not a hardware authenticator, or registration fails | No account |
| Account-creation limit for the client address, prefix or authenticator reached | Refused before any work ([ddos-protection.md](ddos-protection.md) §5.2) |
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
  the accepted terms version is logged with the first admission.
- Operator identity for reputation and votes is the account. Accounts linked
  by a shared administrator authenticator, a shared recovery share holder or a
  declared affiliation are one **related group** **[new]**
  ([reputation.md](reputation.md) §6, [voting.md](voting.md) §3).

## 3. Nodes

A node is admitted on a hardware root of trust used once per network.

1. The node boots a release whose measurement is on the governed measurement
   list.
2. It builds an `admission-request` naming its operator, signed by an operator
   administrator, and enrols with the network CA by ACME `device-attest-01`,
   presenting its evidence.
3. The Verifier appraises the evidence against the governed lists
   (measurement, qualifying hardware, firmware floor) and against the
   network's trust-root set at the current checkpoint
   ([trust-roots.md](trust-roots.md)). Every certificate in the endorsement
   chain must chain to an active root of the purpose the evidence format
   names.
4. The hardware-root uniqueness value (a network-scoped digest of the
   endorsement public key) is checked against the log. A root already admitted
   on this network is refused.
5. The network CA issues the admission certificate. The node's ID is the
   digest of its public key.
6. The `admission` entry is appended with the uniqueness value, the operator,
   the trust root the chain ended at, and the attested attributes. The node is
   admitted only under the next co-signed checkpoint.

```mermaid
sequenceDiagram
  autonumber
  participant Op as Operator admin (FIDO2)
  participant N as Node (measured image)
  participant CA as Network CA (ACME device-attest-01)
  participant V as Verifier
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
| Suspended | A continuous-attestation verdict fails or passes its governed maximum age; the trust root its chain ended at is quarantined or removed ([trust-roots.md](trust-roots.md) §6); its operator is delisted | A fresh passing verdict whose chain ends at an active root, and no delisting in force |
| Revoked | Operator withdrawal; a removal ballot outcome; a measurement retired with no upgrade within the window | Never; the hardware root stays used |

A suspended node keeps its records but holds no role, is not returned by
search and is given no new unit. A node whose verdict cannot be refreshed
because the Verifier is unreachable is not suspended until the governed grace
window passes.

| Refusal | Typed error |
|---|---|
| Measurement not on the governed list | `measurement-not-admitted` |
| Hardware class not on the qualifying list | `hardware-not-qualifying` |
| Endorsement chain does not end at an active trust root of the right purpose | `trust-root-not-active` |
| Hardware root already admitted | `hardware-root-used` |
| Request not signed by an administrator of the named operator | `operator-signature-invalid` |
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

A cloud instance whose launch register is the provider's vTPM is admitted with
its upper layers as class `endorsed` and never satisfies a predicate or role
rule that asks for `measured`.

## 5. Continuous attestation

A node's verdict is refreshed for as long as it is admitted, at the governed
interval, and each affirming appraisal yields a new capability record
([claims.md](claims.md) §3). A failed verdict suspends the node at once and
voids its capability record; the platform's admit-on-fresh-verdict pattern is
the mechanism.
