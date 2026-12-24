# letstrust.net — Computing classes

> **Status: NORMATIVE** · Scope: rows `computing-classes`, `trusted-host-role`, `confidential-host-role`, `gpu-classes`
> Conflicts with this document are defects. Fix them here first.
> The network supports both trusted computing and confidential computing from its first release. A class is never inferred from a statement: it is read from the node's capability record, and every consumer chooses which classes it accepts.

---

## 1. The two families side by side

| | Trusted computing | Confidential computing |
|---|---|---|
| Root | A TPM 2.0 (discrete or firmware) with a vendor endorsement chain; on small devices a DICE chain | The processor: AMD SEV-SNP, Intel TDX, Arm CCA realms |
| Evidence | TPM quote over PCRs, the TCG event log, Secure Boot variables, the IMA list, the node agent's launch register | The processor's signed report (SEV-SNP report, TDX quote, CCA token) binding the launch measurement and report data; an in-guest register or vTPM for later events |
| Proves | What firmware, boot chain, kernel, modules and images booted and were launched; that keys are held in the TPM | All of that for the guest, plus: the guest's memory and registers are encrypted and integrity-protected from the host, hypervisor and operator |
| Does not prove | That the operator, host or hypervisor cannot read memory or alter the running system: they are inside the trusted base | Freedom from side channels the vendor has not mitigated; availability; correct behaviour of measured code |
| Trust boundary statement (manifest) | memory versus node operator: `can-read` | memory versus node operator: `none` (when the debug state is off and the class is measured) |
| Class values (registry of evidence formats) | `tpm`, `dice` | `sev-snp`, `tdx`, `cca` |
| Cloud variant | None: a cloud vTPM qualifies only inside a confidential VM | Cloud SEV-SNP or TDX: the processor report is `measured`; a provider paravisor vTPM is named in `vtpm.boundary`, and its upper-layer claims are `endorsed`, never `measured` ([admission.md](admission.md) §4) |

Arm TrustZone is neither family: it is the secure-world class `trustzone` (§2).

## 2. Node classes and roles

| Node class | Rule roles it may hold |
|---|---|
| Trusted (`tpm`, `dice`) | Directory, index, prober, `trusted-host`, storage, network and relay offers, and every seat whose key meets the custody rule through a TPM-bound policy **[confirm]** |
| Confidential (`sev-snp`, `tdx`, `cca`) | Everything a trusted node may hold, plus `confidential-host` and `cell-host` |
| Secure-world (`trustzone`) | `secure-world-host` ([roles.md](roles.md) §1): key-holding trusted services sized for a trusted application (signing, sealing); never general workloads |
| Light (no attestation) | None. A light node has no computing class: it holds no rule role and no seat, publishes no offer and runs no workload; it consumes, relays its own traffic and reads the log under the tier of [light-nodes.md](light-nodes.md) |

The class boundary is the attestation verdict. A node without an affirming
verdict from a supported root is a light node, whatever hardware it runs on;
it becomes a trusted, confidential or secure-world node only through node
admission ([admission.md](admission.md) §3), never by a statement. A provider
decides whether its offers serve light nodes through its client eligibility
([resource-offering.md](resource-offering.md) §6b).

## 3. Workload classes

| Workload class | Placed on | Suitable for |
|---|---|---|
| `confidential` | `confidential-host` nodes only | Any workload, including plaintext processing, key-holding services, tenant cells, peering replicas of confidential services |
| `trusted` | `trusted-host` or `confidential-host` nodes | Workloads whose consumer accepts that the operator can read memory: public services, ciphertext-only storage and relays, batch jobs on public data, build and test runners whose inputs are public |
| `secure-world` | `secure-world-host` nodes (`trustzone`) | Small trusted applications the platform's secure-world interface hosts |

Default: a consumer's unit is `confidential` unless its requirement profile
([posture-search.md](posture-search.md)) names `trusted` explicitly. A
`trusted` placement is shown to the consumer with the generated trust-boundary
statement before the unit is placed, and so before any key is released. Key
release to a trusted node is limited to keys the consumer's policy marks as operator-visible.

## 4. GPU classes

| GPU class | Evidence | Memory versus operator |
|---|---|---|
| `gpu-confidential` | The GPU's own attestation report, bound to the confidential VM's report, appraised by a registered GPU evidence format | `none` |
| `gpu-trusted` | The GPU's firmware inventory in the node's launch register on a trusted or confidential node: the launch-register entry is `measured`, the inventory values themselves `declared` | `can-read` |

A GPU is offered only as part of a node's capability record; its class is the
weaker of the node's class and the GPU's.

## 5. How a consumer requires a class

A requirement profile predicate, evaluated on proven claims only:

```yaml
all:
  - platform.confidential_class in [sev-snp, tdx, cca]
  - platform.confidential_class.class == measured
  - node.debug_state == disabled
```

```mermaid
flowchart LR
  subgraph TC["Trusted computing node (operator inside the trusted base)"]
    TPM[TPM / DICE root] --> MB[Measured boot: firmware, kernel, IMA]
    MB --> UT[trusted units]
  end
  subgraph CC["Confidential computing node (host outside the trusted base)"]
    CPU[Processor root: SEV-SNP / TDX / CCA] --> CVM[Confidential VM: launch measurement]
    CVM --> UC[confidential units]
  end
  REQ[Consumer requirement profile] -->|class = trusted accepted| UT
  REQ -->|class = confidential| UC
```
