# letstrust.net — Directory

> **Status: NORMATIVE** · Scope: rows `network-directory`, `directory-hardening`, `published-records`
> Conflicts with this document are defects. Fix them here first.
> The directory is this repository's: a Kademlia overlay over QUIC run by directory-role nodes. It is not a database; every record verifies on its own.

---

## 1. What it is

A store of signed, expiring records found by key. Directory nodes check the
envelope (signature, signer admission, size, sequence, expiry) and store the
payload opaque, so a new record kind needs no directory upgrade.

## 2. Record kinds

| Kind | Owner (signer) | Name | Holds | Maximum lifetime |
|---|---|---|---|---|
| `node-record` | The node | Fixed | The node's listed endpoints, its admission certificate digest, its current capability record digest, the roles it holds (for example `index`) | 1 day |
| `resource-record` | The operator | Per node | Statements: capacity, site, jurisdiction, custody class | 7 days |
| `service-record` | The publishing tenant or operator | Service name | A service endpoint, the publisher's statements, the serving nodes | 1 day |
| `capability-record` | The Verifier | Per node | Attested attributes ([claims.md](claims.md) §3) | Its attestation result's validity |
| `attestation-manifest` | Verifier countersignature over the head | Per service | The manifest head with its log receipt | Its head's expiry |
| `plugin-listing` | The publisher | Package | Catalog record, attested attributes apart from statements | 7 days |
| `offer-record` | The operator | Per node and resource class | [resource-offering.md](resource-offering.md) §2 | 1 day |
| `cell-location` | The tenant account key, used inside the cell | Fixed per tenant | The cell's current replica nodes and membership sequence | 1 day |
| `site-list` | The current key set **[confirm]** | Fixed | Site unicast addresses for bootstrap | 30 days |

The lifetimes are first values of governed parameters.

## 3. Keys and replication

- Key = digest(`kind` ‖ `owner` ‖ `name`) with the network's hash. A
  `site-list`'s `owner` is the network ID, which never rotates
  ([ingress.md](ingress.md) §5).
- A record is stored on the `k` directory nodes closest to its key (first
  value 20) **[confirm in the simulation]**; writers republish before half
  the lifetime has passed.
- A higher `sequence` from the same owner and name replaces the stored record;
  equal sequence with different bytes is equivocation, kept as evidence
  ([signed-objects.md](signed-objects.md) §4).
- Expired records are deleted and never returned.
- An owner withdraws a record by putting a higher-sequence tombstone with an
  empty payload and a short expiry. Directory nodes return the tombstone, and
  search drops the subject.

## 4. Writes

A put is accepted only if every check passes, in this order (cheapest first):

| Check | Typed error |
|---|---|
| Envelope size within the kind's bound | `record-too-large` |
| Network ID | `wrong-network` |
| Signer is admitted (node) or a live account (tenant, operator, publisher) under a co-signed checkpoint, not suspended or delisted; a `site-list` is checked against the current key set instead | `signer-not-admitted` |
| Signature | `signature-invalid` |
| Kind's signer rule (a capability record signed by an admitted Verifier; a manifest head with a valid receipt and an independent countersignature; a `site-list` signed by the current key set threshold; a `cell-location` signed by the tenant's account key) | `signer-not-allowed` |
| Sequence higher than stored | `stale-sequence` |
| `expires_at` within the kind's maximum and in the future | `bad-expiry` |
| Signer's quota | `quota-exceeded` |

```mermaid
sequenceDiagram
  autonumber
  participant W as Writer (admitted identity)
  participant DN as Directory nodes (k closest)
  participant R as Reader
  W->>DN: put(envelope)
  DN->>DN: size, network ID, signer admitted, signature, kind rule, sequence, expiry, quota
  DN-->>W: stored, or typed refusal
  R->>DN: get(key) over d disjoint paths
  DN-->>R: envelope
  R->>R: verify envelope and signer admission itself
```

## 5. Lookup

- `get(key)` returns the record and its envelope; the caller verifies it.
- Lookups use `d` disjoint paths and the hardening rules of
  [ddos-protection.md](ddos-protection.md) §5.4.
- Not found is not proof of absence: the result says the directory is
  incomplete by design.
- Admitted nodes read directly; any other client reads through a gateway or a
  site over a validated session, and verifies every envelope itself.

## 6. Bootstrap

A new node finds the directory through the anycast address, then the signed
site list. Neither names a node chosen by the newcomer.

The bootstrap answer is a set of directory contacts sampled from the
checkpoint by a verifiable function over admitted directory nodes, with at
most one contact per operator. The newcomer checks each contact's admission
and also contacts a site from the signed site list before trusting its
routing table.

## 7. Publication from a deployment

A deployment's service registry is tenant-private. This repository's
publisher reads records the tenant marks for publication and signs them as
`service-record` and `resource-record`; a tenant-private record is never
published. A record from a suspended or revoked node is dropped by directory
nodes at the checkpoint that carries the suspension.
