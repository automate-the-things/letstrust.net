# letstrust.net — DDoS protection

> **Status: NORMATIVE** · Scope: rows `ingress-address-validation`, `pre-auth-limits`, `identity-quotas`, `load-shedding`, `reflection-guard`, `attack-signals`, `directory-hardening`, `anycast-ingress`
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
    L4[4 Pre-auth limits per source and prefix, puzzle on anonymous account creation]
  end
  subgraph Auth["Authenticated: identity costs hardware, tenure, reputation"]
    L5[5 Proof of admission or account key on every write]
    L6[6 Quotas per related group by reputation tier]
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
- **Adaptive puzzle**: account creation, the one anonymous path
  that creates durable state, requires a client puzzle when the creation rate
  passes a governed threshold, with difficulty rising with load. Devices
  never get puzzles: device first contact is bound to an enrolment code or a
  tenant image ([modes.md](modes.md)), and microcontrollers cannot afford them.

### 5.3 Proof of admission and identity quotas

- Every directory write, log append and publication carries a signature by an
  admitted node or an account key; the receiving node verifies the signer's
  admission under a co-signed checkpoint before storing anything. An
  unadmitted signer costs one signature check and one cached lookup.
- Quotas per identity: records held, bytes held, writes per minute, open
  ballots, votes replaced, pledges per epoch. Quotas rise by reputation tier
  (floor, standard, established) and are per related group, not per node.
- A new admission starts at the floor tier; the tier rises only with tenure
  and score ([reputation.md](reputation.md) §5).
- Admissions per operator per epoch are limited ([admission.md](admission.md)).

### 5.4 Directory hardening

- Node IDs are the digest of the admission certificate's key: a node cannot
  choose where it sits in the keyspace.
- Each routing bucket admits at most a governed number of contacts per
  operator and per address prefix, and prefers contacts with longer tenure and
  higher score.
- Lookups run over `d` disjoint paths (first value 3) and accept a record
  only after checking its envelope; a contact that returns a record failing
  verification, or a contact list with unadmitted IDs, is dropped from the
  table **[new: S/Kademlia-style disjoint lookups; confirm parameters in the
  simulation]**.
- Records are signed, so a lookup can be answered by any replica and cached
  anywhere; a cache cannot forge, only withhold, and disjoint paths cover
  withholding.
- Gets for keys with no record are answered from a negative cache with a
  short expiry.
- Acceptance is a simulation at tens of thousands of nodes under churn with a
  stated share of hostile nodes, measuring lookup success and eclipse
  resistance against stated targets.

### 5.5 Verifier protection

- Evidence is size-checked and parsed before any signature check; the cost of
  a chain check is charged against the requesting operator's quota.
- Appraisals are cached by evidence digest for their validity.
- A Verifier sheds unauthenticated appraisal requests first (§5.6); an
  admitted node refreshing its own verdict is served before a new admission.

### 5.6 Priority shedding and circuit breakers

Under load every service serves in this order and sheds from the bottom:

1. Established sessions of admitted nodes holding a seat role.
2. Established sessions of admitted nodes and accounts at the established tier.
3. Other authenticated sessions.
4. Unauthenticated requests with a valid Retry token or puzzle solution.
5. Unauthenticated new requests.

Each dependency (Verifier, log, directory, CA) sits behind a circuit breaker.
When a breaker opens: writes and admissions that need the dependency are
refused with a typed retry-later error (fail closed); signed reads are served
from cache (they verify on their own). Breakers close on governed success
counts.

### 5.7 Reflection guard

- A network node sends unsolicited traffic only to addresses in signed records
  of admitted nodes or to the requester of a validated session.
- A reply to an unvalidated address is never larger than three times the
  request; directory replies over that bound require a validated session.
- Probes, referrals and directory traffic are rate-limited per destination.

### 5.8 Attack signals

- Gateways of seat-holding operators exchange signed `rate-hint` objects:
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

## 6. Under attack

| Who | Does |
|---|---|
| A site operator | Keeps announcing; raises Retry and puzzle thresholds through the governed range; asks its upstream for filtering of the site's unicast addresses; never asks for the anycast prefix to be blackholed |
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
