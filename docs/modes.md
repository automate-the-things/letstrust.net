# letstrust.net — Modes

> **Status: NORMATIVE** · Scope: rows `hybrid-mode`, `p2p-mode`, `cell-host-role`, `cell-placement`, `cell-keys`, `cell-migration`
> Conflicts with this document are defects. Fix them here first.
> All three modes ship in the initial release.

---

## 1. The three modes

| Mode | Control plane runs | Joined to the network | Scope |
|---|---|---|---|
| Local | On the deployment's own cluster | No | A deployment |
| Hybrid | On the deployment's own cluster | Yes: its nodes are admitted, it publishes records, offers resources, provides and consumes services, peers, may hold roles | A deployment |
| P2P | In a cell hosted by cell-host nodes of several operators | Yes | A tenant |

## 2. Local

A go-trusted-platform deployment that never joins. This repository does not
change it.

## 3. Hybrid

A deployment keeps its own cluster and data and joins: its nodes are admitted
([admission.md](admission.md)), it runs the network agent, publishes records,
offers resources ([resource-offering.md](resource-offering.md)), provides and
consumes trusted services, makes peering agreements and may hold roles.

The deployment keeps its own CA for its tenants and devices. The network CA
issues it network-facing identities only (admission certificates,
record-signing keys), with no cross-signing, so a device enrolled in Local
mode keeps trusting what it trusted. The deployment's platform is the
control plane for its own nodes: it relays their `enroll-01` to the network
CA and serves their config, while the network CA alone issues their network
identity from the node's own evidence ([admission.md](admission.md) §8). A
certificate from the deployment's CA is refused on every node-to-node ALPN.

## 4. P2P (fully hosted cells)

A tenant runs no server: its control-plane state is a **cell**, three to five
voting replicas of its databases on `cell-host` nodes (confidential class) of
several operators.

| Property | Rule |
|---|---|
| Isolation | The tenant's own isolated store on the stack's `raft` isolation rung, with every Raft group logging to a dedicated log under the tenant's key |
| Placement | By operator, site, hardware vendor and jurisdiction through serving-set placement, chosen unpredictably and verifiably from the checkpoint; no two replicas share an operator |
| Keys | The tenant's data and log keys are released to a replica only on that replica's fresh appraisal; no operator holds a recovery key; the tenant holds recovery shares |
| Replica join | A replica joins with fresh evidence and takes state from the group, never from its own disk; one member changes at a time; each change logged |
| Location | A `cell-location` record in the directory |
| Device first contact | The device names its tenant by tenant image or enrolment code; the gateway routes by the `cell-location` record; a generic image without a code is refused |
| Isolation between cells on a node | Each cell's replica runs in its own confidential unit with its own resource limits |
| Contribution | A P2P tenant's cell counts as `compute` and `storage` allocation under the contribution rule, or runs under premium |
| Loss | A tenant that loses every administrator and its recovery shares loses its cell: no operator can open it |

Device and administrator sessions of a P2P tenant end at a site, which relays
them over the network agent's QUIC to the cell's current leader.
`cell-location` lists replicas only; a site asks any of them for the leader.
A membership change is an entry of the tenant's own log in the cell, and every
publication of `cell-location`, a renewal included, has a higher sequence.

## 5. Moves between modes

| From | To | How |
|---|---|---|
| Local | Hybrid | Nodes admitted; the network agent started; publishing begins |
| Hybrid | Local | Records withdrawn; admissions revoked by logged entries |
| Local or Hybrid tenant on the `raft` rung | P2P | Replica replacement: cell-host replicas join one at a time, then the self-run replicas leave |
| Local or Hybrid tenant on another rung | P2P | The stack's tenant export and import into a new cell |
| P2P | Local or Hybrid | Replica replacement in the other direction, each self-run replica needing the tenant's share quorum |

## 6. Light and untrusted participation

A device or machine without a qualifying hardware root
([admission.md](admission.md) §4) is not admitted as a node, in any mode.
It can still take part as a **light node**, under the tier, puzzle cost and
capability set of [light-nodes.md](light-nodes.md):

| Can | Cannot |
|---|---|
| Use the network as a client through a gateway or a site: search, consume services, read and verify directory records and checkpoints | Hold a rule role or a pool seat ([roles.md](roles.md) §1) |
| Publish records its account may sign, under the account's quotas | Host cell replicas, other members' units or other parties' data, keys or evidence |
| Belong to an account, which keeps every right the account has | Vote or count in an electorate as a node, or earn node reputation |

- A light node is limited as its client class
  ([ddos-protection.md](ddos-protection.md) §5.13) and is never a contact in
  another node's routing table ([directory.md](directory.md) §3.1).
- In Hybrid mode a deployment's non-qualifying machines join as light nodes;
  its qualifying nodes are admitted as usual. In P2P mode a tenant's devices
  reach their cell through a site (§4) whatever their hardware, since device
  first contact is bound to the tenant.
- A light node that later gains a qualifying root is admitted like any new
  node; nothing it did as a light node is carried into the admission.
