# letstrust.net roadmap

> **Status: REFERENCE** · Scope: the whole repository · Last verified: 2026-12-10
> [docs/SPEC.md](docs/SPEC.md) specifies what this file orders; the two agree feature for feature.

## Mission

The free P2P tier of the trusted platform: a network of attested hosting providers and services.
This repository holds the network: its code, built on the trusted platform's SDK, its design pages, its operation, its onboarding guides and its public site.

## Milestones

- Dev complete: every planned row shipped on a test deployment; the rows marked externally blocked built to their seam and passing their conformance tests.

## Complete

## Now

## Next

## Later

Rows run in build-order phases; rows inside a phase run in parallel once what they depend on ships. A row whose lower dependency has not shipped is built against its seam with a conformance double; its acceptance runs when the dependency ships.

### Phase 0: Foundation

- **design-pages** — the network's design pages in this repository's docs/ — [#11](https://github.com/automate-the-things/letstrust.net/issues/11) — blocked: p2p-docs-pointer
- **network-environments** — test and production networks and the DNS names, decided by the owner with the maintainers — [#12](https://github.com/automate-the-things/letstrust.net/issues/12) — Dev complete, externally blocked: the owner's decision on networks and DNS names
- **signed-objects** — the signed envelope, schemas and object types — [#34](https://github.com/automate-the-things/letstrust.net/issues/34) — blocked: sdk-signed-envelopes
- **network-genesis** — the genesis document and its ceremony — [#35](https://github.com/automate-the-things/letstrust.net/issues/35) — blocked: signed-objects, sdk-signed-envelopes, sdk-multisig-ca, multisig-ca, slh-dsa-suite
- **network-log-entries** — the network's entries on the transparency log — [#16](https://github.com/automate-the-things/letstrust.net/issues/16) — blocked: signed-objects, sdk-transparency-log, log-cosigning
- **governed-lists** — the governed lists as pure functions of the log — [#36](https://github.com/automate-the-things/letstrust.net/issues/36) — blocked: network-log-entries
- **network-node-agent** — the network agent as a platform plugin unit — [#37](https://github.com/automate-the-things/letstrust.net/issues/37) — blocked: sdk-quic-transport, plugin-host-for-agent

### Phase 1: Admission, classes, trust-root set, roles, voting core, resource registry

- **network-admission** — accounts, operators and nodes admitted on a hardware root used once — [#15](https://github.com/automate-the-things/letstrust.net/issues/15) — blocked: network-log-entries, trust-root-set, sdk-attestation-appraisal, sdk-signed-envelopes, sdk-multisig-ca, multisig-ca, sdk-enroll-01, enroll-01-evidence, tpm-composite-identity
- **trust-root-set** — the network trust-root set, seeded at genesis — [#38](https://github.com/automate-the-things/letstrust.net/issues/38) — blocked: network-genesis, governed-lists, sdk-trust-roots, trust-root-list-sync
- **ballots** — the voting component's ballots, votes and tally — [#39](https://github.com/automate-the-things/letstrust.net/issues/39) — blocked: network-log-entries, governed-lists, sdk-webauthn-assertion
- **ballot-rules** — electorates and weights — [#40](https://github.com/automate-the-things/letstrust.net/issues/40) — blocked: ballots, network-admission
- **ballot-effects** — effect hooks applied once per outcome — [#41](https://github.com/automate-the-things/letstrust.net/issues/41) — blocked: ballots, governed-lists
- **ballot-anti-abuse** — sponsorship and eligibility limits on ballots — [#42](https://github.com/automate-the-things/letstrust.net/issues/42) — blocked: ballot-rules
- **capability-records** — Verifier-signed records of what a node can do — [#17](https://github.com/automate-the-things/letstrust.net/issues/17) — blocked: signed-objects, network-admission, sdk-attestation-appraisal
- **verifier-admission** — admitted Verifiers and the independence rule — [#21](https://github.com/automate-the-things/letstrust.net/issues/21) — blocked: ballot-effects, network-log-entries
- **roles** — rule roles and seat roles — [#55](https://github.com/automate-the-things/letstrust.net/issues/55) — blocked: governed-lists, capability-records, ballot-effects
- **computing-classes** — trusted and confidential computing classes from the capability record — no issue yet — blocked: capability-records, sdk-attestation-appraisal, cca-evidence; Dev complete, externally blocked: hardware acceptance on TDX and Arm CCA machines; complete on recorded evidence and fixtures until then
- **resource-class-registry** — the governed registry of resource classes — no issue yet — blocked: governed-lists

### Phase 2: Trust-root governance, network CA, directory, ingress defences

- **trust-root-voting** — operators vote a trust root in or out — [#43](https://github.com/automate-the-things/letstrust.net/issues/43) — blocked: trust-root-set, ballot-anti-abuse, ballot-effects
- **trust-root-emergency** — the security council's quarantine, ratified by vote — [#44](https://github.com/automate-the-things/letstrust.net/issues/44) — blocked: trust-root-set, ballots, roles, ballot-rules
- **trust-root-effects** — nodes chained to a quarantined or removed root are suspended — [#45](https://github.com/automate-the-things/letstrust.net/issues/45) — blocked: trust-root-set, network-admission
- **network-directory** — signed records found by key, envelope checked by every directory node — [#14](https://github.com/automate-the-things/letstrust.net/issues/14) — blocked: network-node-agent, network-admission
- **directory-hardening** — eclipse resistance for the directory — [#46](https://github.com/automate-the-things/letstrust.net/issues/46) — blocked: network-directory
- **ingress-address-validation** — QUIC address validation on anycast listeners — [#47](https://github.com/automate-the-things/letstrust.net/issues/47) — blocked: network-node-agent, sdk-quic-transport
- **pre-auth-limits** — pre-authentication limits per source and prefix — [#48](https://github.com/automate-the-things/letstrust.net/issues/48) — blocked: network-node-agent, sdk-quic-transport
- **identity-quotas** — proof of admission and quotas on every write — [#49](https://github.com/automate-the-things/letstrust.net/issues/49) — blocked: network-directory
- **reflection-guard** — network nodes never amplify toward a third party — [#50](https://github.com/automate-the-things/letstrust.net/issues/50) — blocked: network-node-agent
- **network-ca** — the CA-issuer seats' key lifecycle on seat change — no issue yet — blocked: multisig-ca, sdk-multisig-ca, roles, ballot-effects, network-log-entries

### Phase 3: Offers, capacity proofs, metering, publication, usage, probes, trusted-service publication

- **published-records** — service and resource records published to the network — [#23](https://github.com/automate-the-things/letstrust.net/issues/23) — blocked: network-directory, identity-quotas, sdk-service-registry
- **manifest-publication** — countersigned manifest heads in the directory — [#22](https://github.com/automate-the-things/letstrust.net/issues/22) — blocked: network-directory, verifier-admission, sdk-manifest-policy, sdk-manifest-endpoint
- **usage-records** — usage both parties can prove — [#25](https://github.com/automate-the-things/letstrust.net/issues/25) — blocked: capability-records, sdk-verifiable-log, network-log-entries, sdk-plugin-catalog
- **probes** — probes by randomly assigned probers of other operators — [#51](https://github.com/automate-the-things/letstrust.net/issues/51) — blocked: roles, network-log-entries, reflection-guard, sdk-manifest-endpoint
- **gpu-classes** — GPU classes in the capability record — no issue yet — blocked: computing-classes, gpu-evidence, gpu-assignment; Dev complete, externally blocked: hardware acceptance of `gpu-confidential` on a confidential-computing-capable GPU; complete on recorded evidence until then
- **offer-records** — signed offer records per node and resource class — no issue yet — blocked: resource-class-registry, capability-records, network-directory
- **capacity-proofs** — capacity proven per resource class — no issue yet — blocked: offer-records, probes, storage-offering, sdk-units
- **resource-metering** — every allocation metered by usage records in its class — no issue yet — blocked: usage-records, resource-class-registry, tenant-traffic-metering, tenant-resource-metering
- **storage-offering** — object and block storage offered to other members — no issue yet — blocked: offer-records, sdk-placement
- **network-offering** — bandwidth, public ingress and addresses offered — no issue yet — blocked: offer-records, tenant-traffic-metering, sdk-gateway-routes
- **trusted-service-publication** — trusted services published with their identity and claims — no issue yet — blocked: manifest-publication, published-records, sdk-units
- **block-leases** — secure-storage blocks under expiring signed leases — no issue yet — blocked: signed-objects, storage-offering, sdk-secure-storage, measured-erasure-claim

### Phase 4: Reputation, posture search, hosting roles, contribution rule, peering agreements, shedding

- **reputation-score** — per-epoch scores from logged evidence — [#52](https://github.com/automate-the-things/letstrust.net/issues/52) — blocked: probes, usage-records, network-admission, ballots
- **score-snapshots** — signed score snapshots anyone recomputes — [#53](https://github.com/automate-the-things/letstrust.net/issues/53) — blocked: reputation-score, roles
- **reputation-anti-gaming** — bounds on self-dealing and collusion — [#54](https://github.com/automate-the-things/letstrust.net/issues/54) — blocked: reputation-score
- **reputation-gates** — what the score gates — [#56](https://github.com/automate-the-things/letstrust.net/issues/56) — blocked: reputation-score, roles
- **reputation-appeals** — delisting and appeal — [#57](https://github.com/automate-the-things/letstrust.net/issues/57) — blocked: ballot-effects, reputation-score
- **reputation-privacy** — disclosure levels for score data — [#58](https://github.com/automate-the-things/letstrust.net/issues/58) — blocked: score-snapshots
- **network-search** — search by what is proven, returning signed records — [#24](https://github.com/automate-the-things/letstrust.net/issues/24) — blocked: published-records, manifest-publication, score-snapshots, sdk-manifest-policy, offer-records
- **load-shedding** — priority-ordered shedding under load — [#59](https://github.com/automate-the-things/letstrust.net/issues/59) — blocked: identity-quotas, score-snapshots
- **attack-signals** — signed rate hints between gateways — [#60](https://github.com/automate-the-things/letstrust.net/issues/60) — blocked: pre-auth-limits, roles, sdk-quic-transport
- **trusted-host-role** — the trusted-host role and its hosting rules — no issue yet — blocked: roles, reputation-gates, computing-classes
- **confidential-host-role** — the confidential-host role and its hosting rules — no issue yet — blocked: roles, reputation-gates, computing-classes
- **compute-offering** — VM and container capacity offered by computing class — no issue yet — blocked: offer-records, trusted-host-role, confidential-host-role, tenant-resource-metering
- **gpu-offering** — GPUs offered by class and model — no issue yet — blocked: offer-records, gpu-classes, compute-offering, tenant-resource-metering; Dev complete, externally blocked: hardware acceptance of confidential GPU placement on a confidential-computing-capable GPU; complete on recorded evidence until then
- **barter-arrangement** — contribution balances derived from countersigned usage — no issue yet — blocked: resource-metering, reputation-anti-gaming
- **contribution-rule** — offered capacity at least the governed multiple of consumption — no issue yet — blocked: capacity-proofs, resource-metering, barter-arrangement
- **contribution-enforcement** — new allocations refused to a group short of the rule — no issue yet — blocked: contribution-rule, ballot-effects
- **contribution-allowance** — a per-class allowance that needs no offer — no issue yet — blocked: contribution-rule, reputation-gates
- **class-substitution** — surplus in one class covering part of another — no issue yet — blocked: contribution-rule
- **peering-agreements** — signed peering agreements between two members — no issue yet — blocked: ballot-rules, requirement-profiles, sdk-webauthn-assertion
- **requirement-profiles** — signed requirement profiles over proven claims — no issue yet — blocked: sdk-manifest-policy, network-search
- **trusted-service-catalogue** — the catalogue of running trusted services — no issue yet — blocked: trusted-service-publication, network-search, score-snapshots
- **cell-host-role** — the cell-host role for P2P cell replicas — no issue yet — blocked: confidential-host-role

### Phase 5: Replication and failover, cells, secure storage, trusted-service consumption, hosting, marketplace, ingress

- **cross-provider-placement** — services spread over independent providers — [#26](https://github.com/automate-the-things/letstrust.net/issues/26) — blocked: confidential-host-role, sdk-key-release, storage-offering, sdk-node-tunnels
- **hosted-offerings** — offerings consumed only on the consumer's own appraisal — [#27](https://github.com/automate-the-things/letstrust.net/issues/27) — blocked: confidential-host-role, trusted-host-role, manifest-publication, sdk-key-release, sdk-plugin-catalog
- **plugin-marketplace** — signed plugin listings on the network — [#28](https://github.com/automate-the-things/letstrust.net/issues/28) — blocked: network-search, sdk-plugin-catalog
- **provider-onboarding** — a hosting provider's single apply — [#29](https://github.com/automate-the-things/letstrust.net/issues/29) — blocked: network-admission, capability-records
- **site-referral** — signed referral from anycast to a site — [#61](https://github.com/automate-the-things/letstrust.net/issues/61) — blocked: signed-objects, roles, network-node-agent, network-directory, network-ca
- **anycast-ingress** — the network's anycast entry on the platform's origination feature — [#30](https://github.com/automate-the-things/letstrust.net/issues/30) — blocked: anycast-origination, roles, site-referral, network-environments
- **p2p-mode** — a tenant's control plane in a cell on network nodes — [#32](https://github.com/automate-the-things/letstrust.net/issues/32) — blocked: cell-host-role, cell-placement, cell-keys, published-records, site-referral
- **content-distribution** — content distribution over the network — [#68](https://github.com/automate-the-things/letstrust.net/issues/68) — blocked: storage-offering, network-offering
- **data-replication** — data replicated to a peer as ciphertext — no issue yet — blocked: peering-agreements, sdk-replication, async-replica, sdk-key-release
- **service-replication** — trusted services kept warm at a peer site — no issue yet — blocked: peering-agreements, trusted-service-publication, sdk-units
- **service-failover** — failover on a logged decision, with fencing — no issue yet — blocked: service-replication, data-replication, failover-fencing, sdk-replication, probes
- **failover-drills** — logged failover and failback drills — no issue yet — blocked: service-failover
- **peering-posture-suspension** — replication suspended when a peer stops qualifying — no issue yet — blocked: data-replication, continuous-compliance
- **peering-termination** — data returned or erasure proven at term end — no issue yet — blocked: data-replication, sdk-key-release, measured-erasure-claim
- **continuous-compliance** — every profile-bound use re-evaluated at each checkpoint — no issue yet — blocked: requirement-profiles, compute-offering
- **trusted-service-consumption** — trusted services used only after the consumer's own appraisal — no issue yet — blocked: trusted-service-catalogue, sdk-key-release
- **trusted-service-metering** — trusted-service use metered per consumer — no issue yet — blocked: trusted-service-consumption, resource-metering
- **cell-placement** — cell replicas spread over independent operators and sites — no issue yet — blocked: cell-host-role, sdk-placement, ephemeral-replica-join, sdk-tenant-cells
- **cell-keys** — cell keys released only on fresh appraisal — no issue yet — blocked: cell-placement, sdk-key-release
- **cell-migration** — moving between Local, Hybrid and P2P — no issue yet — blocked: p2p-mode, tenant-export-import, sdk-tenant-cells
- **dispersal-placement** — fragments placed so no party holds a threshold — no issue yet — blocked: storage-offering, sdk-secure-storage, block-leases
- **anonymous-storage-capabilities** — unlinkable tokens for anonymous storage — no issue yet — blocked: anonymous-tokens, sdk-anonymous-tokens, contribution-rule, roles
- **oblivious-relay** — secure-storage traffic through a relay of another group — no issue yet — blocked: network-offering, reflection-guard
- **secure-storage-proofs** — retrievability challenges on leased blocks — no issue yet — blocked: probes, block-leases, sdk-secure-storage
- **secure-storage-repair** — repair of lost fragments within the placement limits — no issue yet — blocked: secure-storage-proofs, dispersal-placement, sdk-secure-storage
- **manifest-backup** — the owner's manifest backup, never in the clear on the network — no issue yet — blocked: sdk-secure-storage, peering-agreements, sdk-secret-sharing
- **secure-storage-metering** — secure storage counted at raw size — no issue yet — blocked: anonymous-storage-capabilities, resource-metering
- **secure-storage-operation** — the member's secure put and get — no issue yet — blocked: dispersal-placement, anonymous-storage-capabilities, oblivious-relay, secure-storage-repair, manifest-backup, secure-storage-metering, sdk-secure-storage

### Phase 6: Funded features

- **projects** — projects registered for funded work — [#62](https://github.com/automate-the-things/letstrust.net/issues/62) — blocked: ballot-rules
- **feature-proposals** — feature proposals with testable acceptance — [#63](https://github.com/automate-the-things/letstrust.net/issues/63) — blocked: projects, identity-quotas
- **feature-pledges** — pledges as declared intent — [#64](https://github.com/automate-the-things/letstrust.net/issues/64) — blocked: feature-proposals, ballot-effects, sdk-webauthn-assertion
- **work-claims** — developers claim proposals — [#65](https://github.com/automate-the-things/letstrust.net/issues/65) — blocked: feature-proposals, reputation-gates
- **feature-acceptance** — maintainers accept a delivery, funders may block — [#66](https://github.com/automate-the-things/letstrust.net/issues/66) — blocked: work-claims, ballot-rules, feature-pledges, ballot-effects
- **feature-disputes** — two-house dispute ballots — [#67](https://github.com/automate-the-things/letstrust.net/issues/67) — blocked: feature-acceptance

### Phase 7: Payment seam: premium, payouts, refunds (built to the seam; Dev complete, externally blocked)

- **payment-service** — the payment service seam and its conformance double — no issue yet — blocked: feature-pledges; Dev complete, externally blocked: a contracted payment service and its terms; built and proven against the seam's conformance double
- **feature-payouts** — payout instructions on a final acceptance — no issue yet — blocked: payment-service, feature-acceptance, feature-disputes; Dev complete, externally blocked: a contracted payment service and its terms; built and proven against the seam's conformance double
- **pledge-refunds** — refunds through the payment service — no issue yet — blocked: payment-service, work-claims; Dev complete, externally blocked: a contracted payment service and its terms; built and proven against the seam's conformance double
- **premium-arrangement** — premium paid to a provider under its terms — no issue yet — blocked: payment-service, resource-metering; Dev complete, externally blocked: a contracted payment service and the provider and consumer terms; built and proven against the seam's conformance double

### Phase 8: Rollout order, Hybrid mode, guides and operations, the whole network

- **launch-stages** — capabilities offered only as the governed lists allow — [#31](https://github.com/automate-the-things/letstrust.net/issues/31) — blocked: roles, trust-root-voting, governed-lists, anycast-ingress, payment-service
- **hybrid-mode** — a self-run deployment that publishes to the network — [#33](https://github.com/automate-the-things/letstrust.net/issues/33) — blocked: network-admission, published-records, confidential-host-role
- **network-site** — the public explainer site — [#4](https://github.com/automate-the-things/letstrust.net/issues/4) — blocked: launch-stages; Dev complete, externally blocked: the company website's launch and the owner's go
- **tenant-onboarding** — the tenant (consumer) guide — [#5](https://github.com/automate-the-things/letstrust.net/issues/5) — blocked: network-admission, anycast-ingress, p2p-mode, cell-keys; Dev complete, externally blocked: the published consumer and acceptable-use terms
- **operator-onboarding** — the operator (provider) guide and terms — [#6](https://github.com/automate-the-things/letstrust.net/issues/6) — blocked: network-admission, roles, provider-onboarding; Dev complete, externally blocked: the published operator terms
- **service-publishing** — the service publisher guide — [#7](https://github.com/automate-the-things/letstrust.net/issues/7) — blocked: published-records, network-search
- **network-status** — the public network status — [#8](https://github.com/automate-the-things/letstrust.net/issues/8) — blocked: network-log-entries, launch-stages, roles
- **network-operations** — running the network through every stage; its genesis ceremony runbook starts in phase 0 — [#9](https://github.com/automate-the-things/letstrust.net/issues/9) — blocked: network-environments, network-genesis, launch-stages, node-image-release
- **node-image-release** — reproducible, signed node images and their rollout — no issue yet — blocked: network-node-agent, ballot-effects, governed-lists
- **launch-load-tests** — the enrolment storm and load test at the first limits — no issue yet — blocked: load-shedding, capacity-proofs, network-admission, pre-auth-limits
- **network** — the two-operator run of the whole network — [#13](https://github.com/automate-the-things/letstrust.net/issues/13) — blocked: hybrid-mode, cross-provider-placement, trust-root-voting, score-snapshots, feature-acceptance, anycast-ingress, load-shedding, contribution-enforcement, failover-drills, p2p-mode, continuous-compliance, premium-arrangement, feature-payouts, secure-storage-operation, node-image-release, launch-load-tests

## Future

## Dependencies

- Upstream: go-trusted-platform's SDK (named re-export set) and generic rows in lower projects, each worded for every deployment and filed in its owning project. Phase 0 needs go-trusted-platform `sdk-signed-envelopes`, `sdk-transparency-log`, `sdk-quic-transport`, `sdk-multisig-ca`, `plugin-host-for-agent` and `p2p-docs-pointer`, go-qrdb `log-cosigning` and go-xkms `multisig-ca` and `slh-dsa-suite`; phase 1 needs go-trusted-platform `sdk-attestation-appraisal`, `sdk-trust-roots`, `sdk-webauthn-assertion` and `sdk-enroll-01`, and go-xkms `trust-root-list-sync`, `cca-evidence`, `enroll-01-evidence` and `tpm-composite-identity`; later phases need the rest (placement, replication with async replica and fencing, tenant cells, traffic and resource metering, units, the manifest endpoint, the service registry, the plugin catalogue, node tunnels and gateway routes, key release, secret sharing, the measured erasure claim, manifest policy, verifiable logs, secure storage and its dispersal, anonymous tokens, GPU evidence and assignment, anycast origination), each named in the blocker of the row that uses it.
- Upstream: the company website, which launches before network-site.
- Downstream: none.
