# letstrust.net — Posture search and continuous compliance

> **Status: NORMATIVE** · Scope: rows `network-search`, `requirement-profiles`, `continuous-compliance`, `plugin-marketplace`
> Conflicts with this document are defects. Fix them here first.
> A member states its security posture requirements once, finds the providers, offers and services that meet them on proven claims only, verifies the result itself, and keeps the requirement enforced for as long as it uses what it found. Predicates are evaluated with the stack's manifest filter and policy evaluator through the platform SDK; the index is this repository's.

---

## 1. What is searchable

| Record | Holds |
|---|---|
| `offer-record` with its capability record | A node's offered resource classes, proven capacity, computing class, key custody, site and jurisdiction ([resource-offering.md](resource-offering.md) §2) |
| `service-record` with its manifest head | A trusted service and every manifest claim at the asker's disclosure level ([trusted-services.md](trusted-services.md)) |
| `plugin-listing` | A plugin package from a verified publisher (§6) |
| Peering state | Whether a provider accepts peering, and the drill state of agreements the asker is party to |

Tenant-private registry records are never published and never searchable.
The index is derived from directory records and rebuilt at any time. The
index learns record keys from `record-published` log entries and fetches each
record by key; rebuilding replays the log from any checkpoint. Drill state is
evaluated by the asker's own agent from its agreements and the logged
`failover-drill` entries, never by the index.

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

Rules:

- A predicate matches `measured` and `verified` values only, unless it names
  a weaker class (`class: endorsed` or `class: declared`) explicitly. A stated
  value never satisfies a question about a proven fact.
- Every match in a result is returned with the class of each value that
  satisfied it.
- A predicate on a claim the asker may not see is refused
  (`claim-not-disclosed`), never silently false. Exact versions are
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

Ranking: proven match first, then operator score, then freshness of evidence.

## 4. Saved requirement profiles

A **requirement profile** is a named, signed requirement held by the tenant
and logged by digest. A profile is bound to uses: placement of the tenant's
units and replicas, peering placement profiles, and call policies of its
services. Every use evaluates the profile at every checkpoint.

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

## 6. Plugin listings

Signed plugin catalog records are searchable beside services: attested
attributes apart from statements, revocations read from the log; a listing
needs a verified publisher identity and a passed conformance run, states who
the publisher is and never that the code is safe, and carries no price or
token (premium terms are a reference to the provider's terms).

## 7. Cost

Queries have a governed complexity bound (`query-too-expensive` over it);
the filter language has no unbounded constructs.
