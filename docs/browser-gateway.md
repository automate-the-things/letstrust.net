# letstrust.net — Browser gateway

> **Status: NORMATIVE** · Scope: rows `browser-gateway`, `browser-extension`, `client-rate-limits`
> Conflicts with this document are defects. Fix them here first.
> A browser cannot speak the network's QUIC protocol or hold a node identity, so gateways give it an HTTPS and WebSocket front door. The gateway carries; it is not trusted. The browser extension verifies every signed object against a co-signed checkpoint itself, and a lying gateway can only withhold, never forge.

---

## 1. Parts

| Part | Does |
|---|---|
| Browser extension | Holds the network's genesis key set and a signed `site-list`; picks gateways; verifies every answer; shows attested status of services the user visits |
| Gateway API | HTTPS and WebSocket endpoints on gateway pool members: directory reads, search, checkpoints and proofs, account sign-in and account-signed publication |
| The network | Directory, log and services behind the gateway, reached over the network protocol |

```mermaid
flowchart LR
  subgraph Browser
    EXT[extension: genesis key set, site-list, verifier]
    PAGE[web page]
  end
  subgraph Gateways["Gateway pool members (k chosen)"]
    G1[gateway A]
    G2[gateway B]
  end
  NET[directory, log, services]
  PAGE -->|asks| EXT
  EXT -->|HTTPS, WebSocket, TLS 1.3| G1
  EXT -->|cross-check| G2
  G1 -->|network protocol| NET
  G2 -->|network protocol| NET
  G1 -->|envelopes and proofs| EXT
  EXT -->|verify against a co-signed checkpoint| EXT
```

## 2. Who serves

- The gateway API runs on members of the regional gateway
  pools ([roles.md](roles.md) §1 and §10, [ingress.md](ingress.md) §7),
  on the anycast address for the first request and on site unicast
  addresses after a `site-referral` ([ingress.md](ingress.md) §2).
- Gateway pool rules apply: pool draw, minimum tenure, custody rule. The
  gateway API adds a service rule: the gateway's uptime and bandwidth over
  the last epoch meet the governed minimums, or it stops serving the API
  (its other duties continue).
- A gateway never holds a browser user's keys and never signs on a user's
  behalf.

## 3. Choosing gateways and checking answers

1. The extension ships with the genesis key set and a `site-list`, and
   refreshes the list from the directory ([ingress.md](ingress.md) §5).
2. It picks k gateways of different related groups from the sites in the
   list, preferring lower latency and lower stated load, and verifies each
   gateway's certificate chain to the network CA with the gateway-seat
   attribute.
3. Every answer carries signed objects with their envelopes and a co-signed
   checkpoint, and an inclusion proof for each object whose kind is logged
   ([signed-objects.md](signed-objects.md) §5). The extension
   verifies signatures, proofs and the checkpoint's co-signatures, and
   refuses anything that fails.
4. **Cross-check.** The newest checkpoint and every answer the user acts
   on (an admission status, a capability record, a revocation) are
   confirmed by a second chosen gateway. Two consistent checkpoints of
   different sizes are checked by a consistency proof; two inconsistent
   ones are a `log-fork` the extension reports
   ([architecture.md](architecture.md) §8a).
5. **Failover.** A gateway that times out, fails verification or serves a
   checkpoint older than the staleness bound is dropped for the failover
   period and replaced by the next candidate.

```mermaid
sequenceDiagram
  autonumber
  participant E as Extension
  participant A as Gateway A
  participant B as Gateway B
  E->>A: TLS 1.3, verify gateway certificate to the network CA
  E->>A: GET record with proof
  A-->>E: envelope, inclusion proof, co-signed checkpoint
  E->>E: verify signatures, proof, co-signatures
  E->>B: GET latest checkpoint
  B-->>E: co-signed checkpoint
  E->>E: consistency proof between the two
  alt verification fails or checkpoints conflict
    E->>E: drop gateway, report log-fork if two signed roots conflict
  else consistent
    E->>E: show result with attested status
  end
```

## 4. API

### 4.1 HTTPS

| Group | Calls | Auth |
|---|---|---|
| Checkpoints | Latest co-signed checkpoint; consistency proof between two sizes | Anonymous |
| Directory | Record by key; records by publisher and kind; with inclusion proofs where the kind is logged | Anonymous |
| Search | Requirement query over listings ([posture-search.md](posture-search.md) §2) | Anonymous |
| Proofs | Log entry by index with inclusion proof; score proof for a subject ([reputation.md](reputation.md) §5) | Anonymous |
| Names | Resolve a network or custom name with its `dns-record` ([dns.md](dns.md) §3) | Anonymous |
| Account | WebAuthn sign-in begin and finish; sign-out; session list | Account |
| Publication | Submit an object the account has signed in the browser (records, ballots, votes); the gateway forwards it unchanged | Account |
| Agents and disputes | The account's agents and their state; the account's disputes and their evidence | Account |

- Every response that carries network data carries the envelopes and
  proofs needed to verify it. A response without them is not shown as
  verified.
- Errors are the network's typed refusals, carried unchanged in a JSON
  body with an HTTP status.

### 4.2 WebSocket

| Channel | Carries | Auth |
|---|---|---|
| `checkpoints` | Each new co-signed checkpoint | Anonymous |
| `records` | Changes to records the client subscribed to, with proofs | Anonymous |
| `search` | Updates to a saved requirement profile's results | Account |
| `account` | The account's ballots, disputes, agent alerts | Account |

- Ping interval and pong timeout are governed; a connection that misses
  the pong is closed.
- Subscriptions per connection and message size are bounded (§7).

## 5. Browser identity

- **Sign-in** uses the account's hardware authenticator through WebAuthn
  ([admission.md](admission.md) §1). The gateway relays the ceremony; the
  account's credential is verified against the account's logged
  authenticators.
- **Session.** A successful sign-in gives a session token bound to the
  extension's origin and the TLS connection, with the session lifetime.
  An account holds at most the governed number of sessions.
- **Signing.** Objects the account signs (votes, records, verdicts) are
  signed in the browser by the authenticator or the account key the user
  unlocks there. The extension stores no key in exportable form; the
  gateway sees only signed objects.
- **Services a user visits.** When a page's origin matches a network or
  custom name whose `service-record` the extension can verify, the
  extension shows the service's attested status from its attestation
  manifest ([posture-search.md](posture-search.md) §3). A page cannot
  claim a status the extension did not verify.

## 6. Rate limits per client class

The client classes and their base limits are those of
[ddos-protection.md](ddos-protection.md) §5.13; this section says how the
gateway API applies them. Before a session authenticates, the per-source
score and its /48 or /24 escalation apply
([ddos-protection.md](ddos-protection.md) §5.11).

| Class (§5.13) | Authenticated at the gateway API by | Requests | WebSocket connections | WebSocket messages | Publications |
|---|---|---|---|---|---|
| Anonymous | Nothing | 60 per minute per source, scaled by the source's score | 10 per source | 60 per minute per session | None |
| Browser extension | A signed-in session (§5) | 120 per minute per account, times 1.0 to 2.0 by the account's tier | 10 per account | 600 per minute per session | Within the account's quota in cost units ([ddos-protection.md](ddos-protection.md) §5.12) |
| Account | The account key or a WebAuthn assertion on each request | The account's quota in cost units | 20 per account | 600 per minute per session | Within the account's quota |
| Light node | Its `light-identity` ([light-nodes.md](light-nodes.md) §2) | The `light` tier limits ([light-nodes.md](light-nodes.md) §4) | 8 per light identity | 600 per minute per session | Within its account's quota |
| Node | Its admission certificate | As §5.13 for nodes | 50 streams per peer | — | Within its group's quota |
| Pool member and gateway | A pool member's key or gateway certificate | Served first, its pool's own limits | Per pool | — | Forwarded objects only |

- **Over the limit.** The gateway answers HTTP 429 with `Retry-After` and
  the network's typed refusal: `rate-limited` for a class limit,
  `quota-exceeded` for a spent quota ([architecture.md](architecture.md) §8f); WebSocket messages over the
  limit are dropped with the same refusal as a notice, and a connection
  that keeps sending is closed.
- **Headers.** Responses carry the current limit, remaining count and
  reset time in standard rate-limit fields **[confirm against the IETF
  RateLimit header fields draft in use]**.
- **Under attack.** Shedding follows the order of
  [ddos-protection.md](ddos-protection.md) §5.6. Light identities are
  authenticated sessions but are shed before other authenticated sessions
  ([light-nodes.md](light-nodes.md) §4).

## 7. Transport and request security

| Item | Rule |
|---|---|
| TLS | 1.3 only, with the hybrid key exchange X25519MLKEM768 **[confirm against the TLS library in use]**; no 0-RTT |
| Certificate | Gateway certificate under the network CA with the gateway-seat attribute; the extension checks it itself |
| HSTS | Max-age 1 year, include subdomains |
| Content security | `default-src 'none'; frame-ancestors 'none'`; `nosniff` |
| CORS | Allowed origins: the extension's published origins and the network's own web origins, from the governed list |
| Request bounds | Body at most 1 MiB; query string at most 2,048 characters; JSON depth at most 10 |
| WebSocket bounds | Message at most 64 KiB; at most 50 subscriptions per connection |

## 8. The extension

- Manifest V3 for Chromium-based browsers and the equivalent for Firefox
  **[confirm]**. Permissions are limited to storage, the gateway origins
  and the active tab when the user asks for a service's status.
- No remotely loaded code. Releases are built reproducibly and signed by
  the maintainers; the release digest is published in the log.
- Features: browse and verify directory records, search listings, sign in
  and act for the account (votes, disputes, agents), and show the attested
  status of visited services. No wallet and no store: No token, no coin,
  no blockchain ledger.

## 9. First values

Every value below is governed, changed only by `rule-change`, and part of
the `network-genesis` input. Values marked **[confirm]** are proposed here.

| Parameter | First value |
|---|---|
| Gateways chosen (k) | 3 **[confirm]** |
| Gateway API service rule | Uptime ≥ 99.5 % and ≥ 100 Mbit/s over the last epoch |
| Checkpoint staleness bound | 2 checkpoint intervals **[confirm]** |
| Failover period | 15 minutes **[confirm]** |
| Session lifetime | 15 minutes, renewable for 12 hours **[confirm]** |
| Sessions per account | 5 |
| WebSocket ping, pong timeout | 30 seconds, 10 seconds **[confirm]** |
| Rate limits | §6, from the classes of [ddos-protection.md](ddos-protection.md) §5.13 |
| Request and WebSocket bounds | §7 |

## 10. Built on

- The gateway pool and the custody rule:
  [roles.md](roles.md) §1, §4 and §10.
- Anycast, site referral and the site list: [ingress.md](ingress.md) §2
  and §5.
- Quotas, client classes, per-source scores and shedding:
  [ddos-protection.md](ddos-protection.md) §5.6 and §5.11 to §5.13.
- Accounts and WebAuthn: [admission.md](admission.md) §1.
- Names: [dns.md](dns.md).
- This page is owned by the network's maintainers; its rows are in
  [SPEC.md](SPEC.md).
