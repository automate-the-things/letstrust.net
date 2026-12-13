# letstrust.net

The free P2P tier of the trusted platform: a network of attested hosting providers and services.

Providers admit nodes on hardware roots of trust. What a node is gets proven by hardware evidence and published as Verifier-signed records. Consumers find services by what is proven, and run workloads on confidential hardware without trusting the provider. The network is its own project above the trusted platform: it reaches the stack only through the platform SDK, and its code runs on each node as a platform plugin unit, the network agent.

Three things are trusted, and anyone can check each of them:

- **Hardware.** A node is admitted only if its evidence chains to an active root in the network's trust-root set, and one hardware root is admitted once per network. After the genesis seed, the operators decide by vote what is in the set.
- **The transparency log.** Every effect (an admission, a record digest, a vote, an outcome, a score snapshot, a delisting) is a signed entry, and it counts only under a checkpoint co-signed by independent co-signers **[confirm]**.
- **Deterministic rules.** Governed lists, trust roots, scores and vote outcomes are pure functions of the log, with commands that recompute them.

Nothing a node says about itself is trusted; statements are shown as statements. The network has no token, no coin and no blockchain ledger.

## Documents

- [docs/SPEC.md](docs/SPEC.md): what this repository holds, every feature with its status.
- [ROADMAP.md](ROADMAP.md): the order of the work, in build phases.
- [docs/architecture.md](docs/architecture.md): the whole system on one page, and the entry to the design pages:
  [admission](docs/admission.md), [computing classes](docs/computing-classes.md), [trust roots](docs/trust-roots.md), [voting](docs/voting.md), [resource offering](docs/resource-offering.md), [the contribution rule](docs/contribution-rule.md), [secure storage](docs/secure-storage.md), [peering](docs/peering.md), [posture search](docs/posture-search.md), [trusted services](docs/trusted-services.md), [reputation](docs/reputation.md), [DDoS protection](docs/ddos-protection.md), [directory](docs/directory.md), [claims](docs/claims.md), [signed objects](docs/signed-objects.md), [roles](docs/roles.md), [modes](docs/modes.md), [ingress](docs/ingress.md), [funded features](docs/funded-features.md), [the platform contract](docs/contract.md), [threat model](docs/threat-model.md), [launch stages](docs/launch-stages.md), [disputes](docs/disputes.md), [agents](docs/agents.md), [light nodes](docs/light-nodes.md), [DNS](docs/dns.md), [federation](docs/federation.md), [browser gateway](docs/browser-gateway.md) and [diagrams](docs/diagrams.md).
