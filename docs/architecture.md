# letstrust.net — Architecture

> **Status: NORMATIVE** · Scope: the whole network
> Conflicts with this document are defects. Fix them here first.
> Marker used in every page of this folder: **[confirm]** marks a fact about an external system (a protocol, a routing practice, a payment rule, a hardware feature) that must be confirmed against its primary source before the row that relies on it is built.

---

letstrust.net is the free P2P tier of the trusted platform: a peer-to-peer network on which
members offer their own resources (storage, network, GPU, compute and more),
store data so that only they can reassemble it,
run and consume trusted services on trusted and confidential computing
hardware, replicate data and services to each other by peering agreements,
and find providers that meet their security posture, all without trusting
the provider, the network operator or each other. The network governs itself:
which hardware roots it trusts, which roles nodes hold, how much a member
gives back for what it consumes and which work is funded are decided by
signed votes anyone can recount. Everything in these pages ships in the
initial release.

## 1. Rules that bind the design

1. **Above the platform.** The network is its own project above
   go-trusted-platform and reaches the stack only through the platform SDK's
   named re-export set. Nothing network-specific is built in a lower project;
   a generic feature the network needs is a row in its owning project, worded
   for every deployment ([contract.md](contract.md)).
2. **No token, coin or ledger of value.** The network carries no currency,
   token, blockchain ledger, stake or reward. The barter contribution balance
   is a non-transferable statistic derived from the log, not an asset
   ([resource-offering.md](resource-offering.md) §7). Money (premium
   resources, funded features) moves only through a third-party payment
   service; the network records references, never balances.
3. **Nothing a node says about itself is trusted.** Attested facts come from
   hardware evidence appraised by a Verifier; capacity is proven by probes and
   placement; statements are shown as statements.
4. **Anyone can verify.** Every trust decision (an admission, a trust root, a
   role, a score, a balance, a vote outcome, a delisting, a failover) is a
   deterministic function of the transparency log at a checkpoint, with a
   command that recomputes it.
5. **Post-quantum by policy.** Signatures use a suite on the governed list,
   which holds only hybrid or post-quantum suites; the classical exceptions
   are listed in one place ([signed-objects.md](signed-objects.md) §8).
   Transport key exchange is hybrid with ML-KEM.
6. **Fail closed.** A check that cannot complete refuses. The stated
   exceptions: a site keeps announcing on its last passing verdict for a
   governed grace window ([ingress.md](ingress.md) §3); an admitted node whose
   verdict cannot be refreshed because the Verifier is unreachable stays
   admitted for a governed grace window ([admission.md](admission.md) §3); and
   no accounting state ever deletes stored data
   ([contribution-rule.md](contribution-rule.md) §6).
7. **Standards first.** COSE, C2SP signed notes and checkpoints, RATS and EAT,
   QUIC, ACME; a draft is adopted at one pinned revision.
8. **Public hygiene.** No address, prefix, AS number or internal host name is
   written in this repository; examples use documentation ranges.

## 2. System context

```mermaid
flowchart TB
  subgraph Members["Members (each trusts only its own Verifier and keys)"]
    C[Consumer]
    P[Provider / resource offerer]
    Pe[Peer]
    D[Developer and funder]
  end
  subgraph Net["letstrust.net (shared, verifiable)"]
    G[Gateways: anycast first contact]
    Dir[Directory: signed records]
    Log[Transparency log: co-signed]
    Idx[Search index: posture search]
    Vote[Voting component]
  end
  subgraph Nodes["Member nodes (go-trusted-platform + network agent)"]
    TN[Trusted nodes: TPM measured boot]
    CN[Confidential nodes: SEV-SNP / TDX / CCA]
  end
  Pay[Payment service: outside the network]
  C -->|search, place, consume| G
  P -->|offer resources, publish services| Dir
  Pe <-->|peering agreements, replication| CN
  D -->|proposals, pledges, votes| Vote
  G --> Dir
  Dir --> Idx
  Vote --> Log
  TN --> Dir
  CN --> Dir
  TN --> Log
  CN --> Log
  D -.->|premium and funded payments| Pay
  C -.->|premium| Pay
```

## 3. Actors

| Actor | What it is | Identity |
|---|---|---|
| Member | Any account: consumer, provider, peer, developer, funder, maintainer at once if it likes | An account with a hardware-authenticator administrator and a hybrid account key |
| Provider (operator) | A member that admits nodes and offers resources and services | An operator account; each node it admits |
| Node | A machine admitted on a hardware root used once per network, trusted or confidential class | Its admission certificate from the network CA |
| Verifier | Appraises evidence; admitted Verifiers countersign listings | A Verifier seat |
| Peer | A member party to a peering agreement | Its account |
| Voter | An identity in a ballot's electorate | As the electorate rule states |
| Developer, maintainer set, funder | The parties of funded features | Accounts; a project's registered maintainer set |
| Security council | Five seats that may only quarantine trust roots | Seat holders |
| letstrust.net | The founding operator: genesis, first sites, log nodes, Verifiers, seats | The genesis key set |

## 4. The node

A network node is a go-trusted-platform node of either computing class
([computing-classes.md](computing-classes.md)) that runs the **network
agent**: this repository's code, packaged as a platform plugin unit in the
system tenant.

```mermaid
flowchart TB
  subgraph Host["Host, hypervisor, operator: outside the trusted base on confidential nodes"]
    subgraph TB["Custody boundary: confidential VM, or TPM-measured host on trusted nodes"]
      subgraph Agent["Network agent (letstrust.net, plugin unit, system tenant)"]
        A1[directory, gateway logic, probes, capacity challenges]
        A2[ballots, scores, balances, trust-root sync]
        A3[offers, peering, posture search, publication, DDoS limits]
      end
      subgraph TP["go-trusted-platform"]
        T1[node agent, Attester, manifest service, gatewayd]
        T2[placement, units, plugin host, console / API / CLI]
      end
      subgraph Stack["go-quicbaas, go-xkms, go-qrdb, go-quicraft, go-enclave"]
        S1[CA, ACME, Verifier, trust-root store, transparency log, KMS]
        S2[stores, verifiable log, replication, rate limits]
      end
      Units[Other members' units: confidential or trusted class]
    end
  end
  Agent -->|platform SDK only| TP
  TP --> Stack
```

The agent keeps no database of its own; its durable state lives in the
deployment's stores through the SDK and can be rebuilt from the directory and
the log.

## 5. Shared structures

| Structure | Holds | Built on | Page |
|---|---|---|---|
| Transparency log | Every effect: accounts, authenticators and affiliations, admissions, record digests (`record-published`), trust-root changes, ballots, votes, outcomes, probe batches, usage summaries, score snapshots, delistings, peering agreements and failovers, pledges, acceptances | The stack's transparency log deployed for the network; `external` entries; checkpoints co-signed | [signed-objects.md](signed-objects.md) §6 |
| Directory | Signed, expiring records: node, offer, resource, capability, service, manifest head, plugin listing, cell location, site list, trust-root list | A Kademlia overlay run by directory nodes, in this repository | [directory.md](directory.md) |
| Governed lists | Measurements, qualifying hardware, suites, parameters, resource classes, roles and seats, trust roots, rule sets, ballot kinds | A fold of the log at a checkpoint | [voting.md](voting.md) §7 |
| Search index | Derived from directory records, whose keys it learns from `record-published` log entries | This repository | [posture-search.md](posture-search.md) |

One network has one log, one directory and one set of governed lists, bound
to its network ID. The test network has its own genesis, ID and disjoint
trust roots ([trust-roots.md](trust-roots.md) §8).

## 6. Flows

| Flow | Page |
|---|---|
| Genesis, trust-root seeding, the vote that changes the set, emergency quarantine | [trust-roots.md](trust-roots.md) |
| Admission of accounts, operators and trusted or confidential nodes | [admission.md](admission.md) |
| Describe: capability records, manifest heads, Verifier countersignature | [claims.md](claims.md) |
| Offer resources, prove capacity, place, meter | [resource-offering.md](resource-offering.md) |
| Give back: the contribution rule and the barter balance | [contribution-rule.md](contribution-rule.md) |
| Store securely: dispersal under threshold placement, anonymous tokens, owner-held manifest | [secure-storage.md](secure-storage.md) |
| Find by posture; keep compliant | [posture-search.md](posture-search.md) |
| Publish, consume, replicate and meter trusted services | [trusted-services.md](trusted-services.md) |
| Peer: replicate data and services, fail over, drill | [peering.md](peering.md) |
| Host a tenant's control plane in a P2P cell | [modes.md](modes.md) |
| Score | [reputation.md](reputation.md) |
| Decide | [voting.md](voting.md) |
| Fund | [funded-features.md](funded-features.md) |
| Enter and survive load | [ingress.md](ingress.md), [ddos-protection.md](ddos-protection.md) |

## 7. Trust boundaries

| Boundary | Inside | Outside, assumed hostile | What crosses it |
|---|---|---|---|
| A confidential node's custody boundary | The confidential VM, the measured image, the network agent, other members' confidential units | Host, hypervisor, operator | Evidence out; keys in only on appraisal |
| A trusted node | The measured host, including its operator | Other parties | Evidence out; only operator-visible keys and ciphertext in |
| A node and the network | Its own state | Every other node, including those of its own operator for claims about itself | Signed objects only |
| A consumer and a provider | The consumer's own Verifier and keys | The provider, its statements, the catalogue | Evidence, appraised by the consumer before any key release |
| Two peers | Each peer's own keys and Verifier | The other peer's operator | Ciphertext; keys only to the other's attested environment |
| A participant and letstrust.net | Each participant's own recomputation | letstrust.net as a party | Logged entries and co-signed checkpoints |
| The network and the payment service | The network's logged instructions and references | The payment service's custody of money | Instructions out, references in |
| The network and the internet | Validated, rate-limited, authenticated sessions | Unauthenticated traffic | Bounded first-contact exchanges |

## 8. Who must agree on what

| Part | Agreement | Mechanism | What stops a malicious participant |
|---|---|---|---|
| Directory | None | Owner-signed records with sequence and expiry | Disjoint lookups; IDs from admission certificates; signatures |
| Log | One global order | Raft among log nodes; checkpoints co-signed by `t` of `n`, `2t − n > f` | Co-signature threshold; checkpoint consistency (§8a) |
| Ballots, lists, trust roots, balances | None beyond the log | Signed inputs and fixed rules | Anyone recounts |
| Reputation | None beyond the log | Deterministic rule set | `t` publishers must agree; anyone proves a wrong snapshot |
| Cells, peer databases | The order of one tenant's writes | Raft among the tenant's replicas on confidential nodes; fencing tokens on failover | Replacement; co-signed checkpoints; fencing |
| Payments | Outside the network | The payment service | The network issues instructions only from final outcomes |

## 8a. Checkpoint consistency

Every network agent keeps the latest co-signed checkpoint it has verified. It
requires a consistency proof from it to every newer checkpoint it accepts, and
sends its latest checkpoint to its directory contacts each epoch. Two
co-signed checkpoints of one size with different roots, or a failed
consistency proof, form a `log-fork` proof that anyone may publish
([signed-objects.md](signed-objects.md) §5). An agent shown two inconsistent
co-signed checkpoints refuses the later one and emits the proof. Each
co-signer that signed both loses its seat by rule ([roles.md](roles.md) §1).

## 9. Repositories and layering

```mermaid
flowchart TB
  LT["letstrust.net: network agent, directory, admission, offers, contribution rule, secure-storage placement and tokens, peering, posture search, trusted-service catalogue, reputation, voting, trust roots, funded features"]
  GTP["go-trusted-platform SDK (named re-export set): the only import"]
  QB[go-quicbaas]
  XK[go-xkms]
  QR[go-qrdb]
  QRaft[go-quicraft]
  OS[go-objstore, go-blockstore]
  L0[Layer 0: go-enclave, go-frost, go-luks2, trusted-firmware]
  LT -->|SDK only, architecture test forbids lower imports| GTP
  GTP --> QB
  QB --> XK
  QB --> QR
  QB --> OS
  XK --> QR
  QR --> QRaft
  XK --> L0
  QR --> L0
```

## 10. Pages

| Page | Covers |
|---|---|
| [admission.md](admission.md) | Accounts, operators, nodes; states and refusals |
| [computing-classes.md](computing-classes.md) | Trusted versus confidential computing node and workload classes |
| [trust-roots.md](trust-roots.md) | The seeded set, the vote, emergency quarantine, effects, audit |
| [voting.md](voting.md) | The generic voting component and its worked instances |
| [resource-offering.md](resource-offering.md) | Resource classes, offers, capacity proofs, metering, barter and premium |
| [contribution-rule.md](contribution-rule.md) | The give-back multiple, its arithmetic and enforcement |
| [secure-storage.md](secure-storage.md) | Encrypted, threshold-dispersed, decoyed storage only the owner can reassemble |
| [peering.md](peering.md) | Peering agreements, data and service replication, failover, drills |
| [posture-search.md](posture-search.md) | Requirements over proven claims, profiles, continuous compliance |
| [trusted-services.md](trusted-services.md) | What a trusted service is; publication to metering; the catalogue |
| [reputation.md](reputation.md) | Scores from logged evidence |
| [ddos-protection.md](ddos-protection.md) | Threats and defences by layer |
| [directory.md](directory.md) | The signed record store |
| [claims.md](claims.md) | Claim classes, capability records, Verifier admission, disclosure |
| [signed-objects.md](signed-objects.md) | Envelope, object types, log entry kinds |
| [roles.md](roles.md) | Rule and seat roles |
| [modes.md](modes.md) | Local, Hybrid, P2P cells |
| [ingress.md](ingress.md) | Anycast and referral |
| [funded-features.md](funded-features.md) | Proposals to payout |
| [contract.md](contract.md) | What the network requires of the platform SDK |
| [threat-model.md](threat-model.md) | Assets, adversaries, defences |
| [launch-stages.md](launch-stages.md) | Rollout order of the live network |
| [diagrams.md](diagrams.md) | Index of every diagram |
