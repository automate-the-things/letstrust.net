# letstrust.net — Platform SDK contract

> **Status: NORMATIVE** · Scope: every call this repository makes into the stack
> Conflicts with this document are defects. Fix them here first.
> The network imports the stack only through the go-trusted-platform SDK's named re-export set. Each capability below is generic: worded for every deployment in its owning project, never for this network. **Exists**: the platform SDK carries it today. **Partly**: the SDK carries part of it. **Below**: the owning project has it (shipped, in progress or drafted) and the platform SDK does not re-export it yet. **Missing**: no row exists anywhere; the generic row named in the last column is to be added.

---

| # | Capability | Network uses it for | Owner | State | Row to add or amend |
|---|---|---|---|---|---|
| 1 | Key generation, sign and verify with any go-xkms suite, hybrid included | Account, node, role keys | go-xkms | Partly (`kms` exists; post-quantum and hybrid suites below) | gtp `sdk-signed-envelopes` (key generation in every suite, hybrid included, and COSE_Sign1 and COSE_Sign create and verify) |
| 2 | COSE_Sign1 and COSE_Sign create and verify | Every network object | go-xkms | Below (drafted) | gtp `sdk-signed-envelopes` |
| 3 | CA issuance (the network CA through row 4's threshold CA); ACME `enroll-01` (TCG-CSR-IDEVID with credential activation) | Admission | go-xkms, go-trusted-platform | Partly (`ca` and the platform's TPM `enroll-01` exist; the network's evidence variants below, row 48) | gtp `sdk-enroll-01` |
| 4 | Threshold CA: a FROST(Ed448, SHAKE256) group key per issuing group from a dealerless DKG (RFC 9591), with refresh and reshare keeping the public key and shares sealed to the TPM in the KMS; an X.509 certificate whose signatureValue is a DER SEQUENCE of a FROST-Ed448 signature and a Merkle inclusion proof into a batch root signed by at least a quorum of ML-DSA-87 keys, verified against a caller-given member list | The network CA held by the CA pool, no CA private key in one place | go-xkms | Missing | go-xkms `frost-threshold-ca`, `ca-merkle-batch`; gtp `sdk-threshold-ca` |
| 5 | Verifier appraisal; attestation results with per-claim class; verifier registry; the endorsement revocation-list check (vendor revocation lists for the EK, DeviceID and intermediates, fetched on a governed interval) | Admission, capability records, consumers' appraisals, trust-root effects | go-xkms | Below (revocation-list check to be checked) | gtp `sdk-attestation-appraisal` |
| 6 | Evidence formats: TPM, DICE, SEV-SNP, TDX | Trusted and confidential classes | go-xkms | Below (TPM, DICE shipped; SEV-SNP, TDX drafted) | gtp `sdk-attestation-appraisal` |
| 7 | Evidence format: Arm CCA realm token | Confidential class `cca` | go-xkms | Missing | go-xkms `cca-evidence` |
| 8 | Evidence format: confidential GPU attestation bound to the VM report | `gpu-confidential` | go-xkms | Missing | go-xkms `gpu-evidence` |
| 9 | GPU assignment to a confidential VM and GPU inventory in the launch register | GPU offers | go-trusted-platform | Missing | gtp `gpu-assignment` |
| 10 | Trust-root store verbs; list sync from a signed list | Trust-root propagation | go-xkms | Below (store in progress); sync missing | gtp `sdk-trust-roots`; go-xkms `trust-root-list-sync` |
| 11 | Transparency log: append `external`, tree head, inclusion and consistency proofs; batch entries whose leaves carry their own inclusion proofs; one log's checkpoints anchored in another log; archive of old leaves with a co-signed fold digest | Every logged effect; log scaling | go-xkms over go-qrdb | Below (batch entries, anchoring and archive missing) | gtp `sdk-transparency-log`; go-qrdb `log-batch-entries`, `log-regional-anchor`, `log-archive` |
| 12 | Checkpoint co-signing against a co-signer set read from a caller-given list per checkpoint, the set changing between checkpoints | Co-signed checkpoints; co-signers drawn per epoch | go-qrdb | Missing | go-qrdb `log-cosigning` |
| 13 | Verifiable-log database per tenant | Usage-record chains | go-qrdb | Below (shipped) | gtp `sdk-verifiable-log` |
| 14 | Manifest, claim registry, disclosure, filter and policy evaluator, including a predicate over a counterparty's disclosed claims with a cost bound | Posture search, profiles, call policies, client eligibility | go-xkms; served by the platform | Below (drafted; counterparty evaluation missing) | gtp `sdk-manifest-policy` |
| 15 | Attested key release with a manifest policy | Every key released to a provider or peer | go-xkms | Below (drafted) | gtp `sdk-key-release` |
| 16 | Placement with node labels, spread and anti-affinity keys, a per-key spread maximum (region, ASN); serving-set placement | Hosting roles, storage placement, cells, region and ASN spread | go-quicbaas, go-qrdb | Below (drafted, planned; spread maximum missing) | gtp `sdk-placement` |
| 17 | Unit primitive: signed policy, measured launch record, standby (prepared) units | Trusted services, service replication, compute capacity proofs | go-quicbaas | Below (drafted) | gtp `sdk-units` |
| 18 | Plugin host: the network agent as a system-tenant plugin unit with its own listeners and stores; catalogue, conformance, revocation, metering | The agent; marketplace; usage dimensions | go-quicbaas, go-trusted-platform | Below (planned) | gtp `plugin-host-for-agent`, `sdk-plugin-catalog` |
| 19 | Object storage, including writes to a reserved namespace on a chosen node | Storage offers, capacity challenge blocks | go-objstore through go-quicbaas | Exists (`objectstorage`) | — |
| 20 | Object replication between providers with change detection | Peering data replication | go-objstore | Below (shipped) | gtp `sdk-replication` |
| 21 | Block volumes with replicated provider (promote, demote, state) | Block offers, peering | go-blockstore | Below (shipped) | gtp `sdk-replication` |
| 22 | Asynchronous replica of a tenant's databases in another cluster (continuous change shipping, bounded lag, promote) | Peering of databases and cells across regions | go-qrdb | Missing (snapshot backup and restore shipped) | go-qrdb `async-replica`; gtp `sdk-replication` (extended with async replica, promote and fencing epochs) |
| 23 | Fencing epochs on every write path and on unit start after a promotion | Failover without split brain | go-quicbaas (with go-qrdb, go-objstore, go-blockstore honouring the epoch) | Missing | go-quicbaas `failover-fencing`; gtp `sdk-replication` |
| 24 | Tenant isolation on the `raft` rung with the tenant's own log key; ephemeral replica join from attestation; tenant export and import | P2P cells | go-qrdb | Below (isolation in progress, export and import partly by backup and restore); replica join missing | go-qrdb `ephemeral-replica-join`, `tenant-export-import`; gtp `sdk-tenant-cells` |
| 25 | Per-tenant traffic metering at the gateway and node | `network.bandwidth` and `network.ingress` usage records | go-trusted-platform | Missing | gtp `tenant-traffic-metering` |
| 26 | WebAuthn assertion verification over a caller-held challenge | Votes, pledges, agreements | go-xkms | Below (shipped) | gtp `sdk-webauthn-assertion` |
| 27 | IAM: accounts, tenants, administrators, FIDO2, recovery shares | Accounts | go-qrdb, go-xkms | Exists (`iam`, `tenant`, `account`, `fido2`) | — |
| 28 | Key-value and document storage in the system tenant | The agent's state | go-qrdb | Exists (`kv`, `db`) | — |
| 29 | Pre-authentication rate limits on a plugin's listener, and a runtime verb that tightens a source or prefix limit until an expiry and changes the Retry threshold without restart; an adaptive Argon2id client puzzle on any listener path with its level by load and score; a per-source score hook that shapes the limit; handshake and idle timeouts; a nonce cache that never evicts a live nonce | First contact, attack signals, per-source scores, replay window | go-qrdb, exposed by the platform | Below (puzzle, score hook, timeouts and nonce cache missing) | gtp `sdk-quic-transport` (`plugin-listener-rate-limit` merged into it), `sdk-client-puzzle`, `sdk-source-score` |
| 30 | Hybrid post-quantum QUIC listener and dialer, Retry and 0-RTT controls, configurable timeouts per call kind | Every network protocol; the timeouts table | go-quicraft, exposed by the platform | Below (key exchange shipped; per-call timeouts missing) | gtp `sdk-quic-transport` |
| 31 | Anycast origination with health, verdict and permit; hysteresis; floor | Ingress | go-trusted-platform | Below (shipped in the platform) | gtp `anycast-origination` |
| 32 | Manifest endpoint and manifest service; a terms document served by digest; a registered health operation for probes | Probes, listings, posture search, terms in force, service-level probes | go-trusted-platform | Below (drafted; terms by digest and health operation missing) | gtp `sdk-manifest-endpoint` |
| 33 | Cloud placement facts as `endorsed` claims | Cloud nodes' capability records | go-trusted-platform, go-xkms | Below (drafted) | gtp `sdk-attestation-appraisal` |
| 34 | OpenTofu provider for platform nodes | Provider onboarding | terraform-provider-trustedplatform | Below (drafted) | — (not an SDK call; consumed by operators) |
| 35 | Dispersal engine: AONT and erasure coding, per-block encryption through a key interface, decoys, per-group fragment limits, manifest, repair by copy; per-object parameter sets (named and caller-given profiles), re-encoding to a new `k` and `n`, and moving a fragment under a new block key and identifier | Secure storage, storage profiles, fragment rotation | go-objstore | Missing | go-objstore `dispersal`; gtp `sdk-secure-storage` |
| 36 | Lifecycle and retention terms on dispersed objects, exposed per block to the caller; a minimum-retention lock refusing early delete at the backend | Secure storage | go-objstore | Partly below (lifecycle shipped; lock and dispersed objects missing) | go-objstore `dispersal-retention` |
| 37 | Retrievability proofs by sub-chunk Merkle roots | Secure-storage proofs | go-objstore | Missing | go-objstore `retrievability-proofs`; gtp `sdk-secure-storage` |
| 38 | Dispersal key provider: manifest key in hardware, wrapping, crypto-shredding | Secure storage | go-xkms | Missing | go-xkms `dispersal-key-provider`; gtp `sdk-secure-storage` |
| 39 | Anonymous tokens: blind issuance and unlinkable redemption, with threshold blind issuance by `t` of `n` issuers | Secure-storage capabilities from the token issuer pool | go-xkms | Missing | go-xkms `anonymous-tokens`; gtp `sdk-anonymous-tokens` |
| 40 | Dispersed store as a storage-API backend; tenant secure storage service; SDK re-export | Secure storage | go-qrdb, go-quicbaas, go-trusted-platform | Missing | go-qrdb `dispersed-storage-backend`, go-quicbaas `secure-storage-service`, gtp `sdk-secure-storage` (the secure storage service, the dispersal engine with a caller-chosen backend set and per-block store and fetch callbacks, the manifest format, retrievability-proof verification and the dispersal key provider) |
| 41 | Service registry read and the publication mark on a record | Published records | go-trusted-platform | Missing (to be checked) | gtp `sdk-service-registry` |
| 42 | Per-tenant, per-unit resource counters (vCPU-hours, GiB-hours, GPU-hours, storage byte-months, I/O) | Compute, GPU and storage usage records | go-trusted-platform | Missing | gtp `tenant-resource-metering` |
| 43 | Measured erasure routine signing an erasure claim | Lease expiry and deletion, peering termination | go-trusted-platform | Missing | gtp `measured-erasure-claim` |
| 44 | Revocation of released keys by scope | Peering termination | go-xkms | Missing | gtp `sdk-key-release` (amended: after revocation a release for the scope is refused) |
| 45 | Threshold secret sharing of a caller-held key (split m-of-n, recover) | Manifest backup among peers | go-xkms | Below (to be checked against the account recovery shares) | gtp `sdk-secret-sharing` |
| 46 | Encrypted node tunnels joining nodes of different deployments to one tenant network | Cross-provider placement | go-trusted-platform | Missing | gtp `sdk-node-tunnels` |
| 47 | Gateway routes and addresses for another deployment's tenant | Network offering, tunnelled node addresses | go-trusted-platform | Missing | gtp `sdk-gateway-routes` |
| 48 | `enroll-01` evidence variants: a vTPM EK endorsed by the SEV-SNP, TDX or CCA report that binds it; the DICE variant (alias key, signed challenge) | Admission of confidential-VM and DICE nodes | go-xkms | Missing | go-xkms `enroll-01-evidence`; gtp `sdk-enroll-01` |
| 49 | Composite TPM identity: an ML-DSA-87 key sealed under a PCR policy with an ECDSA P-384 key generated in the TPM and certified by the IAK, used as one key | Node identity | go-xkms | Missing | go-xkms `tpm-composite-identity`; gtp `sdk-enroll-01` |
| 50 | SLH-DSA signatures, sign and verify, as a suite | Genesis document and `trust-root-emergency` actions | go-xkms | Missing | go-xkms `slh-dsa-suite`; gtp `sdk-signed-envelopes` |
| 51 | Background scrub of stored objects against stored digests and Merkle roots, with a corruption callback | Provider scrubs, `block-corrupt` notices | go-objstore | Missing | go-objstore `scrub` |
| 52 | ECVRF prove and verify (RFC 9381, ECVRF-EDWARDS25519-SHA512-TAI), keys under any go-xkms custody | Pool tickets, sequencer committee draws, dispute panel draws | go-xkms | Missing | go-xkms `ecvrf`; gtp `sdk-vrf` |
| 53 | Transparency log with a rotating sequencer set: a Raft group whose voting members are replaced by a signed membership list at a term boundary, non-voting full replicas that verify, leader transfer on latency, restart of a new group from the last co-signed checkpoint | The log sequencer committee | go-qrdb | Missing | go-qrdb `log-sequencer-rotation`; gtp `sdk-transparency-log` (amended) |
| 54 | Time sync over NTS (RFC 8915) from several sources, with offset reporting and a callback when a bound is crossed | The clock rule | go-trusted-platform | Missing | gtp `sdk-time-sync` |
| 55 | QUIC hole punching, relayed connections with end-to-end encryption, and connection migration | Nodes behind NAT, relays | go-quicraft, exposed by the platform | Missing | gtp `sdk-quic-relay` |
| 56 | Broadcast (gossip) with fan-out, hop limit and de-duplication by digest | Checkpoints, quarantines, revocations, `withdrawal-notice` | go-trusted-platform | Missing | gtp `sdk-broadcast` |
| 57 | A typed error envelope (code, class, retry-after, checkpoint) on every platform RPC, with a caller-registered code table | Typed errors | go-trusted-platform | Missing | gtp `sdk-typed-errors` |
| 58 | Authoritative DNS server on a plugin listener, serving a zone from a caller-supplied record source, with online DNSSEC signing and response-size limits per unvalidated source | Gateway DNS, node names, custom domains | go-quicbaas (`dns`; the listener from `plugin-ingress`) | Below | gtp `authoritative-dns` (a re-export, no second server or signer) |
| 59 | FROST(Ed448, SHAKE256) threshold signing of a DNSSEC key set (algorithm 16), producing an RRSIG over a DNSKEY RRset | The network zone's KSK held by the CA pool | go-xkms | Missing | go-xkms `frost-dnssec-ksk` |
| 60 | HTTPS and WebSocket front end on a plugin listener with per-class rate limits, TLS 1.3 hybrid key exchange, and a WebAuthn ceremony relay | Browser gateway | go-trusted-platform | Missing | gtp `sdk-web-gateway` |
| 61 | MCP server transport (JSON-RPC 2.0 over stdio and Streamable HTTP) inside a plugin unit, with a caller-supplied authenticator per session | The network agent's MCP interface | go-quicbaas (plugin host) | Missing | gtp `plugin-host-for-agent` (amended: MCP transport) |
| 62 | OpenID Connect and SAML 2.0 relying-party verification against caller-given issuer sets | Federated sign-on for organization services | go-xkms, go-trusted-platform | Missing (to be checked against `iam`) | gtp `sdk-federated-sso` |
| 63 | Domain proof by a DNS record, and a validating resolver that requires DNSSEC and takes named keys and a validation policy | Custom domains, organization identity, resolvers that trust the network zone's key | go-xkms (`domain-proof`, `validating-resolver`) | Below | gtp `sdk-domain-proof` |

Totals of 63: 3 exist, 3 partly (one of them partly below), 24 below (eight with a missing part), 33 missing.

## Rules

- A missing capability is a row in its owning project, worded for every
  deployment, and a re-export row in the platform SDK. The network's row is
  built against the seam in the meantime with a conformance test, and ships
  when the lower row ships; no parallel implementation is written here.
- The network imports no stack module other than `go-trusted-platform/sdk/go`:
  not go-trusted-platform's other packages, go-quicbaas, go-xkms, go-qrdb,
  go-quicraft, go-objstore, go-blockstore or any Layer 0 library. An
  architecture test in this repository fails on any such import, direct or in
  go.mod.
- Every SDK call the network makes is listed in this table; a call not in it
  is a review finding.
