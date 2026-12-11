# letstrust.net — Ingress

> **Status: NORMATIVE** · Scope: rows `anycast-ingress`, `site-referral`; the generic origination row it consumes is go-trusted-platform `anycast-origination` ([contract.md](contract.md) #31)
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
  by `network-environments`. No client trusts a DNS answer for identity; every
  service authenticates under the network CA.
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
  the chain to the network CA and the network ID, so a lapsed seat's key stops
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
held. The network issues permits to gateway seat holders. An
`announce-permit` is signed by the publisher threshold ([roles.md](roles.md))
over the gateway's current `seat` outcome in the fold at a co-signed
checkpoint, and names the gateway node and that checkpoint. Its expiry is a
governed parameter (first value one hour); a gateway whose seat holds renews
it on request. `gatewayd` verifies a permit against the publisher set at the
named checkpoint, so a removed seat gets no new permit and its last one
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
  when its seat is granted and revoked when the seat lapses; the runbook is
  part of `network-operations`.
- A hijacker can drop traffic but not impersonate a service: every service
  authenticates with a network CA certificate.

## 5. Bootstrap

Two paths: the anycast address, and a signed `site-list` shipped in every
network-agent image and refreshed from the directory. A client uses the list
when anycast fails.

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
