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

```
 internet ─▶ [1 site edge: upstream filtering, never blackhole the shared prefix]
          ─▶ [2 QUIC: address validation, anti-amplification, no 0-RTT on anycast]
          ─▶ [3 cheap checks first: size, format, version, network ID]
          ─▶ [4 pre-auth limits per source and prefix; adaptive puzzle on anonymous paths]
          ─▶ [5 authentication: admission certificate or account key; proof of admission on writes]
          ─▶ [6 per-identity quotas by reputation tier]
          ─▶ [7 priority shedding and circuit breakers]
          ─▶ service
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
- **Adaptive puzzle** **[new]**: account creation, the one anonymous path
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

### 5.9 Vote and record spam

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

## 7. What is not promised

- Absorbing an attack larger than the combined capacity of the announcing
  sites and their upstreams.
- Protection for a provider's own workloads and their own ingress: a hosted
  service's traffic reaches it through the provider's network, not the
  network's anycast. A provider that wants protection buys it from its own
  upstream.
- Availability of any single node or service; the network's promise is
  integrity (nothing forged, nothing hidden from the log) and that the
  network's own services degrade by priority instead of failing together.
