# letstrust.net roadmap

> **Status: REFERENCE** · Scope: the whole repository · Last verified: 2026-12-23
> [docs/SPEC.md](docs/SPEC.md) specifies what this file orders; the two agree feature for feature.

## Mission

A free peer-to-peer network that federates trusted platforms: each member's site is an isolated cell that runs workloads and hosts trusted services for the others.
This repository is the home of the network: its code, to be built on the trusted platform's SDK, its design pages, its operation, its onboarding guides and its public site.

## Milestones

- Dev complete: every planned row shipped on a test deployment; the rows marked externally blocked built to their seam and passing their conformance tests.

## Complete

## Now

- **design-pages** — the network's design pages in this repository's docs/ — [#11](https://github.com/automate-the-things/letstrust.net/issues/11) — blocked: p2p-docs-pointer
- **docs-match-main** — the documentation says what main does today — [#72](https://github.com/automate-the-things/letstrust.net/issues/72)

## Next

## Later

Rows run in build-order phases; rows inside a phase run in parallel once what they depend on ships. A row whose lower dependency has not shipped is built against its seam with a conformance double; its acceptance runs when the dependency ships. A blocker with a part in brackets waits for that part of the row only, not for the whole row.

### Phase 0: Foundation

- **network-environments** — test and production networks and the DNS names, decided by the owner with the maintainers — [#12](https://github.com/automate-the-things/letstrust.net/issues/12) — Dev complete, externally blocked: the owner's decision on networks and DNS names
- **signed-objects** — the signed envelope, schemas and object types — [#34](https://github.com/automate-the-things/letstrust.net/issues/34) — blocked: sdk-signed-envelopes
- **network-genesis** — the genesis document and its ceremony — [#35](https://github.com/automate-the-things/letstrust.net/issues/35) — blocked: signed-objects, sdk-signed-envelopes, sdk-threshold-ca, frost-threshold-ca, ca-merkle-batch, slh-dsa-suite, sdk-transparency-log, log-cosigning
- **network-log-entries** — the network's entries on the transparency log — [#16](https://github.com/automate-the-things/letstrust.net/issues/16) — blocked: signed-objects, sdk-transparency-log, log-cosigning
- **governed-lists** — the governed lists as pure functions of the log — [#36](https://github.com/automate-the-things/letstrust.net/issues/36) — blocked: network-log-entries, network-genesis, network-node-agent (its plugin unit)
- **network-node-agent** — the network agent as a platform plugin unit — [#37](https://github.com/automate-the-things/letstrust.net/issues/37) — blocked: sdk-quic-transport, plugin-host-for-agent

### Phase 1: Admission, classes, trust-root set, roles and pools, the network CA, voting core, resource registry, typed errors

- **network-admission** — accounts, operators and nodes admitted on a hardware root used once — [#15](https://github.com/automate-the-things/letstrust.net/issues/15) — blocked: network-log-entries, trust-root-set, sdk-attestation-appraisal, sdk-signed-envelopes, sdk-threshold-ca, frost-threshold-ca, ca-merkle-batch, sdk-enroll-01, enroll-01-evidence, tpm-composite-identity, governed-lists, network-genesis, network-node-agent (its transport and plugin unit), sdk-webauthn-assertion, sdk-trust-roots, sdk-quic-transport, cca-evidence
- **trust-root-set** — the network trust-root set, seeded at genesis — [#38](https://github.com/automate-the-things/letstrust.net/issues/38) — blocked: network-genesis, governed-lists, sdk-trust-roots, trust-root-list-sync, sdk-attestation-appraisal, network-node-agent
- **ballots** — the voting component's ballots, votes and tally — [#39](https://github.com/automate-the-things/letstrust.net/issues/39) — blocked: network-log-entries, governed-lists, sdk-webauthn-assertion
- **ballot-rules** — electorates and weights — [#40](https://github.com/automate-the-things/letstrust.net/issues/40) — blocked: ballots, network-admission
- **ballot-effects** — effect hooks applied once per outcome — [#41](https://github.com/automate-the-things/letstrust.net/issues/41) — blocked: ballots, governed-lists
- **ballot-anti-abuse** — sponsorship and eligibility limits on ballots — [#42](https://github.com/automate-the-things/letstrust.net/issues/42) — blocked: ballot-rules, reputation-score
- **ballot-commit-reveal** — commit-then-reveal votes for the `members` kinds — no issue yet — blocked: ballots
- **governed-bounds** — bounds on every governed value and the invariants no ballot crosses — no issue yet — blocked: ballot-effects
- **capability-records** — Verifier-signed records of what a node can do — [#17](https://github.com/automate-the-things/letstrust.net/issues/17) — blocked: signed-objects, network-admission, sdk-attestation-appraisal
- **verifier-admission** — admitted Verifiers and the independence rule — [#21](https://github.com/automate-the-things/letstrust.net/issues/21) — blocked: ballot-effects, network-log-entries, pool-selection, capability-records, pool-failover, pool-monitoring, network-directory, trust-root-set
- **roles** — rule roles, pool roles and the elected council — [#55](https://github.com/automate-the-things/letstrust.net/issues/55) — blocked: governed-lists, capability-records, ballot-effects
- **pool-selection** — percentage-sized pools drawn by VRF under the diversity caps, tenure and term limits — no issue yet — blocked: roles, network-log-entries, governed-lists, sdk-vrf
- **pool-failover** — standby sets, health, promotion, recovery levels and the emergency pool change — no issue yet — blocked: pool-selection
- **log-sequencer** — the log pool and its VRF-drawn sequencer committee — no issue yet — blocked: sdk-transparency-log, log-cosigning, pool-selection, log-sequencer-rotation
- **network-ca** — the CA pool's threshold keys: DKG, hourly rotation, refresh, reshare and recovery — no issue yet — blocked: frost-threshold-ca, ca-merkle-batch, sdk-threshold-ca, roles, pool-selection, pool-failover, network-log-entries
- **computing-classes** — trusted and confidential computing classes from the capability record — no issue yet — blocked: capability-records, sdk-attestation-appraisal, cca-evidence; Dev complete, externally blocked: hardware acceptance on TDX and Arm CCA machines; complete on recorded evidence and fixtures until then
- **resource-class-registry** — the governed registry of resource classes — no issue yet — blocked: governed-lists
- **typed-errors** — the typed error envelope and the code registry — no issue yet — blocked: network-node-agent, sdk-typed-errors

### Phase 2: Trust-root governance, directory, ingress defences, partitions, clocks and scale

- **trust-root-voting** — operators vote a trust root in or out — [#43](https://github.com/automate-the-things/letstrust.net/issues/43) — blocked: trust-root-set, ballot-anti-abuse, ballot-effects, ballot-rules, signed-objects, governed-lists, network-genesis
- **trust-root-emergency** — the security council's quarantine, ratified by vote — [#44](https://github.com/automate-the-things/letstrust.net/issues/44) — blocked: trust-root-set, ballots, roles, ballot-rules, signed-objects, network-genesis, governed-lists, ballot-anti-abuse, ballot-effects, checkpoint-cadence, sdk-signed-envelopes, slh-dsa-suite, sdk-trust-roots, sdk-broadcast
- **trust-root-effects** — nodes chained to a quarantined or removed root are suspended — [#45](https://github.com/automate-the-things/letstrust.net/issues/45) — blocked: trust-root-set, network-admission, sdk-attestation-appraisal, roles, capability-records, ballot-effects, trust-root-voting, trust-root-emergency
- **admission-alarm** — admission spikes per trust root, manufacturer and model, and the admission pause — no issue yet — blocked: network-admission, pool-selection, trust-root-emergency
- **network-directory** — signed records found by key, envelope checked by every directory node — [#14](https://github.com/automate-the-things/letstrust.net/issues/14) — blocked: network-node-agent (its plugin unit), network-admission, signed-objects (the directory schemas), network-log-entries (its entry reader), governed-lists (its log source), network-genesis (its key-set chain), capability-records (its record checks)
- **directory-hardening** — eclipse resistance for the directory — [#46](https://github.com/automate-the-things/letstrust.net/issues/46) — blocked: network-directory, roles, network-admission (its admission registry), capability-records (its placement labels), governed-lists (its log source)
- **directory-scale** — the directory at a billion nodes: flat, then two-level by region — no issue yet — blocked: network-directory, directory-hardening
- **ingress-address-validation** — QUIC address validation on anycast listeners — [#47](https://github.com/automate-the-things/letstrust.net/issues/47) — blocked: network-node-agent, sdk-quic-transport
- **pre-auth-limits** — pre-authentication limits per source and prefix — [#48](https://github.com/automate-the-things/letstrust.net/issues/48) — blocked: network-node-agent, sdk-quic-transport, sdk-client-puzzle, governed-lists, ingress-address-validation, source-scoring (the score a limit reads)
- **source-scoring** — per-source scores that shape limits and puzzles — no issue yet — blocked: pre-auth-limits, sdk-source-score
- **identity-quotas** — proof of admission and quotas on every write — [#49](https://github.com/automate-the-things/letstrust.net/issues/49) — blocked: network-directory, network-admission (its account fold), network-log-entries (its envelope entries), governed-lists (its log source), ballot-anti-abuse (its limits on open ballots), log-sequencer, score-snapshots
- **request-cost** — request cost units within each group's quota — no issue yet — blocked: identity-quotas
- **reflection-guard** — network nodes never amplify toward a third party — [#50](https://github.com/automate-the-things/letstrust.net/issues/50) — blocked: network-node-agent, network-directory (its signer rules), network-admission (its admission registry), signed-objects (the envelope), governed-lists (its log source)
- **transport-paths** — direct paths, relays, broadcast and timeouts — no issue yet — blocked: network-node-agent, sdk-quic-transport, sdk-quic-relay, sdk-broadcast
- **clock-rule** — NTS time sync and skew limits — no issue yet — blocked: network-node-agent, sdk-time-sync
- **checkpoint-cadence** — 60-second checkpoints, staleness marks and the revocation bound — no issue yet — blocked: network-log-entries, transport-paths
- **network-partitions** — partition states, minority rules and heal — no issue yet — blocked: network-log-entries, checkpoint-cadence, directory-hardening
- **log-scaling** — log tiers: batch entries, archive and signed fold, regional logs — no issue yet — blocked: network-log-entries, log-sequencer, log-batch-entries, log-regional-anchor, log-archive
- **light-identity** — devices without qualifying attestation as light nodes — no issue yet — blocked: network-admission, pre-auth-limits, identity-quotas

### Phase 3: Offers and terms, capacity proofs, metering, publication, usage, probes, pool monitoring, node names, hardware replacement, trusted-service publication

- **published-records** — service and resource records published to the network — [#23](https://github.com/automate-the-things/letstrust.net/issues/23) — blocked: network-directory, identity-quotas, sdk-service-registry, signed-objects (the directory schemas), network-log-entries (its entry kinds), network-admission (its admission registry), network-node-agent (its plugin unit), plugin-host-for-agent
- **node-names** — one DNS name per admitted node — no issue yet — blocked: network-directory, network-environments
- **dns-records** — signed DNS records in the directory — no issue yet — blocked: node-names, published-records (its put and log append)
- **manifest-publication** — countersigned manifest heads in the directory — [#22](https://github.com/automate-the-things/letstrust.net/issues/22) — blocked: network-directory, verifier-admission, sdk-manifest-policy, sdk-manifest-endpoint, network-admission (its admission registry), network-log-entries (its entry reader), signed-objects (several signers on one object), governed-lists (its log source), network-node-agent (its plugin unit), ballot-effects (its effect schemas), sdk-signed-envelopes, sdk-transparency-log
- **usage-records** — usage both parties can prove — [#25](https://github.com/automate-the-things/letstrust.net/issues/25) — blocked: capability-records, sdk-verifiable-log, network-log-entries, sdk-plugin-catalog, signed-objects (several signers on one object), network-admission (its admission registry), governed-lists (its log source), network-node-agent (its transport and plugin unit)
- **probes** — probes by randomly assigned probers of other operators — [#51](https://github.com/automate-the-things/letstrust.net/issues/51) — blocked: roles (its rule checks and role source), network-log-entries, reflection-guard, sdk-manifest-endpoint, network-directory (its envelope check and signer rules), network-admission (its admission registry), capability-records (its record model), signed-objects (the reputation schemas), governed-lists (its log source), network-node-agent (its plugin unit)
- **pool-monitoring** — duty metrics and pool alarms — no issue yet — blocked: pool-selection, probes
- **gpu-classes** — GPU classes in the capability record — no issue yet — blocked: computing-classes, gpu-evidence, gpu-assignment; Dev complete, externally blocked: hardware acceptance of `gpu-confidential` on a confidential-computing-capable GPU; complete on recorded evidence until then
- **offer-records** — signed offer records per node and resource class — no issue yet — blocked: resource-class-registry, capability-records, network-directory
- **offer-terms** — terms in force for every allocation — no issue yet — blocked: offer-records, sdk-manifest-policy
- **capacity-proofs** — capacity proven per resource class — no issue yet — blocked: offer-records, probes, storage-offering, sdk-units
- **resource-metering** — every allocation metered by usage records in its class — no issue yet — blocked: usage-records, resource-class-registry, tenant-traffic-metering, tenant-resource-metering
- **storage-offering** — object and block storage offered to other members — no issue yet — blocked: offer-records, sdk-placement
- **network-offering** — bandwidth, public ingress and addresses offered — no issue yet — blocked: offer-records, tenant-traffic-metering, sdk-gateway-routes
- **trusted-service-publication** — trusted services published with their identity and claims — no issue yet — blocked: manifest-publication, published-records, sdk-units
- **block-leases** — secure-storage blocks under expiring signed leases — no issue yet — blocked: signed-objects, storage-offering, sdk-secure-storage, measured-erasure-claim
- **hardware-replacement** — a failed node replaced by a logged migration — no issue yet — blocked: network-admission, offer-records, block-leases

### Phase 4: Reputation, disputes, service levels, posture search, hosting roles, contribution rule, peering agreements, shedding, agents and light nodes

- **reputation-score** — per-epoch scores from logged evidence — [#52](https://github.com/automate-the-things/letstrust.net/issues/52) — blocked: probes, usage-records, network-admission, ballots, capability-records (its current record), trust-root-effects (its node states read from the log)
- **score-snapshots** — signed score snapshots anyone recomputes — [#53](https://github.com/automate-the-things/letstrust.net/issues/53) — blocked: reputation-score, roles, pool-selection (its roster), reputation-anti-gaming (its bans)
- **reputation-anti-gaming** — bounds on self-dealing and collusion — [#54](https://github.com/automate-the-things/letstrust.net/issues/54) — blocked: reputation-score, network-admission (its shared-holder facts), usage-records (its chain rules), roles (its custody check)
- **reputation-gates** — what the score gates — [#56](https://github.com/automate-the-things/letstrust.net/issues/56) — blocked: reputation-score, roles, score-snapshots, ballot-rules, identity-quotas, ballot-anti-abuse
- **reputation-appeals** — delisting and appeal — [#57](https://github.com/automate-the-things/letstrust.net/issues/57) — blocked: ballot-effects, reputation-score, ballot-commit-reveal
- **reputation-privacy** — disclosure levels for score data — [#58](https://github.com/automate-the-things/letstrust.net/issues/58) — blocked: score-snapshots, probes (its raw results), usage-records (its epoch summary), network-admission (its admission registry), network-node-agent (its plugin unit), pre-auth-limits (its agent gate)
- **dispute-filing** — dispute filings with attested, witnessed evidence — no issue yet — blocked: reputation-score, usage-records, network-log-entries
- **dispute-panels** — commit-reveal panel draw from the panel pool — no issue yet — blocked: dispute-filing, roles, reputation-gates, sdk-vrf
- **dispute-verdicts** — panel verdicts and penalty weights — no issue yet — blocked: dispute-panels, sdk-webauthn-assertion, reputation-score
- **dispute-appeals** — one appeal and escalation to ballots — no issue yet — blocked: dispute-verdicts, ballot-effects, reputation-appeals
- **dispute-abuse** — false-accusation and panel-conduct penalties — no issue yet — blocked: dispute-verdicts, reputation-anti-gaming
- **dispute-assistant** — the measured triage assistant — no issue yet — blocked: dispute-verdicts, governed-lists, sdk-units
- **service-level-terms** — probe-measured service levels with automatic `sla-breach` results — no issue yet — blocked: offer-terms, probes, reputation-score
- **network-search** — search by what is proven, returning signed records — [#24](https://github.com/automate-the-things/letstrust.net/issues/24) — blocked: published-records (its put and log append), manifest-publication, score-snapshots, sdk-manifest-policy, offer-records, service-level-terms, capability-records, probes, roles, reputation-appeals (its delisting state), plugin-host-for-agent
- **client-eligibility** — who may consume an offer or service — no issue yet — blocked: offer-terms, network-search, reputation-score
- **acceptance-window** — usage provisional until its acceptance window closes — no issue yet — blocked: usage-records, service-level-terms, dispute-filing
- **load-shedding** — priority-ordered shedding under load — [#59](https://github.com/automate-the-things/letstrust.net/issues/59) — blocked: identity-quotas, score-snapshots (for its acceptance), network-directory (its lookups and puts), network-admission (its admission registry), network-log-entries (its entry reader), governed-lists (its value list), network-node-agent (its transport), ingress-address-validation (its agent listeners), pre-auth-limits (its agent gate), roles (its role source)
- **light-limits** — the `light` quota tier and its scrutiny levels — no issue yet — blocked: light-identity, identity-quotas, load-shedding
- **light-penalties** — the light penalty ladder — no issue yet — blocked: light-limits, trust-root-voting
- **attack-signals** — signed rate hints between gateways — [#60](https://github.com/automate-the-things/letstrust.net/issues/60) — blocked: pre-auth-limits, roles, sdk-quic-transport, pool-selection
- **trusted-host-role** — the trusted-host role and its hosting rules — no issue yet — blocked: roles, reputation-gates, computing-classes
- **confidential-host-role** — the confidential-host role and its hosting rules — [#20](https://github.com/automate-the-things/letstrust.net/issues/20) — blocked: roles, reputation-gates, computing-classes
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
- **agent-identity** — agent certificates bound to the host node and its measurement — no issue yet — blocked: network-node-agent, network-admission, plugin-host-for-agent
- **agent-scopes** — agent scopes and what an agent never signs — no issue yet — blocked: agent-identity, network-admission
- **agent-audit** — agent rate limits, audit records and anomaly suspension — no issue yet — blocked: agent-identity, identity-quotas, network-log-entries
- **agent-revocation** — agent suspension and revocation — no issue yet — blocked: agent-identity, identity-quotas, network-log-entries

### Phase 5: Replication and failover, cells, secure storage, trusted-service consumption, hosting, marketplace, ingress, gateway pool, DNS, browser gateway, agents, federation

- **cross-provider-placement** — services spread over independent providers — [#26](https://github.com/automate-the-things/letstrust.net/issues/26) — blocked: confidential-host-role, sdk-key-release, sdk-node-tunnels, compute-offering, sdk-placement, sdk-attestation-appraisal, requirement-profiles, offer-records, capability-records, roles
- **hosted-offerings** — offerings consumed only on the consumer's own appraisal — [#27](https://github.com/automate-the-things/letstrust.net/issues/27) — blocked: confidential-host-role, trusted-host-role, manifest-publication, sdk-key-release, sdk-plugin-catalog, trusted-service-publication, usage-records, capability-records (its current record), cross-provider-placement (its node appraisal check), governed-lists (its log source), network-node-agent (its plugin unit), roles (its role source), sdk-units, sdk-attestation-appraisal, sdk-manifest-policy, sdk-manifest-endpoint
- **plugin-marketplace** — signed plugin listings on the network — [#28](https://github.com/automate-the-things/letstrust.net/issues/28) — blocked: network-search, sdk-plugin-catalog, published-records, network-directory, network-log-entries, custom-domains, plugin-host-for-agent
- **provider-onboarding** — a hosting provider's single apply — [#29](https://github.com/automate-the-things/letstrust.net/issues/29) — blocked: network-admission, capability-records, network-directory (its signer rules), network-node-agent (its plugin unit), operator-onboarding (its test version of the terms)
- **gateway-pool** — percentage-sized regional gateway pools, client choice, canaries and drain — no issue yet — blocked: pool-selection, roles, probes, site-referral (its referral object and seat-certificate check)
- **site-referral** — signed referral from anycast to a site — [#61](https://github.com/automate-the-things/letstrust.net/issues/61) — blocked: signed-objects, roles, network-node-agent, network-directory, network-ca, gateway-pool (for its run on a test network)
- **anycast-ingress** — the network's anycast entry on the platform's origination feature — [#30](https://github.com/automate-the-things/letstrust.net/issues/30) — blocked: anycast-origination, roles, site-referral (its site choice and gateway answer), signed-objects, governed-lists, network-node-agent, ingress-address-validation
- **node-relay** — nodes behind NAT reached by hole punching or relays — no issue yet — blocked: transport-paths, sdk-quic-relay
- **gateway-dns** — authoritative DNS for the network zone on the anycast address — no issue yet — blocked: anycast-ingress, dns-records, reflection-guard, authoritative-dns
- **custom-domains** — the domain proof and delegation — no issue yet — blocked: gateway-dns, probes, sdk-domain-proof
- **dns-signing** — DNSSEC under a threshold KSK held by the CA pool — no issue yet — blocked: gateway-dns, network-ca, frost-dnssec-ksk
- **browser-gateway** — the HTTPS and WebSocket API on gateway pool members — no issue yet — blocked: anycast-ingress, site-referral, network-search, sdk-webauthn-assertion, sdk-web-gateway
- **client-rate-limits** — rate limits per client class on the gateway API and native clients — no issue yet — blocked: browser-gateway, load-shedding, identity-quotas
- **p2p-mode** — a tenant's control plane in a cell on network nodes — [#32](https://github.com/automate-the-things/letstrust.net/issues/32) — blocked: cell-host-role, cell-placement, cell-keys, site-referral, network-directory, network-admission, launch-stages (its stage check), network-node-agent, pre-auth-limits, reflection-guard, sdk-tenant-cells, sdk-attestation-appraisal, sdk-webauthn-assertion, sdk-quic-transport
- **content-distribution** — content distribution over the network — [#68](https://github.com/automate-the-things/letstrust.net/issues/68) — blocked: storage-offering, storage-profiles, offer-records, resource-metering, usage-records, probes, network-directory, published-records, cross-provider-placement, reflection-guard, launch-stages (its stage check), sdk-placement, sdk-quic-transport
- **data-replication** — data replicated to a peer as ciphertext — no issue yet — blocked: peering-agreements, sdk-replication, async-replica, sdk-key-release
- **service-replication** — trusted services kept warm at a peer site — no issue yet — blocked: peering-agreements, trusted-service-publication, sdk-units
- **service-failover** — failover on a logged decision, with fencing — no issue yet — blocked: service-replication, data-replication, failover-fencing, sdk-replication, probes
- **failover-drills** — logged failover and failback drills — no issue yet — blocked: service-failover
- **peering-posture-suspension** — replication suspended when a peer stops qualifying — no issue yet — blocked: data-replication, continuous-compliance
- **peering-termination** — data returned or erasure proven at term end — no issue yet — blocked: data-replication, sdk-key-release, measured-erasure-claim
- **continuous-compliance** — every profile-bound use re-evaluated at each checkpoint — no issue yet — blocked: requirement-profiles, compute-offering
- **trusted-service-consumption** — trusted services used only after the consumer's own appraisal — no issue yet — blocked: trusted-service-catalogue, sdk-key-release, client-eligibility
- **trusted-service-metering** — trusted-service use metered per consumer — no issue yet — blocked: trusted-service-consumption, resource-metering
- **cell-placement** — cell replicas spread over independent operators and sites — no issue yet — blocked: cell-host-role, sdk-placement, ephemeral-replica-join, sdk-tenant-cells
- **cell-keys** — cell keys released only on fresh appraisal — no issue yet — blocked: cell-placement, sdk-key-release
- **cell-migration** — moving between Local, Hybrid and P2P — no issue yet — blocked: p2p-mode, tenant-export-import, sdk-tenant-cells
- **dispersal-placement** — fragments placed so no party holds a threshold — no issue yet — blocked: storage-offering, sdk-secure-storage, block-leases
- **anonymous-storage-capabilities** — unlinkable tokens for anonymous storage — no issue yet — blocked: anonymous-tokens, sdk-anonymous-tokens, contribution-rule, roles
- **oblivious-relay** — secure-storage traffic through a relay of another group — no issue yet — blocked: network-offering, reflection-guard
- **secure-storage-proofs** — retrievability challenges on leased blocks — no issue yet — blocked: probes, block-leases, sdk-secure-storage
- **secure-storage-repair** — repair of lost fragments within the placement limits — no issue yet — blocked: secure-storage-proofs, dispersal-placement, sdk-secure-storage
- **storage-profiles** — named and custom storage profiles — no issue yet — blocked: dispersal-placement, sdk-secure-storage
- **storage-region-spread** — at most `n − k` fragments per region or ASN — no issue yet — blocked: dispersal-placement, sdk-placement
- **fragment-rotation** — fragments moved to new providers each rotation period — no issue yet — blocked: storage-profiles, secure-storage-repair, oblivious-relay, measured-erasure-claim
- **storage-scrub** — provider, data-holder and prober scrubs and the recovery order — no issue yet — blocked: secure-storage-proofs, manifest-backup, retrievability-proofs, scrub
- **manifest-backup** — the owner's manifest backup, never in the clear on the network — no issue yet — blocked: sdk-secure-storage, peering-agreements, sdk-secret-sharing
- **secure-storage-metering** — secure storage counted at raw size — no issue yet — blocked: anonymous-storage-capabilities, resource-metering
- **secure-storage-operation** — the member's secure put and get — no issue yet — blocked: dispersal-placement, anonymous-storage-capabilities, oblivious-relay, secure-storage-repair, manifest-backup, secure-storage-metering, sdk-secure-storage, storage-profiles, storage-scrub
- **agent-collaboration** — agent listings, rooms, tasks and engagements — no issue yet — blocked: agent-scopes, network-search, agent-revocation
- **agent-mcp** — the network agent's Model Context Protocol interface — no issue yet — blocked: agent-scopes, plugin-host-for-agent
- **org-identity** — organization identity and the organization cap — no issue yet — blocked: custom-domains, roles
- **federation-agreements** — federation agreements with constrained cross-certificates — no issue yet — blocked: org-identity, network-ca
- **federated-sso** — organization identity providers under an `sso` agreement — no issue yet — blocked: federation-agreements, sdk-federated-sso

### Phase 6: Funded features

- **projects** — projects registered for funded work — [#62](https://github.com/automate-the-things/letstrust.net/issues/62) — blocked: ballot-rules (its maintainers electorate), signed-objects (the funding schemas), governed-lists (its log source)
- **feature-proposals** — feature proposals with testable acceptance — [#63](https://github.com/automate-the-things/letstrust.net/issues/63) — blocked: projects, identity-quotas, signed-objects, governed-lists, network-log-entries, network-admission, log-sequencer
- **feature-pledges** — pledges as declared intent — [#64](https://github.com/automate-the-things/letstrust.net/issues/64) — blocked: feature-proposals, ballot-effects, sdk-webauthn-assertion, signed-objects, network-log-entries, governed-lists, network-admission, projects, ballots, ballot-rules, ballot-anti-abuse, identity-quotas, log-sequencer
- **work-claims** — developers claim proposals — [#65](https://github.com/automate-the-things/letstrust.net/issues/65) — blocked: feature-proposals, reputation-gates, signed-objects, governed-lists, network-log-entries, network-admission, reputation-score, score-snapshots, identity-quotas, log-sequencer
- **feature-acceptance** — maintainers accept a delivery, funders may block — [#66](https://github.com/automate-the-things/letstrust.net/issues/66) — blocked: work-claims, ballot-rules, feature-pledges, ballot-effects, signed-objects, network-log-entries, governed-lists, network-admission, projects, feature-proposals, ballots, ballot-anti-abuse, identity-quotas, reputation-score, score-snapshots, log-sequencer
- **feature-disputes** — two-house dispute ballots — [#67](https://github.com/automate-the-things/letstrust.net/issues/67) — blocked: feature-acceptance, signed-objects, network-log-entries, governed-lists, network-admission, projects, feature-pledges, ballots, ballot-rules, ballot-effects, ballot-anti-abuse, reputation-score, log-sequencer

### Phase 7: Payment seam: premium, payouts, refunds (built to the seam; Dev complete, externally blocked)

- **payment-service** — the payment service seam and its conformance double — no issue yet — blocked: feature-pledges; Dev complete, externally blocked: a contracted payment service and its terms; built and proven against the seam's conformance double
- **feature-payouts** — payout instructions on a final acceptance — no issue yet — blocked: payment-service, feature-acceptance, feature-disputes; Dev complete, externally blocked: a contracted payment service and its terms; built and proven against the seam's conformance double
- **pledge-refunds** — refunds through the payment service — no issue yet — blocked: payment-service, work-claims; Dev complete, externally blocked: a contracted payment service and its terms; built and proven against the seam's conformance double
- **premium-arrangement** — premium paid to a provider under its terms — no issue yet — blocked: payment-service, resource-metering, acceptance-window; Dev complete, externally blocked: a contracted payment service and the provider and consumer terms; built and proven against the seam's conformance double

### Phase 8: Rollout order, bootstrap phases, Hybrid mode, guides and operations, image fast path, browser extension, the whole network

- **launch-stages** — capabilities offered only as the governed lists allow — [#31](https://github.com/automate-the-things/letstrust.net/issues/31) — blocked: roles, trust-root-voting, governed-lists, anycast-ingress, payment-service, bootstrap-phases, independent-cosigners, pool-selection, directory-scale, ballot-effects, network-genesis, storage-offering, peering-agreements, p2p-mode, content-distribution
- **bootstrap-phases** — bootstrap phases by node count and each pool's growth from bootstrap holders — no issue yet — blocked: network-genesis, pool-selection
- **independent-cosigners** — co-signers of other related groups hold more than `n − t` seats — no issue yet — blocked: pool-selection, network-log-entries
- **hybrid-mode** — a self-run deployment that publishes to the network — [#33](https://github.com/automate-the-things/letstrust.net/issues/33) — blocked: network-admission, published-records, network-search, network-node-agent, network-directory, roles, launch-stages (its stage check)
- **network-site** — the public explainer site — [#4](https://github.com/automate-the-things/letstrust.net/issues/4) — blocked: launch-stages (its stage check), network-status (its page and output check), signed-objects; Dev complete, externally blocked: the company website's launch and the owner's go
- **tenant-onboarding** — the tenant (consumer) guide — [#5](https://github.com/automate-the-things/letstrust.net/issues/5) — blocked: network-admission, anycast-ingress, p2p-mode, cell-keys, browser-gateway, operator-onboarding (its guide walker and the place of the terms), site-referral; Dev complete, externally blocked: the published consumer and acceptable-use terms
- **operator-onboarding** — the operator (provider) guide and terms; a test version of the terms comes first, and this guide holds the account and terms steps — [#6](https://github.com/automate-the-things/letstrust.net/issues/6) — blocked: network-admission, roles (its role registry and role source), provider-onboarding; Dev complete, externally blocked: the published operator terms
- **service-publishing** — the service publisher guide — [#7](https://github.com/automate-the-things/letstrust.net/issues/7) — blocked: published-records, network-search, operator-onboarding (its guide walker), network-directory, hybrid-mode (its leave order), identity-quotas (its limits table), reputation-appeals (its delisting state)
- **network-status** — the public network status — [#8](https://github.com/automate-the-things/letstrust.net/issues/8) — blocked: network-log-entries, launch-stages (its stage source), roles, network-genesis, governed-lists, signed-objects, network-node-agent
- **network-operations** — running the network through every stage; its genesis ceremony runbook starts in phase 0 and has no blocker — [#9](https://github.com/automate-the-things/letstrust.net/issues/9) — blocked: network-environments, network-genesis, launch-stages (its gate records), node-image-release
- **node-image-release** — reproducible, signed node images and their rollout — no issue yet — blocked: network-node-agent, ballot-effects, governed-lists
- **measurement-fast-path** — the council's measurement quarantine and the fast add of a fixed image — no issue yet — blocked: trust-root-emergency, ballot-effects, node-image-release
- **browser-extension** — the browser extension that verifies every answer — no issue yet — blocked: browser-gateway, node-image-release
- **launch-load-tests** — the enrolment storm and load test at the first limits — no issue yet — blocked: load-shedding, capacity-proofs, network-admission, pre-auth-limits
- **network** — the two-operator run of the whole network — [#13](https://github.com/automate-the-things/letstrust.net/issues/13) — blocked: hybrid-mode, cross-provider-placement, trust-root-voting, score-snapshots, feature-acceptance, anycast-ingress, load-shedding, contribution-enforcement, failover-drills, p2p-mode, continuous-compliance, premium-arrangement, feature-payouts, secure-storage-operation, node-image-release, launch-load-tests, independent-cosigners, dispute-appeals, dns-signing, browser-extension, agent-revocation, requirement-profiles, trusted-service-consumption, contribution-allowance, network-environments

## Future

## Dependencies

- Upstream: go-trusted-platform's SDK (named re-export set) and generic rows in lower projects, each worded for every deployment and filed in its owning project. Phase 0 needs go-trusted-platform `sdk-signed-envelopes`, `sdk-transparency-log`, `sdk-quic-transport`, `sdk-threshold-ca`, `plugin-host-for-agent` and `p2p-docs-pointer`, go-qrdb `log-cosigning` and go-xkms `frost-threshold-ca`, `ca-merkle-batch` and `slh-dsa-suite`; phase 1 needs go-trusted-platform `sdk-attestation-appraisal`, `sdk-trust-roots`, `sdk-webauthn-assertion`, `sdk-enroll-01`, `sdk-vrf` and `sdk-typed-errors`, go-xkms `trust-root-list-sync`, `cca-evidence`, `enroll-01-evidence`, `tpm-composite-identity` and `ecvrf`, and go-qrdb `log-sequencer-rotation`; phase 2 needs go-trusted-platform `sdk-client-puzzle`, `sdk-source-score`, `sdk-time-sync`, `sdk-quic-relay` and `sdk-broadcast`, and go-qrdb `log-batch-entries`, `log-regional-anchor` and `log-archive`; later phases need the rest (placement, replication with async replica and fencing, tenant cells, traffic and resource metering, units, the manifest endpoint, the service registry, the plugin catalogue, node tunnels and gateway routes, key release, secret sharing, the measured erasure claim, manifest policy, verifiable logs, secure storage and its dispersal and scrub, anonymous tokens, GPU evidence and assignment, anycast origination, authoritative DNS and the threshold DNSSEC key, the web gateway, federated sign-on), each named in the blocker of the row that uses it.
- Upstream: the company website, which launches before network-site.
- Downstream: none.
