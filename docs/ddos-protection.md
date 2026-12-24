# letstrust.net — DDoS protection

> **Status: NORMATIVE** · Scope: rows `ingress-address-validation`, `pre-auth-limits`, `identity-quotas`, `load-shedding`, `reflection-guard`, `attack-signals`, `directory-hardening`, `anycast-ingress`, `source-scoring`, `request-cost`, `client-rate-limits`
> Conflicts with this document are defects. Fix them here first.
> Every limit named here is a governed parameter whose first value is set from the stage 0 load tests. Facts about QUIC, BGP and upstream filtering are marked **[confirm]** where a row depends on them.

---

## 1. Principle

Make every unauthenticated action cheap to refuse and expensive to repeat;
make every authenticated action cost an identity that is expensive to obtain
(an admitted hardware root, an account with a hardware authenticator, tenure
and reputation); and never let the network's own nodes be used against a
third party.

## 2. What is protected

| Surface | Exposed to | Cost to the network per request |
|---|---|---|
| Anycast first contact (account creation, device first contact, bootstrap, API front door's first request) | The internet | A QUIC handshake, a size check, a directory lookup, sometimes a signature check |
| Site unicast sessions | Authenticated parties | Per-session state |
| Directory (put, get, routing) | Admitted nodes (writes); anyone through a gateway (reads) | Storage, routing work |
| Log appends (votes, ballots, pledges, summaries) | Authenticated accounts and nodes | Raft append, storage |
| Verifier appraisal | Nodes being admitted or refreshed | Chain and signature verification, reference-value lookup |
| Probes | The network's own probers | Bandwidth toward probed nodes |

## 3. Threats

| Threat | Description |
|---|---|
| Volumetric | Traffic that fills the links to a site before any host sees it |
| Protocol | Handshake floods (each hybrid post-quantum handshake costs the server more CPU than a classical one), spoofed-source initial packets, version-negotiation and retry abuse |
| Application layer | Valid-looking requests on unauthenticated paths: account creation, junk attestation evidence that forces verification, expensive lookups |
| Directory and lookup flooding | Mass puts, oversized records, mass gets, lookups for non-existent keys |
| Sybil joins | Many identities to gain quota, routing positions or votes |
| Eclipse and routing-table poisoning | Surrounding a node or a key with hostile neighbours to censor or misroute |
| Amplification through the network | Using directory replies, probes, referrals or gateways to send more bytes to a victim than the attacker sent |
| Vote and record spam | Ballots, votes, pledges and listings that fill the log and the index |
| Verifier exhaustion | Appraisal requests with junk evidence |

## 4. Layers

```mermaid
flowchart TB
  I[Internet traffic] --> L1
  subgraph Edge["Untrusted: before authentication"]
    L1[1 Site edge: anycast dilution, upstream filtering, never blackhole the shared prefix]
    L2[2 QUIC: Retry under load, 3x anti-amplification, no 0-RTT]
    L3[3 Cheap checks: size, version, ALPN, network ID]
    L4[4 Per-source scores and limits, client-class limits, adaptive puzzles on unauthenticated paths]
  end
  subgraph Auth["Authenticated: identity costs hardware, tenure, reputation"]
    L5[5 Proof of admission or account key on every write]
    L6[6 Quotas in cost units per related group by reputation tier]
    L7[7 Priority shedding and circuit breakers]
  end
  L1 --> L2 --> L3 --> L4 --> L5 --> L6 --> L7 --> S[Network services]
```

## 5. Defences

### 5.1 Anycast and the site edge

- The anycast service prefix is announced from several sites, so an attack is
  split by the internet's routing across them **[confirm: dilution depends on
  attack source distribution and upstream topology]**.
- A site keeps announcing under load. It withdraws only on failed health of
  its control plane or a rejected attestation verdict, with hysteresis and a
  last-announcer floor ([ingress.md](ingress.md) §3). Withdrawing under load
  would move the whole attack to the next site.
- Remotely triggered blackholing of the shared anycast prefix is never
  requested: it takes the whole network off the internet. Site unicast
  addresses may be blackholed upstream for a single site.
- Upstream filtering (an upstream's scrubbing service, flow-specification
  rules toward an upstream that accepts them) is an operator's choice per
  site; the network neither requires nor provides it **[confirm: per-upstream
  support]**.

### 5.2 QUIC and first contact

- Every listener on the anycast address requires a Retry token once its
  handshake rate passes the governed threshold, before any cryptographic work.
  Tokens are valid only at the issuing site; no token key is shared.
- The server never sends more than three times the bytes it received from an
  unvalidated address (RFC 9000 §8.1) **[confirm against the QUIC library in
  use]**.
- 0-RTT is disabled on anycast listeners (replay across sites).
- Cheap checks run first: datagram size, version, ALPN, network ID in the
  first message, object size bounds. Anything failing is dropped without a
  reply where the protocol allows.
- Pre-authentication limits per source address and per aggregated prefix
  (IPv4 /24, IPv6 /48 first values) use the stack's pre-authentication rate
  limit, configured on each listener.
- **Adaptive puzzles.** Any unauthenticated path that makes a server do more
  than a cached read can require a client puzzle: account creation (the one
  anonymous path that creates durable state), anonymous gateway reads past
  the anonymous class limit (§5.13), appraisal requests before admission,
  pre-admission `enroll-01` requests, and referral requests at first
  contact. A puzzle is required when the path's rate passes its governed
  threshold or the source's score (§5.11) is in the puzzle band.
- The puzzle is memory-hard (Argon2id) **[confirm]**, bound to the session's
  address-validation token and the path, so a solution cannot be reused.
  Difficulty rises with load in four governed levels (first values 16, 20,
  24 and 28 bits of work at the stated memory) and doubles for each
  violation by the source, halving again after each hour without one.
- A source holds at most 3 pending challenges, receives at most 10 per
  minute, and each lives 5 minutes. A solved puzzle raises the source's score
  (§5.11).
- Devices never get puzzles: device first contact is bound to an enrolment
  code or a tenant image ([modes.md](modes.md)), and microcontrollers cannot
  afford them. Admitted nodes and accounts never get puzzles on
  authenticated sessions; they pay in quota (§5.12).

### 5.3 Proof of admission and identity quotas

- Every directory write, log append and publication carries a signature by an
  admitted node or an account key; the receiving node verifies the signer's
  admission under a co-signed checkpoint before storing anything. An
  unadmitted signer costs one signature check and one cached lookup.
- Quotas per identity: records held, bytes held, writes per minute, open
  ballots, votes replaced, pledges per epoch. Quotas rise by reputation tier
  (floor, standard, established) and are per related group, not per node.
  Light nodes have their own `light` tier below the floor, per light
  identity and per account ([light-nodes.md](light-nodes.md) §4); a light
  identity never rises out of it.
- A new admission starts at the floor tier; the tier rises only with tenure
  and score ([reputation.md](reputation.md) §5).
- Admissions per operator per epoch are limited ([admission.md](admission.md)).

### 5.4 Directory hardening

- Node IDs are the digest of the node's two public keys
  ([admission.md](admission.md) §3): a node cannot
  choose where it sits in the keyspace.
- Each routing bucket and the whole routing table follow the diversity caps
  and minimums of [directory.md](directory.md) §3.1 (the pool caps of
  [roles.md](roles.md) §7, scaled to bucket size, applied to routing
  contacts), and prefer contacts with
  longer tenure and higher score. Eclipse detection and recovery are in
  [directory.md](directory.md) §9; hot records in §10 of that page.
- Lookups run over `d` disjoint paths (first value 3) and accept a record
  only after checking its envelope; a contact that returns a record failing
  verification, or a contact list with unadmitted IDs, is dropped from the
  table **[new: S/Kademlia-style disjoint lookups; confirm parameters in the
  simulation]**.
- Records are signed, so a lookup can be answered by any replica and cached
  anywhere; a cache cannot forge, only withhold, and disjoint paths cover
  withholding.
- The node that ran a lookup keeps a miss in its own negative cache for 5
  minutes, and does not use it in defensive mode
  ([directory.md](directory.md) §5, §9).
- Acceptance is the staged simulation of [directory.md](directory.md) §8:
  the flat overlay at 100,000 nodes and the two-level structure at 10M nodes
  with a model to 1 billion, under churn with a stated share of hostile
  nodes, measuring lookup success and eclipse resistance against stated
  targets.

### 5.5 Verifier protection

- Evidence is size-checked and parsed before any signature check; the cost of
  a chain check is charged against the requesting operator's quota.
- Appraisals are cached by evidence digest for their validity.
- A Verifier sheds unauthenticated appraisal requests first (§5.6); an
  admitted node refreshing its own verdict is served before a new admission.

### 5.6 Priority shedding and circuit breakers

Under load every service serves in this order and sheds from the bottom:

1. Established sessions of admitted nodes holding a pool role.
2. Established sessions of admitted nodes and accounts at the established tier.
3. Other authenticated sessions of accounts and devices.
4. Sessions of light nodes ([light-nodes.md](light-nodes.md) §4).
5. Unauthenticated requests with a valid Retry token or puzzle solution.
6. Unauthenticated new requests.

A tier that gets no slot for 5 minutes raises an alert.

Each dependency (Verifier, log, directory, CA) sits behind a circuit breaker.
When a breaker opens: writes and admissions that need the dependency are
refused with the typed error `retry-later` ([architecture.md](architecture.md) §8f) (fail closed); signed reads are served
from cache (they verify on their own). Breakers close on governed success
counts.

### 5.7 Reflection guard

- A network node sends unsolicited traffic only to addresses in signed records
  of admitted nodes or to the requester of a validated session.
- A reply to an unvalidated address is never larger than three times the
  request; directory replies over that bound require a validated session.
- Probes, referrals and directory traffic are rate-limited per destination.

### 5.8 Attack signals

- Gateways in the gateway pool exchange signed `rate-hint` objects:
  a source prefix, the observed rate, an expiry of at most one hour.
- A hint only tightens the pre-authentication limit for that prefix at the
  receiving gateway; it never blocks outright and never affects
  authenticated sessions.
- Hints are not logged and not published: a public blocklist would be an
  attack tool and a privacy and legal exposure.

### 5.9 Capacity, barter and peering abuse

| Abuse | Defence |
|---|---|
| Capacity fraud: offering phantom or junk capacity to meet the contribution rule or win placements | Placement-backed capacity proofs ([resource-offering.md](resource-offering.md) §4); only proven capacity counts or is placed against; failures zero it and lower reputation |
| Challenge flooding: aiming capacity challenges at a node to exhaust it | Challenges are assigned from the checkpoint to `k` probers per node per epoch, rate-limited per destination |
| Barter loops: two groups serving each other to inflate balances | Symmetric loops net to zero; reciprocal usage counts once in reputation ([contribution-rule.md](contribution-rule.md) §7) |
| Peering as a flood or exfiltration channel | Agreements need the owner's administrator threshold; replication streams are metered, bounded by the agreement's scope and the peer's quota; destinations are attested network nodes only ([peering.md](peering.md) §8) |
| Token farming for secure storage | Tokens are issued only to authenticated members and charged to their obligation; double spending refused |
| Read draining: anonymous reads of a publisher's public content to exhaust its allocation | Per-source read limits at gateways; the publisher sets a serving cap per epoch |
| Failover flapping to force repeated promotions | Health quorum of other groups' probers, a governed minimum time between failovers, fencing tokens |

### 5.10 Vote and record spam

- Ballots: proposer floor, sponsorship from other groups, open-ballot limit
  per group ([voting.md](voting.md) §11).
- Votes: one counted per entry; replacement rate-limited.
- Pledges: limited per account per epoch; once payments exist a pledge needs
  a payment-service authorisation, which costs the spammer money.
- Listings: per-identity quotas and the mandatory manifest claims
  ([claims.md](claims.md) §4).

### 5.11 Per-source scores

Fixed limits are ceilings. Below them each listener scales a source's limit
by a local score of how the source has behaved.

- A source is an IPv4 address or an IPv6 /64. Its score runs from 0 to 1 and
  starts at 0.5.
- Each served valid request adds 0.001; each refused request takes 0.01; a
  malformed request takes 0.05; a solved puzzle adds 0.05. The score decays
  toward 0.5 with a half-life of 1 hour **[confirm]**.
- Escalation: when more than 8 /64s of one /48 fall below 0.4 within 1 hour
  **[confirm]**, the whole /48 is scored as one source for the next hour. An
  IPv4 /24 escalates the same way.
- Rates are counted over a sliding window of 1 second in 100 ms steps, with
  bursts up to twice the limit.

| Score | Effect on pre-authentication traffic |
|---|---|
| Below 0.2 | Dropped without a reply until the score recovers |
| 0.2 to 0.4 | Puzzle required on every path of §5.2 |
| 0.4 to 0.6 | The base limit of the source's class (§5.13) |
| 0.6 to 0.8 | 1.5 times the base limit |
| 0.8 and above | 2 times the base limit |

Scores are local to each listener, never logged and never published, for the
same reasons as attack signals (§5.8). A `rate-hint` may lower a prefix's
starting score at the receiving gateway. A score never limits an
authenticated session: identities are limited by their quota (§5.12).

### 5.12 Request cost

Quotas (§5.3) are counted in **cost units**, not in requests. A cost unit
measures server work. It is not a token, a coin or a balance: it cannot be
transferred, saved past its window or bought, and nothing about it is logged
as value. No token, no coin, no blockchain ledger.

| Request | Cost units **[confirm]** |
|---|---|
| A signed read served from cache | 1 |
| A directory get | 2 |
| A directory put | 5, plus 1 per KB |
| A log append | 10 |
| A certificate request | 20 |
| An appraisal request | 50 |
| A posture-search query | 1 to 100 by the query's planned cost; above 100, `query-too-expensive` ([posture-search.md](posture-search.md)) |
| Any request that runs longer than 1 second | 10 times its cost |
| A malformed request | 5, and the source's score falls (§5.11) |

| Tier ([reputation.md](reputation.md) §5) | Cost units per minute, per related group **[confirm]** |
|---|---|
| Floor | 600 |
| Standard | 3,000 |
| Established | 10,000 |

A spent quota is refused with `quota-exceeded`, which carries the end of the
window as its retry time ([architecture.md](architecture.md) §8f). The cost
table and the quotas are governed by `rule-change`.

### 5.13 Client classes

Every request belongs to one class, by how its session authenticated. Each
class has its own limits; a class never borrows another's. The browser
gateway's HTTPS and WebSocket limits per class are in
[browser-gateway.md](browser-gateway.md) §6; this table holds the network
side.

| Class | Authenticated by | Base limit | Puzzles |
|---|---|---|---|
| Anonymous | Nothing beyond address validation | 60 requests per minute per source, 10 connections per source, scaled by the source's score (§5.11) | Yes (§5.2) |
| Browser extension | A browser-gateway session ([browser-gateway.md](browser-gateway.md)): signed out it is Anonymous, signed in it is Account | As that class | As that class |
| Light node | Its light identity ([light-nodes.md](light-nodes.md) §2) | The `light` tier ([light-nodes.md](light-nodes.md) §4) | Per its scrutiny level |
| Account | The account key or a WebAuthn assertion | The account's quota in cost units (§5.12) | No |
| Device | Its enrolment credential | Its tenant's quota, per device | Never |
| Node | Its admission certificate | 100 requests per second from one peer, 1,000 per second from all peers, within its group's quota | No |
| Pool member and gateway | A pool member's key or gateway certificate | Served first (§5.6), its own limits per pool | No |

| Native transport | Limit per authenticated session **[confirm]** |
|---|---|
| gRPC through a site | 100 requests per second, 10 streams |
| QUIC between nodes | 200 requests per second, 50 streams |

All base limits are first values set from the stage 0 load tests. A request
over its class limit is refused with `rate-limited`; a spent quota with
`quota-exceeded` ([architecture.md](architecture.md) §8f).

### 5.14 Slow, idle and repeated requests

- A handshake that does not finish within 10 seconds is dropped.
- An unauthenticated session idle for 30 seconds is closed; an authenticated
  one after 5 minutes.
- A request that sends its body slower than a governed minimum rate after its
  first 5 seconds is closed and costs the source 0.05 of score (slow-read
  and slow-send attacks).
- Directory lookups are iterative: a directory node never walks the overlay
  on a client's behalf.
- A node may request at most 10 certificates per minute; the CA pool's own
  queue bound applies on top ([admission.md](admission.md) §6.9).

### 5.15 Replay window

- Every request that carries a nonce must be fresh: its time within 5
  seconds of the receiver's clock ([architecture.md](architecture.md) §8c.1)
  and its nonce unseen within the last 30 seconds.
- Each listener caches at most 100,000 nonces, evicted only after their 30
  seconds. When the cache is full, new unauthenticated requests are refused
  with `retry-later` rather than evicting a live nonce, so nonce flooding
  cannot open a replay window.

## 6. Under attack

| Who | Does |
|---|---|
| A site operator | Keeps announcing; lowers the Retry and puzzle thresholds within the governed range; asks its upstream for filtering of the site's unicast addresses; never asks for the anycast prefix to be blackholed |
| The network (automatically) | Shedding by priority; breakers; attack signals between gateways; quotas hold for every identity |
| The network (by vote) | Governed limits may be changed by `rule-change`; a node or operator shown to attack is delisted |

## 7. Hosted services, and the limits

- A trusted service published through gateway-fronted `network.ingress`
  offers ([resource-offering.md](resource-offering.md) §1) sits behind every
  layer of §4: address validation, limits, quotas, shedding and attack
  signals. A service a provider exposes on its own addresses is protected by
  that provider's own upstream.
- No design can absorb an attack larger than the combined capacity of the
  announcing sites and their upstreams; the network's promise is that nothing
  is forged or hidden from the log and that its services degrade by priority
  instead of failing together.
- No single node or service is promised availability; peering
  ([peering.md](peering.md)) is how a member buys availability.
