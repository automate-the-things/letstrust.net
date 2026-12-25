# letstrust.net — Posture search and continuous compliance

> **Status: NORMATIVE** · Scope: rows `network-search`, `requirement-profiles`, `continuous-compliance`, `plugin-marketplace`
> Conflicts with this document are defects. Fix them here first.
> A member states its security posture requirements once, finds the providers, offers and services that meet them on proven claims only, verifies the result itself, and keeps the requirement enforced for as long as it uses what it found. Predicates are evaluated with the stack's manifest filter and policy evaluator through the platform SDK; the index is this repository's.

---

## 1. What is searchable

| Record | Holds |
|---|---|
| `offer-record` with its capability record | A node's offered resource classes, proven capacity, computing class, key custody, site, region, ASN and jurisdiction, and its terms reference, client eligibility and service-level terms ([resource-offering.md](resource-offering.md) §2, §6a–§6c) |
| Probe results and `sla-breach` entries | Delivered quality per node and service (availability, latency, throughput, capacity proofs) and each offer's breach record, from the logged `probe-batch` roots ([reputation.md](reputation.md) §4) |
| `service-record` with its manifest head | A trusted service and every manifest claim at the asker's disclosure level ([trusted-services.md](trusted-services.md)) |
| `plugin-listing` | A plugin package from a verified publisher (§6) |
| Peering state | Whether a provider accepts peering, and the drill state of agreements the asker is party to |

Tenant-private registry records are never published and never searchable.
The index is derived from directory records and rebuilt at any time. The
index learns record keys from `record-published` log entries, and those of
capability records from `capability-digest` entries, and fetches each
record by key; rebuilding replays the log from any checkpoint. Drill state is
evaluated by the asker's own client from its agreements and the logged
`failover-drill` entries, never by the index and never sent to it.

## 2. The requirement language

A requirement is the manifest filter document (a predicate is `path op value`
with `all`, `any`, `none` quantifiers), the same document used as a placement
constraint, a peering placement profile and a call policy. Paths cover:

| Requirement | Path examples | Proven as |
|---|---|---|
| Hardware root class | `platform.class`, `platform.root.vendor` | `measured` |
| Computing class | `platform.confidential_class`, `workload.class` | `measured` |
| Key custody | `keys[*].storage` (`tpm`, `hsm`, `secure-element`, `cloud-kms`), `keys[*].locality`, `keys[*].provider` | `measured` or `endorsed`; `keys[*].provider` `endorsed` (by the cloud) or `declared` |
| Validated key provider | `keys[*].validations[*]` (`scheme == fips-140-3`, `status == active`, `certificate`) | `endorsed` (the validation authority) with the module binding's own class |
| Firmware and measured boot | `boot.secure_boot`, `boot.firmware.patch_age_days`, `os.ima.enforcing`, `node_image.governed` | `measured` |
| Jurisdiction and site | `operator.jurisdiction`, `node.site`, `node.region` | `declared`, or `endorsed` by a cloud; contradictions with measured region flagged |
| Certifications | `certifications[*]` (scheme, certificate, status) | `endorsed` |
| Reputation | `operator.score >= 0.8` | `verified` (from the counted snapshot) |
| Replication | `peering.accepts`, `peering.sites`, `peering.drill_state` | `verified` (from logged agreements and drills) |
| Capacity | `offer.storage.object.proven >= 2TB` | `verified` (capacity proofs) |
| Network location | `node.asn`, `node.region` | `declared`; contradictions with probe-measured paths flagged |
| Service-level terms | `offer.sla.availability >= 0.999`, `service.sla.latency.eu <= 50ms` | `declared` (the provider's commitment) |
| Delivered quality | `node.probe.availability_30 >= 0.999`, `node.probe.latency_p95.eu <= 50ms`, `service.probe.availability_30` | `verified` (median of assigned probers over the last 30 epochs) |
| Breach record | `offer.sla_breaches_30 == 0`, `offer.sla_breaches_30[latency] <= 1` | `verified` (logged `sla-breach` entries, net of appeals upheld) |
| Eligibility | `eligible_for_me` | Evaluated by the asker's own client against the offer's `client_eligibility` and the asker's own proven claims; never sent to the index |

Rules:

- A predicate matches `measured` and `verified` values only, unless the
  query names a weaker class (`endorsed` or `declared`) for its path in the
  `classes:` map. A stated
  value never satisfies a question about a proven fact.
- Every match in a result is returned with the class of each value that
  satisfied it.
- A predicate on a claim the asker may not see is refused
  (`not-disclosed`), never silently false. Exact versions are
  customer-only by default ([claims.md](claims.md) §5): a predicate on an
  exact version is evaluated only for providers the asker is a customer of,
  or that share versions with members.

Example, local hardware keys only, or an AWS key service with an active
FIPS 140-3 validation, on confidential hardware in the EU, with a reputation
floor:

```yaml
all:
  - platform.confidential_class in [sev-snp, tdx, cca]
  - all(keys[*]:
      storage in [tpm, hsm, secure-element]
      or (storage == cloud-kms and provider == aws
          and any(validations[*]: scheme == fips-140-3 and status == active)))
  - operator.jurisdiction in [EU]          # class: declared, named below
  - operator.score >= 0.7
classes:
  operator.jurisdiction: declared
  keys[*].provider: endorsed
  keys[*].validations[*]: endorsed
```

## 3. Results the consumer verifies

A result is the signed records themselves (offer, capability record,
manifest head with its countersignature and log receipt) and, per match, the
claim classes. The consumer's client verifies every envelope, the receipt
against a co-signed checkpoint and, before using anything, appraises the node
with its own Verifier. Results are not complete by design, and say so.

Index nodes are found by their `node-record`, which carries the `index` role.
A client asks at least two index nodes of different operators and merges the
results. A record returned by one and missing from another is still verified,
and is used if it verifies.

Ranking: proven match first, then delivered quality against the stated
service-level terms (probe-measured, with fewer `sla-breach` entries ranked
higher), then operator score, then freshness of evidence. Offers the asker is
not eligible for are dropped by the asker's client, not by the index, so the
index never learns the asker's claims.

## 4. Saved requirement profiles

A **requirement profile** is a named, signed requirement held by the tenant
and logged by digest. A profile is bound to uses: placement of the tenant's
units and replicas, peering placement profiles, and call policies of its
services. Every use evaluates the profile at every checkpoint.

The same document, signed by a provider, is the provider-side **client
eligibility** of an offer or a service: who may consume it
([resource-offering.md](resource-offering.md) §6b). A requirement profile
picks providers; an eligibility predicate picks consumers. Both are checked
at every checkpoint, and a failing one is flagged, then enforced.

## 5. Continuous compliance

```mermaid
flowchart TD
  P[Requirement profile, signed by the tenant] --> S[Search: candidates on proven claims]
  S --> V[Consumer's own Verifier appraises]
  V --> U[Placement, peering, call policy bound to the profile]
  U --> E{Each checkpoint: still matches?}
  E -->|yes| U
  E -->|no: verdict failed, claim changed, root quarantined, score below floor| F[Flagged to the tenant, call policy closes sessions by default]
  F --> M[Placement and peering move units and replicas to a compliant node]
  M --> U
```

- When a provider stops meeting a profile, the uses bound to it are flagged
  at that checkpoint; the call policy closes established sessions (a tenant
  may choose flag-only); placement re-places units and replicas onto
  compliant nodes under the peering and placement rules; no key is released
  to the non-compliant node from then on.
- If no compliant node exists, the tenant is told; nothing is placed on a
  non-compliant node to keep a service up.
- A profile may require delivered quality and a breach record (§2). Two
  `sla-breach` entries of one term within 7 epochs count as a failed match
  for an allocation under that offer, so placement re-places it
  ([resource-offering.md](resource-offering.md) §6c).

## 6. Plugin listings

Signed plugin catalog records are searchable beside services: attested
attributes apart from statements, revocations read from the log; a listing
needs a verified publisher identity and a passed conformance run, states who
the publisher is and never that the code is safe, and carries no price or
token (premium terms are a reference to the package
publisher's terms).

## 7. Cost

Queries have a governed complexity bound (`query-too-expensive` over it);
the filter language has no unbounded constructs.
