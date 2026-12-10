# letstrust.net — Modes

> **Status: NORMATIVE** · Scope: rows `hybrid-mode`, `p2p-mode`
> Conflicts with this document are defects. Fix them here first.

---

## 1. The three modes

| Mode | Control plane runs | Joined to the network | Scope |
|---|---|---|---|
| Local | On the deployment's own cluster | No | A deployment |
| Hybrid | On the deployment's own cluster | Yes: its nodes are admitted, it publishes records, it may provide and consume services, it may hold roles | A deployment |
| P2P | In a cell hosted by network nodes | Yes | A tenant |

## 2. Local

A go-trusted-platform deployment that never joins. It needs nothing from the
network and publishes nothing. This repository does not change it.

## 3. Hybrid

A deployment keeps its own cluster and data and joins: its nodes are admitted
([admission.md](admission.md)), it runs the network agent, publishes service
and resource records, provides workloads to consumers under the workload-host
rule, consumes others' services, and may hold roles. This is the mode of every
provider and of every consumer that runs its own platform.

The deployment keeps its own CA for its tenants and devices. What the network
CA issues to it is network-facing identities only (admission certificates,
record-signing keys), with no cross-signing, so a device enrolled in Local
mode keeps trusting what it trusted.

| From | To | How |
|---|---|---|
| Local | Hybrid | Nodes admitted; the network agent started; publishing begins |
| Hybrid | Local | Records withdrawn; admissions revoked by logged entries |

## 4. P2P

A tenant runs no server: its control-plane state is a cell, three to five
replicas on cell-host nodes of several operators. It needs, from the stack,
every tenant on its own isolated store with its Raft log under the tenant's
key, replicas that join only with fresh attestation and take state from the
group, placement by operator, site, vendor and jurisdiction, and tenant
export and import; and from the network, the cell-host role and a
`cell-location` record. A tenant that loses every administrator and its
recovery shares loses its cell: no operator can open it.

Device first contact in P2P mode: the device names its tenant by its tenant
image or enrolment code; the gateway routes it to the cell's site by the
`cell-location` record. A device on a generic image without an enrolment code
is refused: a claim alone never delivers a device to anyone.
