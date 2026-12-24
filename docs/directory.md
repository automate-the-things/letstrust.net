# letstrust.net — Directory

> **Status: NORMATIVE** · Scope: rows `network-directory`, `directory-hardening`, `directory-scale`, `published-records`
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
| `node-record` | The node | Fixed | The node's listed endpoints (addresses and ports only; a private, loopback or multicast address is refused, except a private one where a test network's genesis allows it), its admission certificate digest, its current capability record digest, the roles it holds (for example `index`), its `region` and `asn` | 1 day |
| `resource-record` | The operator | Per node | Statements: capacity, site, jurisdiction, custody class | 7 days |
| `service-record` | The publishing tenant or operator | Service name | A service endpoint, the publisher's statements, the serving nodes (a serving node named by a tenant is a statement until its manifest is checked) | 1 day |
| `capability-record` | The Verifier | Per node | Attested attributes ([claims.md](claims.md) §3) | Its attestation result's validity |
| `attestation-manifest` | Verifier countersignature over the head | Per service | The manifest head with its log receipt | Its head's expiry |
| `plugin-listing` | The publisher | Package | Catalog record, attested attributes apart from statements | 7 days |
| `offer-record` | The operator | Per node and resource class | [resource-offering.md](resource-offering.md) §2 | 1 day |
| `cell-location` | The tenant account key, used inside the cell | Fixed per tenant | The cell's current replica nodes and membership sequence | 1 day |
| `site-list` | The current key set **[confirm]** | Fixed | Site unicast addresses for bootstrap | 30 days |
| `home-region` | The owner | Fixed | The owner's home region, in the two-level structure only (§8) | 7 days |
| `dns-record` | The name's controller ([dns.md](dns.md) §3) | DNS name and type | One DNS record set | The record lifetime of [dns.md](dns.md) §8 |
| `agent-listing` | The agent | Fixed per agent | Certificate digest, capability tags, interfaces, accepted rate limits, terms reference ([agents.md](agents.md) §4) | Its agent certificate's validity, at most 7 days |
| `org-listing` | The organization's administrator | Fixed per organization | Federation capabilities, partner requirements, where to send a proposal ([federation.md](federation.md) §3) | 7 days |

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
- The `k` replicas of a record span at least 3 ASNs. When the `k` closest
  nodes do not, the record is also stored on the next closest nodes until
  they do.
- The `region` and `asn` of a node that stores or serves a record are read
  from that node's own `node-record`, and the spread rules below are checked
  from them.

### 3.1 Routing-table diversity

The diversity caps of the pools ([roles.md](roles.md) §7) apply,
scaled, to every routing bucket and to the whole routing table. Each cap is
a share of the bucket's `k` contacts, and allows at least 1 contact.

| Cap | Share | Per bucket of 20 |
|---|---|---|
| Related group (operator) | ≤ 5 % | 1 |
| ASN | ≤ 15 % | 3 |
| /24 (IPv4) or /48 (IPv6) | ≤ 3 % | 1 |
| Country | ≤ 15 % | 3 |
| Organization (DNS proof) | ≤ 5 % | 1 |
| TPM or chip manufacturer | ≤ 30 %, at least 3 manufacturers in the table | 6 |
| Region ([architecture.md](architecture.md) §8d.3) | ≤ 40 % of the table, at least 3 regions | — |

Minimums over the whole table:

- Distinct ASNs: at least `max(5, ⌊log2 N / 3⌋)`.
- The ASNs of one hosting provider count as one ASN, from a governed list of
  provider groups.
- At least 30 % of contacts outside hosting-provider ASNs **[confirm]**.

A contact that would break a cap is not added. Within the caps a node
prefers contacts with longer tenure, higher score and lower round-trip time.
The ASN, prefix and country of a contact come from its node record and the
probes ([reputation.md](reputation.md) §4), never from the contact's word
alone.

### 3.2 Network state copies

The table gives the minimum copies of network state by class. A record kind
of §2 is stored on `k` nodes, more than its class needs; the consistency and
region spread of its class still apply.

| State | Copies | Consistency | Region spread |
|---|---|---|---|
| Certificate and pool state | 7 **[confirm]** | Linearizable | At least 3 regions, at least 1 replica synchronous in a remote region **[confirm]** |
| Node records, score snapshots, threshold key ceremony state, partition state | 5 **[confirm]** | Strong (quorum) | At least 3 regions **[confirm]** |
| Routing and contact records | 3 **[confirm]** | Eventual | At least 2 regions |
| Offer and service records | 3 **[confirm]** | Eventual, highest sequence wins | At least 2 regions |

- **Corruption checks.** Directory and log nodes check stored records
  against their Merkle roots hourly, check index checksums daily, check the
  log hash chain continuously, and verify a snapshot on restore
  **[confirm]**.
- **Recovery order.** Re-fetch from replicas; then restore a snapshot and
  replay the log; then fail over to another region.

## 4. Writes

A put is accepted only if every check passes, in this order (cheapest first):

| Check | Typed error |
|---|---|
| Envelope size within the kind's bound | `record-too-large` |
| Network ID | `wrong-network` |
| Signer is admitted (node) or a live account (tenant, operator, publisher) under a co-signed checkpoint, not suspended or delisted; a `site-list` is checked against the current key set instead, an `agent-listing` against the agent's current `agent-certificate`, and a `dns-record` of a custom domain against its current `domain-ownership` | `signer-not-admitted` |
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
- A node batches up to 10 keys bound for one contact into one request, or
  waits at most 50 ms to fill a batch.
- The node that ran a lookup keeps a miss in its own negative cache for 5
  minutes. A put for the key clears it, and a node in defensive mode (§9) does
  not use it.
- A lookup has 10 seconds over all paths
  ([architecture.md](architecture.md) §8e.1); a timeout is `timeout`.
- Not found is not proof of absence: the result says the directory is
  incomplete by design.
- Admitted nodes read directly; any other client reads through a gateway or a
  site over a validated session, and verifies every envelope itself.

## 6. Bootstrap

A new node finds the directory through the anycast address, then the signed
site list. Neither names a node chosen by the newcomer.

The bootstrap answer is a set of directory contacts sampled from the
checkpoint by a verifiable function over admitted directory nodes, under
the routing caps of §3.1 ([roles.md](roles.md) §7). The newcomer checks each contact's admission
and also contacts a site from the signed site list before trusting its
routing table.

## 7. Publication from a deployment

A deployment's service registry is tenant-private. This repository's
publisher reads records the tenant marks for publication and signs them as
`service-record` and `resource-record`; a tenant-private record is never
published. A record from a suspended or revoked node is dropped by directory
nodes at the checkpoint that carries the suspension.

## 8. Scale and structure

The directory targets 1 billion admitted nodes. Its structure follows the
scale tiers of [architecture.md](architecture.md) §8d.1.

| Tier | Nodes | Structure |
|---|---|---|
| 0 and 1 | Up to 1M | One flat overlay |
| 2 and 3 | 1M and more | A regional overlay per governed region, and one global overlay |

In the two-level structure:

- **Regional overlays.** Every directory node joins the overlay of its
  region. Records an owner holds about itself or its nodes (`node-record`,
  `resource-record`, `capability-record`, `offer-record`, `cell-location`)
  live in the overlay of the owner's home region.
- **Global overlay.** Directory nodes at the established tier, about 10 % of
  directory nodes **[confirm]**, also join the global overlay. It holds the
  network-wide kinds (`site-list`, `service-record`, `attestation-manifest`,
  `plugin-listing`) and one `home-region` pointer per owner, signed by the
  owner, naming its home region (lifetime 7 days).
- **A lookup** by owner reads the owner's `home-region` pointer from the
  global overlay (usually from cache), then runs the disjoint lookup in that
  region's overlay. Each node caches 1,000 regional and 10,000 global
  contacts.
- **Caps hold at both levels.** A regional table applies §3.1 within the
  region; the global table applies it with the region cap.

| Target | First value |
|---|---|
| Median lookup in the node's region | 200 ms |
| Median lookup across regions | 500 ms |
| Cache hits for lookups | 80 % |
| Lookup success with the stated hostile share | 99 % |

All are **[confirm in the simulation]**. Acceptance grows by stage
([launch-stages.md](launch-stages.md) §2): a simulation of the flat overlay
at 100,000 nodes, and of the two-level structure at 10M nodes with a model
to 1 billion, each under churn with a stated hostile share of nodes, measuring
lookup success, latency and eclipse resistance against these targets.

## 9. Eclipse detection and recovery

Each node checks its own routing table every 5 minutes.

| Indicator | Signal |
|---|---|
| Diversity | Below a minimum of §3.1 |
| Churn | More than 50 % of the table replaced in one hour |
| Coordinated joins | More than 5 new contacts from one ASN or prefix within 15 minutes **[confirm]** |
| Bucket targeting | New contacts clustered near the node's own ID |
| Disagreement | Disjoint paths return different records or contact lists for one key |

The diversity score is the lowest ratio of observed to required across the
minimums of §3.1.

| Score | Response |
|---|---|
| Below 75 % | Alarm; prefer contacts that raise diversity |
| Below 50 %, or two other indicators at once | Defensive mode for at least 5 minutes |

In defensive mode a node:

1. accepts no new contact that does not raise diversity;
2. drops contacts over a cap, newest first;
3. refreshes its table from a new bootstrap sample (§6) and a site from the
   signed site list;
4. checks its latest checkpoint against a site over unicast;
5. accepts a claim that a record is absent, or a contact list, only when 3
   contacts in 3 ASNs agree.

It leaves defensive mode when the score is at least 75 % and no indicator
holds for 5 minutes. An eclipse cannot forge records or checkpoints; it can
only withhold, and these steps restore the paths that withholding needs to
block.

## 10. Hot records

- A replica that serves more than 1,000 gets per minute for one key marks
  it hot.
- A hot record is cached along the lookup paths on up to 100 nodes across
  at least 3 regions. A cached copy lives at most 5 minutes or until the
  record's expiry, whichever is first, and is refreshed every 30 seconds from
  the `k` closest replicas while the key stays hot.
- The key cools after 10 minutes below 500 gets per minute; the extra copies
  then expire.
- A cache cannot forge a record, only serve an old one; a reader that needs
  the newest sequence asks the `k` closest replicas.
