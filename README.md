# letstrust.net

letstrust.net is the free peer-to-peer tier of the trusted platform: a planned network of hosting providers and services that prove what they are with hardware evidence.

The idea is that a consumer can find a service by what is proven about it, and can run a workload on confidential hardware without having to trust the provider. The network has no token, no coin and no blockchain ledger.

## Status

The project is in design. This repository holds its design, specification and roadmap. There is no product code to build, no release, and no network to join.

## What it will do

- **Admit nodes on hardware evidence.** A node joins only when its evidence chains to a hardware root the network accepts.
- **Record every effect in a transparency log.** Admissions, records, votes and scores are signed entries that anyone can check.
- **Decide by published rules.** Lists, scores and vote outcomes are computed from the log, so anyone can recompute them.

What a node only says about itself is shown as a statement, never as proof.

The network is a separate project built on the trusted platform. It uses the platform only through its SDK.

## Documentation

- [docs/SPEC.md](docs/SPEC.md): what this repository holds, every feature with its status.
- [ROADMAP.md](ROADMAP.md): the order of the work, in build phases.
- [docs/architecture.md](docs/architecture.md): the whole system on one page, and the entry to the design pages:
  [admission](docs/admission.md), [computing classes](docs/computing-classes.md), [trust roots](docs/trust-roots.md), [voting](docs/voting.md), [resource offering](docs/resource-offering.md), [the contribution rule](docs/contribution-rule.md), [secure storage](docs/secure-storage.md), [peering](docs/peering.md), [posture search](docs/posture-search.md), [trusted services](docs/trusted-services.md), [reputation](docs/reputation.md), [DDoS protection](docs/ddos-protection.md), [directory](docs/directory.md), [claims](docs/claims.md), [signed objects](docs/signed-objects.md), [roles](docs/roles.md), [modes](docs/modes.md), [ingress](docs/ingress.md), [funded features](docs/funded-features.md), [the platform contract](docs/contract.md), [threat model](docs/threat-model.md), [launch stages](docs/launch-stages.md), [disputes](docs/disputes.md), [agents](docs/agents.md), [light nodes](docs/light-nodes.md), [DNS](docs/dns.md), [federation](docs/federation.md), [browser gateway](docs/browser-gateway.md) and [diagrams](docs/diagrams.md).
- **Planned work:** the [open issues](https://github.com/automate-the-things/letstrust.net/issues), one for each planned feature that has been filed.

## License

letstrust.net is dual-licensed. You can use it under either of these licenses:

1. The [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0).
2. A [commercial license](LICENSE-COMMERCIAL.md) from Automate The Things, LLC, for use without the source-disclosure duties of the AGPL-3.0. To obtain one, contact licensing@automatethethings.com.
