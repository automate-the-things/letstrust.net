# letstrust.net roadmap

> **Status: REFERENCE** · Scope: the whole repository · Last verified: 2026-12-10
> [docs/SPEC.md](docs/SPEC.md) specifies what this file orders; the two agree feature for feature.

## Mission

The free P2P tier of the trusted platform: a network of attested hosting providers and services.
This repository holds the network: its code, built on the trusted platform's SDK, its design pages, its operation, its onboarding guides and its public site.

## Milestones

- Dev complete: every planned row shipped on a test deployment.

## Complete

## Now

## Next

## Later

Rows run in build-order phases; rows inside a phase run in parallel once what they depend on ships.

- **network-site** — the public explainer site, after the company website launches and with the owner's go — [#4](https://github.com/automate-the-things/letstrust.net/issues/4) — open
### Phase 0: Foundation

- **design-pages** — the network's design pages in this repository's docs/ — [#11](https://github.com/automate-the-things/letstrust.net/issues/11) — open
- **network-environments** — test and production networks and the DNS names, decided by the owner with the coordinator — [#12](https://github.com/automate-the-things/letstrust.net/issues/12) — blocked: the owner's decision
- **signed-objects** — the signed envelope, schemas and object types — [#34](https://github.com/automate-the-things/letstrust.net/issues/34) — blocked: sdk-signed-envelopes
- **network-genesis** — the genesis document and its ceremony — [#35](https://github.com/automate-the-things/letstrust.net/issues/35) — blocked: signed-objects
- **network-log-entries** — the network's entries on the transparency log — [#16](https://github.com/automate-the-things/letstrust.net/issues/16) — blocked: signed-objects, sdk-transparency-log, log-cosigning
- **governed-lists** — the governed lists as pure functions of the log — [#36](https://github.com/automate-the-things/letstrust.net/issues/36) — blocked: network-log-entries
- **network-node-agent** — the network agent as a platform plugin unit — [#37](https://github.com/automate-the-things/letstrust.net/issues/37) — blocked: sdk-quic-transport, plugin-host-for-agent

### Phase 1: Admission, trust-root set, voting core

- **network-admission** — accounts, operators and nodes admitted on a hardware root used once — [#15](https://github.com/automate-the-things/letstrust.net/issues/15) — blocked: network-log-entries, trust-root-set, sdk-attestation-appraisal
- **trust-root-set** — the network trust-root set, seeded at genesis — [#38](https://github.com/automate-the-things/letstrust.net/issues/38) — blocked: network-genesis, governed-lists, sdk-trust-roots, trust-root-list-sync
- **ballots** — the voting component's ballots, votes and tally — [#39](https://github.com/automate-the-things/letstrust.net/issues/39) — blocked: network-log-entries, governed-lists
- **ballot-rules** — electorates and weights — [#40](https://github.com/automate-the-things/letstrust.net/issues/40) — blocked: ballots, network-admission
- **ballot-effects** — effect hooks applied once per outcome — [#41](https://github.com/automate-the-things/letstrust.net/issues/41) — blocked: ballots, governed-lists
- **ballot-anti-abuse** — sponsorship and eligibility limits on ballots — [#42](https://github.com/automate-the-things/letstrust.net/issues/42) — blocked: ballot-rules
- **capability-records** — Verifier-signed records of what a node can do — [#17](https://github.com/automate-the-things/letstrust.net/issues/17) — blocked: signed-objects, network-admission, sdk-attestation-appraisal
- **verifier-admission** — admitted Verifiers and the independence rule — [#21](https://github.com/automate-the-things/letstrust.net/issues/21) — blocked: ballot-effects, network-log-entries
- **roles** — rule roles and seat roles — [#55](https://github.com/automate-the-things/letstrust.net/issues/55) — blocked: governed-lists, capability-records, ballot-effects

### Phase 2: Trust-root governance, directory, ingress defences

- **trust-root-voting** — operators vote a trust root in or out — [#43](https://github.com/automate-the-things/letstrust.net/issues/43) — blocked: trust-root-set, ballot-anti-abuse, ballot-effects
- **trust-root-emergency** — the security council's quarantine, ratified by vote — [#44](https://github.com/automate-the-things/letstrust.net/issues/44) — blocked: trust-root-set, ballots
- **trust-root-effects** — nodes chained to a quarantined or removed root are suspended — [#45](https://github.com/automate-the-things/letstrust.net/issues/45) — blocked: trust-root-set, network-admission
- **network-directory** — signed records found by key, envelope checked by every directory node — [#14](https://github.com/automate-the-things/letstrust.net/issues/14) — blocked: network-node-agent, network-admission
- **directory-hardening** — eclipse resistance for the directory — [#46](https://github.com/automate-the-things/letstrust.net/issues/46) — blocked: network-directory
- **ingress-address-validation** — QUIC address validation on anycast listeners — [#47](https://github.com/automate-the-things/letstrust.net/issues/47) — blocked: network-node-agent, sdk-quic-transport
- **pre-auth-limits** — pre-authentication limits per source and prefix — [#48](https://github.com/automate-the-things/letstrust.net/issues/48) — blocked: network-node-agent, plugin-listener-rate-limit
- **identity-quotas** — proof of admission and quotas on every write — [#49](https://github.com/automate-the-things/letstrust.net/issues/49) — blocked: network-directory
- **reflection-guard** — network nodes never amplify toward a third party — [#50](https://github.com/automate-the-things/letstrust.net/issues/50) — blocked: network-node-agent

### Phase 3: Publication, usage, probes

- **published-records** — service and resource records published to the network — [#23](https://github.com/automate-the-things/letstrust.net/issues/23) — blocked: network-directory, identity-quotas
- **manifest-publication** — countersigned manifest heads in the directory — [#22](https://github.com/automate-the-things/letstrust.net/issues/22) — blocked: network-directory, verifier-admission, sdk-manifest-policy
- **usage-records** — usage both parties can prove — [#25](https://github.com/automate-the-things/letstrust.net/issues/25) — blocked: capability-records, sdk-verifiable-log, network-log-entries
- **probes** — probes by randomly assigned probers of other operators — [#51](https://github.com/automate-the-things/letstrust.net/issues/51) — blocked: roles, network-log-entries, reflection-guard

### Phase 4: Reputation, roles, search, shedding

- **reputation-score** — per-epoch scores from logged evidence — [#52](https://github.com/automate-the-things/letstrust.net/issues/52) — blocked: probes, usage-records, network-admission, ballots
- **score-snapshots** — signed score snapshots anyone recomputes — [#53](https://github.com/automate-the-things/letstrust.net/issues/53) — blocked: reputation-score, roles
- **reputation-anti-gaming** — bounds on self-dealing and collusion — [#54](https://github.com/automate-the-things/letstrust.net/issues/54) — blocked: reputation-score
- **reputation-gates** — what the score gates — [#56](https://github.com/automate-the-things/letstrust.net/issues/56) — blocked: reputation-score, roles
- **reputation-appeals** — delisting and appeal — [#57](https://github.com/automate-the-things/letstrust.net/issues/57) — blocked: ballot-effects, reputation-score
- **reputation-privacy** — disclosure levels for score data — [#58](https://github.com/automate-the-things/letstrust.net/issues/58) — blocked: score-snapshots
- **network-search** — search by what is proven, returning signed records — [#24](https://github.com/automate-the-things/letstrust.net/issues/24) — blocked: published-records, manifest-publication, score-snapshots, sdk-manifest-policy
- **workload-host-role** — the rule for hosting another party's units — [#20](https://github.com/automate-the-things/letstrust.net/issues/20) — blocked: roles, reputation-gates, capability-records
- **load-shedding** — priority-ordered shedding under load — [#59](https://github.com/automate-the-things/letstrust.net/issues/59) — blocked: identity-quotas, score-snapshots
- **attack-signals** — signed rate hints between gateways — [#60](https://github.com/automate-the-things/letstrust.net/issues/60) — blocked: pre-auth-limits, roles

### Phase 5: Hosting, marketplace, ingress

- **cross-provider-placement** — services spread over independent providers — [#26](https://github.com/automate-the-things/letstrust.net/issues/26) — blocked: workload-host-role, sdk-key-release
- **hosted-offerings** — offerings consumed only on the consumer's own appraisal — [#27](https://github.com/automate-the-things/letstrust.net/issues/27) — blocked: workload-host-role, manifest-publication, sdk-key-release
- **plugin-marketplace** — signed plugin listings on the network — [#28](https://github.com/automate-the-things/letstrust.net/issues/28) — blocked: network-search
- **provider-onboarding** — a hosting provider's single apply — [#29](https://github.com/automate-the-things/letstrust.net/issues/29) — blocked: network-admission, capability-records
- **site-referral** — signed referral from anycast to a site — [#61](https://github.com/automate-the-things/letstrust.net/issues/61) — blocked: signed-objects, roles
- **anycast-ingress** — the network's anycast entry on the platform's origination feature — [#30](https://github.com/automate-the-things/letstrust.net/issues/30) — blocked: anycast-origination, roles, site-referral

### Phase 6: Funded features without money

- **projects** — projects registered for funded work — [#62](https://github.com/automate-the-things/letstrust.net/issues/62) — blocked: ballot-rules
- **feature-proposals** — feature proposals with testable acceptance — [#63](https://github.com/automate-the-things/letstrust.net/issues/63) — blocked: projects, identity-quotas
- **feature-pledges** — pledges as declared intent — [#64](https://github.com/automate-the-things/letstrust.net/issues/64) — blocked: feature-proposals, ballot-effects
- **work-claims** — developers claim proposals — [#65](https://github.com/automate-the-things/letstrust.net/issues/65) — blocked: feature-proposals, reputation-gates
- **feature-acceptance** — maintainers accept a delivery, funders may block — [#66](https://github.com/automate-the-things/letstrust.net/issues/66) — blocked: work-claims, ballot-rules
- **feature-disputes** — two-house dispute ballots — [#67](https://github.com/automate-the-things/letstrust.net/issues/67) — blocked: feature-acceptance

### Phase 7: Funded features with money (blocked: payment and legal decision)

- **payment-service** — funded-feature money held and moved by a third-party payment service — no issue yet — blocked: the owner's payment and legal decision
- **feature-payouts** — payout instructions on a final acceptance — no issue yet — blocked: the owner's payment and legal decision
- **pledge-refunds** — refunds through the payment service — no issue yet — blocked: the owner's payment and legal decision

### Phase 8: Stages, modes and the whole network

- **launch-stages** — capabilities offered only as the governed lists allow — [#31](https://github.com/automate-the-things/letstrust.net/issues/31) — blocked: roles, trust-root-voting, governed-lists
- **hybrid-mode** — a self-run deployment that publishes to the network — [#33](https://github.com/automate-the-things/letstrust.net/issues/33) — blocked: network-admission, published-records, workload-host-role
- **network** — the two-operator run of the whole network — [#13](https://github.com/automate-the-things/letstrust.net/issues/13) — blocked: hybrid-mode, cross-provider-placement, trust-root-voting, score-snapshots, feature-acceptance, anycast-ingress, load-shedding

## Future

- **network-operations** — runbooks for the company-run roles at stages 0 and 1, the genesis ceremony and the rehearsals — [#9](https://github.com/automate-the-things/letstrust.net/issues/9) — blocked: network-environments
- **operator-onboarding** — the operator guide and terms for invited operators at stage 0 — [#6](https://github.com/automate-the-things/letstrust.net/issues/6) — blocked: network-admission
- **tenant-onboarding** — the tenant guide from first contact to enrolled devices — [#5](https://github.com/automate-the-things/letstrust.net/issues/5) — blocked: network-admission
- **service-publishing** — the guide for publishing service and resource records — [#7](https://github.com/automate-the-things/letstrust.net/issues/7) — open
- **network-status** — the public network status, a gate before stage 1 — [#8](https://github.com/automate-the-things/letstrust.net/issues/8) — open
- **p2p-mode** — a tenant's control plane in a cell on network nodes — [#32](https://github.com/automate-the-things/letstrust.net/issues/32) — blocked: hybrid-mode
- **content-distribution** — content distribution over the network — [#68](https://github.com/automate-the-things/letstrust.net/issues/68) — open

## Dependencies

- Upstream: go-trusted-platform's SDK (named re-export set) and these generic rows in lower projects, each worded for every deployment: go-trusted-platform `sdk-signed-envelopes`, `sdk-transparency-log`, `sdk-quic-transport` and `plugin-host-for-agent` (phase 0); `sdk-attestation-appraisal`, `sdk-trust-roots` and `sdk-webauthn-assertion` (phase 1); `plugin-listener-rate-limit` (phase 2); `sdk-verifiable-log` and `sdk-manifest-policy` (phase 3); `sdk-key-release` and `anycast-origination` (phase 5); go-xkms `trust-root-list-sync` (phase 1); go-qrdb `log-cosigning` (phase 0).
- Upstream: the company website, which launches before network-site.
- Downstream: none.
