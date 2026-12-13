# letstrust.net — Ingress

> **Status: NORMATIVE** · Scope: rows `anycast-ingress`, `site-referral`, `gateway-pool`, `node-relay`; the generic origination row it consumes is go-trusted-platform `anycast-origination` ([contract.md](contract.md) #31)
> Conflicts with this document are defects. Fix them here first.
> This repository never writes the network's AS number, its prefixes, site names or addresses; it describes them.

---

## 1. What runs where

- The network's IPv4 prefix is the anycast service prefix. Its IPv6 prefix is
  split into an anycast part, a unicast part per site, and node addresses.
- On anycast: DNS, directory bootstrap, device first contact, account creation
  and the API front door's first request.
- On a site's unicast address: every long-lived device and administrator
  session and the log's Raft traffic. Directory traffic runs between directory
  nodes at the endpoints in their `node-record`.
- Gateways serve the authoritative, DNSSEC-signed zone for the names recorded
  by `network-environments` ([dns.md](dns.md)). No client trusts a DNS
  answer for identity; every service authenticates under the network CA.
- At stages 0 to 2 only letstrust.net's sites announce; operators announcing
  the prefix waits for a routing-registry and legal review.

## 2. From anycast to a site

1. The client opens a QUIC connection to the anycast address.
2. The gateway answers. For anything needing a long session it returns a
   `site-referral`: the site's unicast addresses and a validity period, signed
   with the gateway's referral key.
3. The client verifies it, connects to a listed address and closes the
   anycast connection.
4. If a route change moves the anycast connection, the connection fails and
   the client starts again. Every anycast exchange is idempotent.

A referral that fails verification or has expired is discarded and the client
starts again.

- **Referral key.** The referral key is certified by the network CA with a
  gateway-seat attribute and an expiry no later than the gateway's current
  `announce-permit`. A referral carries that certificate. The client checks
  the chain to the network CA and the network ID, so a lapsed member's key stops
  verifying when its certificate expires.
- **Which sites.** A gateway refers only to sites whose health passes,
  preferring its own. It never refers to a site under delisting or suspension
  at the current checkpoint, and lists at least two sites when two are
  healthy.
- **Inside a site.** Packets are steered to the host that owns a connection by
  its connection ID (QUIC load-balancer connection IDs **[confirm]** at a
  pinned revision), or the site runs one anycast host per routing path.

## 3. Announce and withdraw

The platform's generic origination in `gatewayd` announces a configured
prefix only while three things hold: the site's health checks pass, the
gateway's own attestation verdict affirms, and a valid `announce-permit` is
held. The network issues permits to active members of the gateway pool
(§7). An `announce-permit` is signed by the publisher threshold
([roles.md](roles.md) §5) over the gateway's membership in the current
`pool-roster` ([roles.md](roles.md) §6) in the fold at a co-signed
checkpoint, and names the gateway node, that checkpoint and the gateway's
steering weight (§7). Its expiry is a
governed parameter (first value one hour); a gateway whose pool membership holds renews
it on request. `gatewayd` verifies a permit against the publisher set at the
named checkpoint, so a removed member gets no new permit and its last one
expires within the permit lifetime.

| Rule | Behaviour |
|---|---|
| Health | The listeners answer, the site's control plane is reachable, the verdict passes |
| Hysteresis | Withdraw after a governed number of failed checks; re-announce after a governed number of passes and a hold-down |
| Floor | A site that sees no other announcer keeps announcing; the last announcer is never withdrawn by health **[confirm]** |
| Verifier or log unreachable | The site keeps announcing on its last passing verdict until the governed grace window passes; a rejected verdict withdraws at once |
| Load | Never a reason to withdraw ([ddos-protection.md](ddos-protection.md) §5.1) |
| Permit expired | Withdraw; the floor still applies **[confirm]** |
| Process crash | The routing owner alone withdraws; a crashed speaker withdraws nothing by itself |

## 4. Routing security

- Route origin authorisations with exact maximum lengths for every announced
  prefix.
- A route origin authorisation for a gateway operator's origin is created
  when it joins the gateway pool and revoked when its membership lapses; the runbook is
  part of `network-operations`.
- A hijacker can drop traffic but not impersonate a service: every service
  authenticates with a network CA certificate.
- **Monitoring.** Each site watches public route collectors for the network's
  prefixes. An origin other than an announcing site, or a more-specific
  prefix, raises an alarm on the network status within minutes
  **[confirm: collector coverage and delay]**; clients then fall back to the
  signed site list (§5).

## 5. Bootstrap

Two paths: the anycast address, and a signed `site-list` shipped in every
network-agent image and refreshed from the directory. A client uses the list
when anycast fails. Either path leads to gateways of the regional gateway
pools (§7).

A `site-list` carries the chain of `key-set-change` objects from the genesis
key set to its signer, so a client verifies it from the key set in its image.
Its directory `owner` is the network ID, which never rotates, and its payload
is the sites' unicast addresses and listening ports, with a governed maximum
count.

## 6. Nodes without public addresses

A node without a public address may receive an address from the IPv6 node
range tunnelled from a site. The tunnel protocol, packet size and per-site
capacity are set in the `network-offering` row before stage 1. A node with no
IPv6 path is not a cell host.

A node that has neither a public address nor a tunnel is reached by relay
([architecture.md](architecture.md) §8e):

- It holds reservations with up to 3 relay nodes in different ASNs and
  names them in its `node-record` ([directory.md](directory.md) §2).
- A peer reaches it by opening a QUIC session through a named relay. The
  session is end to end between the two nodes, both authenticated by
  admission certificates; the relay forwards ciphertext and sees only the
  two endpoints and the volume.
- The pair then tries a direct path by simultaneous open and moves the
  session to it when it works **[confirm: QUIC connection migration and
  hole-punching support in the library in use]**.
- A relay serves at most a governed number of reservations and bytes per
  reservation per hour; reservations are refused with `quota-exceeded` past
  either. Relaying needs no pool membership: a relay is a node holding the
  Network host rule role ([roles.md](roles.md) §1).
- A relayed node holds no pool role whose duty needs inbound first
  contact (gateway) and is not a cell host.

## 7. Gateway pool

The gateways are a pool sized by percentage per region, with the pool
values, caps and failover of [roles.md](roles.md) §5, §7, §8 and §10. The
pool grows with the network.

- **Eligibility.** At least 60 days admitted, the gateway uptime minimum,
  reachable from the probes of at least 3 regions, and able to originate the
  anycast prefix under §3 and §4 (from stage 3; until then only
  letstrust.net's sites announce, §1).
- **Diversity.** The caps of [roles.md](roles.md) §7 and the extra gateway
  caps of [roles.md](roles.md) §10.
- **Client steering.** A client that has the signed site list or a cached
  gateway set picks first contact by VRF over its own identity (or a random
  value, when it has none) and the hour, among gateways of at least 3
  regions, with at most 2 gateways of one ASN in its set. Anycast covers
  clients with no set.
- **Traffic share.** Each `announce-permit` carries a steering weight. The
  publishers set it from the probes so that no gateway operator carries more
  than 15 % of a region's first-contact traffic; an operator over the share
  gets a lower weight at its next permit, and sites lengthen the AS path of
  an overweight announcement **[confirm: AS-path prepending as a steering
  tool]**.
- **Browsers.** The gateway pool also serves the browser gateway's API
  ([browser-gateway.md](browser-gateway.md) §2).

## 8. Forwarding probes

The probes of [reputation.md](reputation.md) §4 also test the gateway's
forwarding, not only its liveness.

- Each epoch the checkpoint assigns `k` probers from other related groups,
  regions and ASNs to each gateway. Each prober sends canary first-contact
  requests through anycast and through the gateway's unicast address, at
  times the gateway cannot predict, indistinguishable from client requests.
- A canary checks that the gateway answers, refers to a healthy site that is
  neither delisted nor suspended (§2), returns a referral that verifies, and
  forwards within the latency target.

| Signal (median of the `k` probers) | Flag at (first value) **[confirm]** |
|---|---|
| Dropped or unanswered canaries | More than 10 % in one epoch |
| Wrong or unverifiable referrals | Any, confirmed by 2 probers |
| Latency variance | More than 500 ms |
| Referral skew: one site over its share without cause | Entropy of referred sites below 0.5 |

- A flagged gateway gets a lower steering weight at once and lapses after
  the duty count of [roles.md](roles.md) §11. A wrong referral confirmed by
  2 probers is a proven fault: the gateway lapses at the next checkpoint,
  with the penalties of [reputation.md](reputation.md) §8.
- A gateway that lapses twice in 90 days is barred from the gateway pool for
  30 days.
- More than 100 new gateway candidacies in one hour raise the promotion
  anomaly alarm ([roles.md](roles.md) §11).

## 9. Drain, withdrawal and failover

- **Planned exit.** A gateway leaving the pool (term end, lapse, its
  operator's choice) drains: it stops accepting new first contact, gives
  existing exchanges 60 seconds to finish, then withdraws.
- **Withdrawal notice.** Before it withdraws it signs a `withdrawal-notice`:
  the gateway, the reason, the time of withdrawal, and 5 alternate gateways
  from at least 3 regions drawn from the current roster. Clients and sites
  verify the notice against the roster and use the alternates. It travels by
  broadcast ([architecture.md](architecture.md) §8e).
- **Grace.** A gateway lapsed for a duty (not for a proven fault) keeps its
  permit for 1 hour of grace to drain; a gateway lapsed for a proven fault
  loses its permit at once and its referral key stops verifying when its
  certificate expires (§2).
- **Failover.** A gateway that stops answering is withdrawn by its routing
  owner (§3); anycast moves its clients to the next site. The next standby
  is promoted by [roles.md](roles.md) §8; a region below its floor borrows
  from the adjacent region ([roles.md](roles.md) §10).
- **Clients.** A client whose gateway fails retries anycast, then the
  alternates it holds, then the signed site list (§5).
