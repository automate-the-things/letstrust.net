# letstrust.net — Diagrams

> **Status: REFERENCE** · Scope: an index of every diagram in this folder
> Each diagram is a Mermaid block in the page it explains, so it changes with that page. Subgraph titles mark trust boundaries.

---

| # | Diagram | Kind | Page and section |
|---|---|---|---|
| 1 | System context: members, the network's shared structures, nodes, the payment service | Flowchart | [architecture.md](architecture.md) §2 |
| 2 | Node anatomy: the network agent, the platform and the stack inside the custody boundary; the host outside it | Flowchart | [architecture.md](architecture.md) §4 |
| 3 | Repositories and layering: letstrust.net above the platform SDK only | Flowchart | [architecture.md](architecture.md) §9 |
| 4 | Trusted versus confidential computing classes and how a profile selects them | Flowchart | [computing-classes.md](computing-classes.md) §5 |
| 5 | Admission sequence | Sequence | [admission.md](admission.md) §3 |
| 6 | Trust-root vote sequence | Sequence | [trust-roots.md](trust-roots.md) §4 |
| 7 | Directory write and lookup | Sequence | [directory.md](directory.md) §4 |
| 8 | Resource offer, capacity proof, placement and metering | Sequence | [resource-offering.md](resource-offering.md) §9 |
| 9 | Contribution-balance and contribution-rule accounting flow | Flowchart | [contribution-rule.md](contribution-rule.md) §9 |
| 10 | Peering replication and failover with fencing | Sequence | [peering.md](peering.md) §4 |
| 11 | Posture search and continuous compliance | Flowchart | [posture-search.md](posture-search.md) §5 |
| 12 | The voting component's state machine | State | [voting.md](voting.md) §4 |
| 13 | Reputation data flow | Flowchart | [reputation.md](reputation.md) §5 |
| 14 | DDoS defence layers | Flowchart | [ddos-protection.md](ddos-protection.md) §4 |
| 15 | Secure storage write and read | Sequence | [secure-storage.md](secure-storage.md) §2 |
| 16 | Secure storage placement constraint | Flowchart | [secure-storage.md](secure-storage.md) §4 |
| 17 | The CA pool's issuing groups: hourly rotation, refresh and reshare over time | Gantt | [admission.md](admission.md) §6.3 |
| 18 | How a device becomes an admitted node, a light node or a gateway client | Flowchart | [light-nodes.md](light-nodes.md) §1 |
| 19 | Browser gateway parts: browser, extension, gateway pool and sites | Flowchart | [browser-gateway.md](browser-gateway.md) §1 |
| 20 | Choosing gateways and checking their answers | Sequence | [browser-gateway.md](browser-gateway.md) §3 |
| 21 | Dispute panel draw | Sequence | [disputes.md](disputes.md) §5.2 |
| 22 | A dispute from filing through the panel to outcome and appeal | Flowchart | [disputes.md](disputes.md) §6 |
| 23 | Agent identity and trust inheritance | Flowchart | [agents.md](agents.md) §2 |
| 24 | Gateway DNS: from a query to a signed answer | Flowchart | [dns.md](dns.md) §4 |
| 25 | Custom domain proof | Sequence | [dns.md](dns.md) §5.1 |
| 26 | Organization identity lifecycle | State | [federation.md](federation.md) §2.2 |
| 27 | Single sign-on across federated organizations | Sequence | [federation.md](federation.md) §5 |
