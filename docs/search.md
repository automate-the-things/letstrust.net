# letstrust.net — Search

> **Status: NORMATIVE** · Scope: row `network-search`
> Conflicts with this document are defects. Fix them here first.
> The index is this repository's, derived from directory records; predicates are evaluated with the stack's manifest policy evaluator through the platform SDK.

---

## 1. What is searchable

| Record | Holds |
|---|---|
| `service-record` with its `attestation-manifest` head | A service, its serving nodes, every manifest claim at the disclosure level of the asker |
| `capability-record` with its `resource-record` | What a node is (attested) and offers (stated) |
| `plugin-listing` | A plugin package from a verified publisher |

Tenant-private registry records are never published and never searchable.

## 2. The index

A Kademlia overlay answers "the record for this key"; search by attribute
needs an index. Index nodes (a rule role) build it from directory records. It
is derived state: rebuilt from the records at any time, holding nothing the
records do not.

## 3. The filter

One filter verb. A query is the manifest filter document (a predicate is
`path op value`, with `all`, `any`, `none` quantifiers), the same document
used as a placement constraint and a call policy.

| Property | Rule |
|---|---|
| Authentic | Every result is the signed record with its envelope; the client verifies it |
| Classes | Every value is returned beside its class (`measured`, `verified`, `endorsed`, `declared`); a predicate matches `measured` and `verified` unless it names a weaker class; a stated value never satisfies an attested predicate |
| Complete | Not guaranteed, and the result says so |
| Freshness | Expired records, records of suspended or revoked signers and delisted subjects are never returned |
| Disclosure | A predicate on a claim the asker may not see is refused (`claim-not-disclosed`), never silently false |
| Ranking | Attested match first, then operator score ([reputation.md](reputation.md) §7), then freshness of the evidence |
| Cost | Queries have a governed complexity bound; over it, `query-too-expensive` |

Example, from the network's purpose: "services whose keys are only in local
hardware-backed storage, or in a cloud key service with an active FIPS 140-3
validation":

```yaml
all:
  - keys[*].storage in [tpm, hsm, secure-element] or
    (keys[*].storage == cloud-kms and keys[*].validations[*].scheme == fips-140-3
     and keys[*].validations[*].status == active)
  - platform.confidential_class != none
```

## 4. Presentation

Search is presented on the platform's console, API and CLI through this
repository's plugin. Attested attributes are shown apart from statements, with
the attestation result and the Verifier named beside them.
