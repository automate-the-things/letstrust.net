# letstrust.net — Trusted services

> **Status: NORMATIVE** · Scope: rows `trusted-service-publication`, `trusted-service-catalogue`, `trusted-service-consumption`, `trusted-service-metering`, `hosted-offerings`, `trusted-service-terms`
> Conflicts with this document are defects. Fix them here first.

---

## 1. What a trusted service is

A trusted service is a unit of the platform's unit primitive whose:

- **policy is signed** (the native descriptor with its policy documents:
  egress, mounts, admission, isolation class);
- **launch is measured** (image, configuration, policy and descriptor
  digests in the node's launch register, shown in its manifest);
- **keys are released on evidence** (the service's keys come from the
  owner's key service only after an appraisal of the node and the launch
  measurement against the owner's policy);
- **manifest is served** at its endpoint and listed with a countersignature
  from an admitted Verifier of another operator ([claims.md](claims.md) §4).

It runs in a computing class ([computing-classes.md](computing-classes.md)):
`confidential` by default; `trusted` only when its owner and its consumers
accept the operator in the trusted base.

## 2. Kinds

| Kind | Who runs it | Example |
|---|---|---|
| Own service | A tenant on its own or rented capacity | A tenant's API running on a provider's confidential node |
| Hosted offering | A provider, as a platform service plugin offered to consumers | A managed database, a signing service |
| Network service | The network's own roles | Directory, Verifier, probe |

Hosted offerings are the platform's plugin services published to the
network: the plugin host, packaging, conformance and revocation are the
platform's; listing, search, consumption rules and metering are the
network's.

## 3. Lifecycle on the network

| Step | What happens | Page |
|---|---|---|
| Publish | A `service-record` with the service identity, endpoints, serving nodes, the computing class, the digest of its manifest head (the head carries the countersignature and the log receipt), and its terms: `terms_ref`, `client_eligibility` and `sla` (§5). Its expiry follows the directory's maximum for the kind, and its owner renews it before then | [directory.md](directory.md) §2 |
| Upgrade | A new signed policy and image digest is published as a new `service-record` sequence. Standbys are upgraded first and keep the previous measurement until the primary switches; a standby's launch measurement is checked for equality with the primary's per record sequence | [peering.md](peering.md) §3 |
| Discover | Posture search over the manifest claims | [posture-search.md](posture-search.md) |
| Consume | The consumer's own Verifier appraises the serving node before it is chosen, and the node and the launch measurement again before the first key release; the session is bound to the manifest; the consumer's keys (if any) are released bound to both | [claims.md](claims.md) |
| Replicate | Under a peering agreement, to standby units at a peer site | [peering.md](peering.md) |
| Meter | Usage records per consumer, with the service's registered usage dimensions | [resource-offering.md](resource-offering.md) §5 |
| Withdraw | The record expires or its owner withdraws it with a tombstone ([directory.md](directory.md) §3); a failed verdict or a delisting removes it from search at the checkpoint that shows it | [reputation.md](reputation.md) §8 |

## 4. Catalogue

The catalogue is the search index's view of trusted services: one entry per
service identity, with its kind, computing class, the proven claims of its
manifest at the reader's disclosure level, its peering state (`replicated`,
`untested`, `degraded`), its operator's score and its arrangements (barter,
premium). Plugin listings ([posture-search.md](posture-search.md) §6) are the
packages; catalogue entries are running services. An entry also shows the
service's eligibility tier or predicate, its service-level terms and its
`sla-breach` record over the reputation window (§5), so a consumer can search
on them ([posture-search.md](posture-search.md) §1).

## 5. Terms, eligibility and service level

A trusted service states its terms in its `service-record` with the same
three fields as a resource offer, and the same rules apply to it.

| Field | Rules | Page |
|---|---|---|
| `terms_ref` | Digest of the service owner's signed terms document; the terms in force for a consumer are those of the record sequence its session was bound to; weakening changes wait for the terms notice period | [resource-offering.md](resource-offering.md) §6a |
| `client_eligibility` | Who may call the service: a predicate over the caller's proven claims or a preset tier, enforced `strict` or with a grace window; checked when a session opens and at each checkpoint; a refused caller gets `client-not-eligible` with the failed paths | [resource-offering.md](resource-offering.md) §6b |
| `sla` | Probe-measured availability, latency and throughput of the service's endpoints, plus declared maintenance; breaches become logged `sla-breach` entries with automatic reputation and re-placement results | [resource-offering.md](resource-offering.md) §6c |

- **Probes.** For a service with an `sla`, the assigned probers also call its
  registered health operation from the stated regions, so availability and
  latency are measured at the service, not only at the node that hosts it
  ([reputation.md](reputation.md) §4).
- **Whose score.** A breach counts against the service owner's
  `trusted-service` score, and against the hosting provider's score only
  when the node's own probes failed in the same epoch.
- **Re-placement.** For an own service or a hosted offering with standbys, two
  breaches of one term within 7 epochs make its owner's agent move the
  primary to a standby that meets the terms ([peering.md](peering.md) §3); a
  consumer may stop using the service at once with no effect on its own
  score.
- **Acceptance window.** Usage of the service counts towards served credit
  and usage reputation only after the acceptance window
  ([resource-offering.md](resource-offering.md) §6d).
- **Disputes.** Results, quality and terms that a probe cannot measure are
  settled through [disputes.md](disputes.md); a provider appeals an
  `sla-breach` there too, within the appeal window
  ([disputes.md](disputes.md) §3.1, §13).
