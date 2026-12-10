# letstrust.net roadmap

> **Status: REFERENCE** · Scope: the whole repository · Last verified: 2026-12-10
> [docs/SPEC.md](docs/SPEC.md) specifies what this file orders; the two agree feature for feature.

## Mission

The free P2P tier of the trusted platform: a network of attested hosting providers and services.
This repository holds the network: its code, built on the trusted platform's SDK, its operation, its onboarding guides and its public site.

## Milestones

- Dev complete: every planned row shipped on a test deployment.

## Complete

## Now

## Next

## Later

- **network-site** — the public explainer site, after the company website launches and with the owner's go — [#4](https://github.com/automate-the-things/letstrust.net/issues/4) — open
- **design-pages** — the network's design pages moved here with their history — [#11](https://github.com/automate-the-things/letstrust.net/issues/11) — open
- **network-environments** — test and production networks and the DNS names, decided by the owner with the coordinator — [#12](https://github.com/automate-the-things/letstrust.net/issues/12) — blocked: the owner's decision
- **network-directory** — signed records found by key, envelope checked by every directory node — [#14](https://github.com/automate-the-things/letstrust.net/issues/14) — blocked: design-pages
- **network-admission** — accounts, operators and nodes admitted on a hardware root used once — [#15](https://github.com/automate-the-things/letstrust.net/issues/15) — blocked: design-pages
- **network-log-entries** — the network's entries on the transparency log — [#16](https://github.com/automate-the-things/letstrust.net/issues/16) — open
- **capability-records** — Verifier-signed records of what a node can do — [#17](https://github.com/automate-the-things/letstrust.net/issues/17) — open
- **network-score** — a node and operator score anyone recomputes from the log — [#18](https://github.com/automate-the-things/letstrust.net/issues/18) — blocked: network-log-entries
- **verifier-admission** — admitted Verifiers and the independence rule — [#21](https://github.com/automate-the-things/letstrust.net/issues/21) — blocked: network-log-entries
- **published-records** — service and resource records published to the network — [#23](https://github.com/automate-the-things/letstrust.net/issues/23) — blocked: network-directory
- **manifest-publication** — countersigned manifest heads in the directory — [#22](https://github.com/automate-the-things/letstrust.net/issues/22) — blocked: network-directory, verifier-admission
- **network-search** — search by what is proven, returning signed records — [#24](https://github.com/automate-the-things/letstrust.net/issues/24) — blocked: published-records
- **roles-and-score** — roles on attested capability and the score — [#19](https://github.com/automate-the-things/letstrust.net/issues/19) — blocked: network-score
- **workload-host-role** — the rule for hosting another party's units — [#20](https://github.com/automate-the-things/letstrust.net/issues/20) — blocked: capability-records, roles-and-score
- **usage-records** — usage both parties can prove — [#25](https://github.com/automate-the-things/letstrust.net/issues/25) — blocked: capability-records
- **cross-provider-placement** — services spread over independent providers — [#26](https://github.com/automate-the-things/letstrust.net/issues/26) — blocked: workload-host-role
- **hosted-offerings** — offerings consumed only on the consumer's own appraisal — [#27](https://github.com/automate-the-things/letstrust.net/issues/27) — blocked: workload-host-role
- **plugin-marketplace** — signed plugin listings on the network — [#28](https://github.com/automate-the-things/letstrust.net/issues/28) — blocked: network-search
- **provider-onboarding** — a hosting provider's single apply — [#29](https://github.com/automate-the-things/letstrust.net/issues/29) — blocked: network-admission, capability-records
- **anycast-ingress** — the network's anycast entry on the platform's origination feature — [#30](https://github.com/automate-the-things/letstrust.net/issues/30) — blocked: the platform's generic anycast origination
- **launch-stages** — capabilities offered only as the governed lists allow — [#31](https://github.com/automate-the-things/letstrust.net/issues/31) — open
- **network** — the two-operator run of the whole network — [#13](https://github.com/automate-the-things/letstrust.net/issues/13) — blocked: every row above

## Future

- **network-operations** — runbooks for the company-run roles at stages 0 and 1, the genesis ceremony and the rehearsals — [#9](https://github.com/automate-the-things/letstrust.net/issues/9) — blocked: network-environments
- **operator-onboarding** — the operator guide and terms for invited operators at stage 0 — [#6](https://github.com/automate-the-things/letstrust.net/issues/6) — blocked: network-admission
- **tenant-onboarding** — the tenant guide from first contact to enrolled devices — [#5](https://github.com/automate-the-things/letstrust.net/issues/5) — blocked: network-admission
- **service-publishing** — the guide for publishing service and resource records — [#7](https://github.com/automate-the-things/letstrust.net/issues/7) — open
- **network-status** — the public network status, a gate before stage 1 — [#8](https://github.com/automate-the-things/letstrust.net/issues/8) — open
- **p2p-mode** — a tenant's control plane in a cell on network nodes — [#32](https://github.com/automate-the-things/letstrust.net/issues/32) — open
- **hybrid-mode** — a self-run deployment that publishes to the network — [#33](https://github.com/automate-the-things/letstrust.net/issues/33) — open

## Dependencies

- Upstream: go-trusted-platform's SDK (named re-export set) and the generic platform and library rows the network's rows name.
- Upstream: the company website, which launches before network-site.
- Downstream: none.
