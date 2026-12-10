# letstrust.net — Platform SDK contract

> **Status: NORMATIVE** · Scope: every call this repository makes into the stack
> Conflicts with this document are defects. Fix them here first.
> The network imports the stack only through the go-trusted-platform SDK's named re-export set. Each capability below is generic: it is worded for every deployment in its owning project, never for this network. **Exists** means the platform SDK carries it today; **below** means the owning project has it (shipped or in progress) and the platform SDK does not re-export it yet; **missing** means no row exists anywhere and one is proposed (the SPEC lists their rows).

---

| # | Capability | The network uses it for | Owner | State |
|---|---|---|---|---|
| 1 | Key generation, sign and verify with any go-xkms suite, hybrid included | Account hybrid keys, node keys, publisher and role keys | go-xkms through go-quicbaas | Exists (`kms`); post-quantum and hybrid suites through it: below |
| 2 | COSE_Sign1 and COSE_Sign create and verify, with the agility identifiers | Every network object | go-xkms | Below (drafted as post-quantum envelopes) |
| 3 | CA issuance; ACME with `device-attest-01` | Admission certificates; the network CA | go-xkms | `ca` exists; ACME `device-attest-01`: below |
| 4 | Verifier: appraise evidence, attestation results with per-claim class | Admission, capability records, continuous attestation | go-xkms | Below (in progress) |
| 5 | Verifier registry: register and look up Verifiers and their results | Verifier admission, independent countersignature | go-xkms | Below (drafted) |
| 6 | Trust-root store: list, import, quarantine, remove by purpose | Trust-root propagation | go-xkms | Below (in progress); not re-exported |
| 7 | Trust-root list sync: replace a purpose's roots from a signed list issued by a configured authority, atomically, with the list's position recorded | Trust-root propagation at every checkpoint | go-xkms | Missing |
| 8 | Transparency log: append `external` entries, signed tree head, inclusion and consistency proofs | Every logged effect | go-xkms over go-qrdb | Below (in progress); not re-exported |
| 9 | Checkpoint co-signing: accept and verify C2SP co-signatures from a configured co-signer set with a threshold | Co-signed checkpoints | go-qrdb verifiable log, re-exported by go-xkms | Missing |
| 10 | Verifiable-log database per tenant | Usage-record chains between two parties | go-qrdb | Below (shipped); not re-exported |
| 11 | Attestation manifest, claim registry, disclosure, filter and policy evaluator | Listings, search predicates, call policies | go-xkms; served by the platform | Below (drafted) |
| 12 | Attested key release bound to a manifest policy | Hosted offerings, cross-provider placement | go-xkms | Below (drafted) |
| 13 | Placement with node labels and spread keys; serving-set placement | Workload-host and cell-host enforcement | go-quicbaas, go-qrdb | Below (drafted) |
| 14 | Plugin host: run the network agent as a system-tenant plugin unit; plugin catalog, conformance, revocation, metering | The network agent; marketplace listings; usage dimensions | go-quicbaas, go-trusted-platform | Below (planned) |
| 15 | WebAuthn assertion verification over a caller-held challenge | Votes, pledges, acceptances, administrator signatures | go-xkms | Below (shipped); re-export to confirm |
| 16 | IAM: accounts, tenants, administrators, FIDO2 registration, recovery shares | Accounts | go-qrdb, go-xkms | Exists (`iam`, `tenant`, `account`, `fido2`) |
| 17 | Key-value and document storage in the system tenant | The network agent's durable state | go-qrdb | Exists (`kv`, `db`) |
| 18 | Pre-authentication rate limit per client address and prefix, configurable on a plugin's listener | First contact | go-qrdb, exposed by the platform | Below (shipped in go-qrdb); exposure to plugin listeners missing |
| 19 | Hybrid post-quantum QUIC listener and dialer with the deployment's certificates, Retry under load, 0-RTT off by option | Every network protocol | go-quicraft, exposed by the platform | Below (key exchange shipped); platform constructor missing |
| 20 | Anycast origination in `gatewayd`: announce a configured prefix only while health checks pass, the gateway's verdict affirms and a valid permit from a configured authority is held; hysteresis; last-announcer floor; one routing owner withdraws | Ingress | go-trusted-platform | Missing |
| 21 | Manifest endpoint of a workload and the node's manifest service | Probes of freshness; listings | go-trusted-platform | Below (drafted) |
| 22 | Cloud placement and provider-signed instance facts as `endorsed` claims | Capability records of cloud nodes | go-trusted-platform, go-xkms | Below (drafted) |
| 23 | OpenTofu provider for platform nodes | Provider onboarding | terraform-provider-trustedplatform | Below (drafted) |

## Rules

- A missing capability is a row in its owning project, worded for every
  deployment, and a re-export row in the platform SDK. Until it ships, the
  network's row that needs it is blocked; no parallel implementation is
  written here.
- The network never imports a go-quicbaas, go-xkms, go-qrdb or lower package
  directly; an architecture test in this repository fails on such an import.
- Every SDK call the network makes is listed in this table; a call not in it
  is a review finding.
