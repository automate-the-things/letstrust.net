# letstrust.net — Platform SDK contract

> **Status: NORMATIVE** · Scope: every call this repository makes into the stack
> Conflicts with this document are defects. Fix them here first.
> The network imports the stack only through the go-trusted-platform SDK's named re-export set. Each capability below is generic: worded for every deployment in its owning project, never for this network. **Exists**: the platform SDK carries it today. **Partly**: the SDK carries part of it. **Below**: the owning project has it (shipped, in progress or drafted) and the platform SDK does not re-export it yet. **Missing**: no row exists anywhere; the generic row named in the last column is to be added.

---

| # | Capability | Network uses it for | Owner | State | Row to add or amend |
|---|---|---|---|---|---|
| 1 | Key generation, sign and verify with any go-xkms suite, hybrid included | Account, node, role keys | go-xkms | Partly (`kms` exists; post-quantum and hybrid suites below) | gtp `sdk-signed-envelopes` |
| 2 | COSE_Sign1 and COSE_Sign create and verify | Every network object | go-xkms | Below (drafted) | gtp `sdk-signed-envelopes` |
| 3 | CA issuance; ACME `device-attest-01` | Admission | go-xkms | Partly (`ca` exists; ACME below) | gtp `sdk-attestation-appraisal` |
| 4 | Threshold CA: issuance by a quorum of CA-issuer shares, refresh, resharing | The network CA held by CA-issuer seats | go-xkms over go-frost | Missing | go-xkms `threshold-ca`; go-frost `dkg`, `resharing` |
| 5 | Verifier appraisal; attestation results with per-claim class; verifier registry | Admission, capability records, consumers' appraisals | go-xkms | Below | gtp `sdk-attestation-appraisal` |
| 6 | Evidence formats: TPM, DICE, SEV-SNP, TDX | Trusted and confidential classes | go-xkms | Below (TPM, DICE shipped; SEV-SNP, TDX drafted) | — |
| 7 | Evidence format: Arm CCA realm token | Confidential class `cca` | go-xkms | Missing | go-xkms `cca-evidence` |
| 8 | Evidence format: confidential GPU attestation bound to the VM report | `gpu-confidential` | go-xkms | Missing | go-xkms `gpu-evidence` |
| 9 | GPU assignment to a confidential VM and GPU inventory in the launch register | GPU offers | go-trusted-platform | Missing | gtp `gpu-assignment` |
| 10 | Trust-root store verbs; list sync from a signed list | Trust-root propagation | go-xkms | Below (store in progress); sync missing | gtp `sdk-trust-roots`; go-xkms `trust-root-list-sync` |
| 11 | Transparency log: append `external`, tree head, inclusion and consistency proofs | Every logged effect | go-xkms over go-qrdb | Below | gtp `sdk-transparency-log` |
| 12 | Checkpoint co-signing | Co-signed checkpoints | go-qrdb | Missing | go-qrdb `log-cosigning` |
| 13 | Verifiable-log database per tenant | Usage-record chains | go-qrdb | Below (shipped) | gtp `sdk-verifiable-log` |
| 14 | Manifest, claim registry, disclosure, filter and policy evaluator | Posture search, profiles, call policies | go-xkms; served by the platform | Below (drafted) | gtp `sdk-manifest-policy` |
| 15 | Attested key release with a manifest policy | Every key released to a provider or peer | go-xkms | Below (drafted) | gtp `sdk-key-release` |
| 16 | Placement with node labels, spread and anti-affinity keys; serving-set placement | Hosting roles, storage placement, cells | go-quicbaas, go-qrdb | Below (drafted, planned) | gtp `sdk-placement` |
| 17 | Unit primitive: signed policy, measured launch record, standby (prepared) units | Trusted services, service replication | go-quicbaas | Below (drafted) | — |
| 18 | Plugin host: the network agent as a system-tenant plugin unit with its own listeners and stores; catalogue, conformance, revocation, metering | The agent; marketplace; usage dimensions | go-quicbaas, go-trusted-platform | Below (planned) | gtp `plugin-host-for-agent` |
| 19 | Object storage, including writes to a reserved namespace on a chosen node | Storage offers, capacity challenge blocks | go-objstore through go-quicbaas | Exists (`objectstorage`) | — |
| 20 | Object replication between providers with change detection | Peering data replication | go-objstore | Below (shipped) | gtp `sdk-replication` |
| 21 | Block volumes with replicated provider (promote, demote, state) | Block offers, peering | go-blockstore | Below (shipped) | gtp `sdk-replication` |
| 22 | Asynchronous replica of a tenant's databases in another cluster (continuous change shipping, bounded lag, promote) | Peering of databases and cells across regions | go-qrdb | Missing (snapshot backup and restore shipped) | go-qrdb `async-replica` |
| 23 | Fencing epochs on every write path and on unit start after a promotion | Failover without split brain | go-quicbaas (with go-qrdb, go-objstore, go-blockstore honouring the epoch) | Missing | go-quicbaas `failover-fencing` |
| 24 | Tenant isolation on the `raft` rung with the tenant's own log key; ephemeral replica join from attestation; tenant export and import | P2P cells | go-qrdb | Below (isolation in progress, export and import partly by backup and restore); replica join missing | go-qrdb `ephemeral-replica-join`, `tenant-export-import` |
| 25 | Per-tenant traffic metering at the gateway and node | `network.bandwidth` and `network.ingress` usage records | go-trusted-platform | Missing | gtp `tenant-traffic-metering` |
| 26 | WebAuthn assertion verification over a caller-held challenge | Votes, pledges, agreements | go-xkms | Below (shipped) | gtp `sdk-webauthn-assertion` |
| 27 | IAM: accounts, tenants, administrators, FIDO2, recovery shares | Accounts | go-qrdb, go-xkms | Exists (`iam`, `tenant`, `account`, `fido2`) | — |
| 28 | Key-value and document storage in the system tenant | The agent's state | go-qrdb | Exists (`kv`, `db`) | — |
| 29 | Pre-authentication rate limits on a plugin's listener | First contact | go-qrdb, exposed by the platform | Below | gtp `plugin-listener-rate-limit` |
| 30 | Hybrid post-quantum QUIC listener and dialer, Retry and 0-RTT controls | Every network protocol | go-quicraft, exposed by the platform | Below (key exchange shipped) | gtp `sdk-quic-transport` |
| 31 | Anycast origination with health, verdict and permit; hysteresis; floor | Ingress | go-trusted-platform | Missing | gtp `anycast-origination` |
| 32 | Manifest endpoint and manifest service | Probes, listings, posture search | go-trusted-platform | Below (drafted) | — |
| 33 | Cloud placement facts as `endorsed` claims | Cloud nodes' capability records | go-trusted-platform, go-xkms | Below (drafted) | — |
| 34 | OpenTofu provider for platform nodes | Provider onboarding | terraform-provider-trustedplatform | Below (drafted) | — |
| 35 | Dispersal engine: AONT and erasure coding, per-block encryption through a key interface, decoys, per-group fragment limits, manifest, repair by copy | Secure storage | go-objstore | Missing | go-objstore `dispersal` |
| 36 | Lifecycle and retention on dispersed objects, minimum-retention lock | Secure storage | go-objstore | Partly below (lifecycle shipped; lock and dispersed objects missing) | go-objstore `dispersal-retention` |
| 37 | Retrievability proofs by sub-chunk Merkle roots | Secure-storage proofs | go-objstore | Missing | go-objstore `retrievability-proofs` |
| 38 | Dispersal key provider: manifest key in hardware, wrapping, crypto-shredding | Secure storage | go-xkms | Missing | go-xkms `dispersal-key-provider` |
| 39 | Anonymous tokens: blind issuance and unlinkable redemption | Secure-storage capabilities | go-xkms | Missing | go-xkms `anonymous-tokens` |
| 40 | Dispersed store as a storage-API backend; tenant secure storage service; SDK re-export | Secure storage | go-qrdb, go-quicbaas, go-trusted-platform | Missing | go-qrdb `dispersed-storage-backend`, go-quicbaas `secure-storage-service`, gtp `sdk-secure-storage` |

Totals of 40: 3 exist, 3 partly (one of them partly below), 20 below (two with a missing part), 14 missing.

## Rules

- A missing capability is a row in its owning project, worded for every
  deployment, and a re-export row in the platform SDK. The network's row is
  built against the seam in the meantime with a conformance test, and ships
  when the lower row ships; no parallel implementation is written here.
- The network never imports a go-quicbaas, go-xkms, go-qrdb or lower package
  directly; an architecture test in this repository fails on such an import.
- Every SDK call the network makes is listed in this table; a call not in it
  is a review finding.
