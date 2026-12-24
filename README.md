# letstrust.net

letstrust.net is the free peer-to-peer tier of the trusted platform: a planned network of hosting providers and services that prove what they are with hardware evidence.

The idea is that a consumer can find a service by what is proven about it, and can run a workload on confidential hardware without having to trust the provider. The network has no token, no coin and no blockchain ledger.

## Status

The project is in design. This branch holds this file, the license files, the CI workflow and the check scripts it runs. There is no product code to build, no release, and no network to join.

## What it will do

- **Admit nodes on hardware evidence.** A node joins only when its evidence chains to a hardware root the network accepts.
- **Record every effect in a transparency log.** Admissions, records, votes and scores are signed entries that anyone can check.
- **Decide by published rules.** Lists, scores and vote outcomes are computed from the log, so anyone can recompute them.

What a node only says about itself is shown as a statement, never as proof.

The network is a separate project built on the trusted platform. It uses the platform only through its SDK.

## Documentation

- **Design, specification and roadmap:** [pull request #69](https://github.com/automate-the-things/letstrust.net/pull/69). It is not approved yet and can change. The documents move to `docs/` and `ROADMAP.md` on this branch when it merges.
- **Planned work:** the [open issues](https://github.com/automate-the-things/letstrust.net/issues), one for each planned feature that has been filed.

## License

letstrust.net is dual-licensed. You can use it under either of these licenses:

1. The [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0).
2. A [commercial license](LICENSE-COMMERCIAL.md) from Automate The Things, LLC, for use without the source-disclosure duties of the AGPL-3.0. To obtain one, contact licensing@automatethethings.com.
