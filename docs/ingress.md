# letstrust.net — Ingress

> **Status: NORMATIVE** · Scope: rows `anycast-ingress`, `site-referral`; the generic origination row it consumes is the platform's
> Conflicts with this document are defects. Fix them here first.
> This repository never writes the network's AS number, its prefixes, site names or addresses; it describes them.

---

## 1. What runs where

- The network's IPv4 prefix is the anycast service prefix. Its IPv6 prefix is
  split into an anycast part, a unicast part per site, and node addresses.
- On anycast: DNS, directory bootstrap, device first contact, account creation
  and the API front door's first request.
- On a site's unicast address: every long-lived session (device and
  administrator sessions, log Raft, directory traffic between nodes).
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

## 3. Announce and withdraw

The platform's generic origination in `gatewayd` announces a configured
prefix only while three things hold: the site's health checks pass, the
gateway's own attestation verdict affirms, and a valid `announce-permit` is
held. The network issues permits to gateway seat holders, each signed by the
current role authority, with a short expiry, renewed while the seat holds.

| Rule | Behaviour |
|---|---|
| Health | The listeners answer, the site's control plane is reachable, the verdict passes |
| Hysteresis | Withdraw after a governed number of failed checks; re-announce after a governed number of passes and a hold-down |
| Floor | A site that sees no other announcer keeps announcing; the last announcer is never withdrawn by health |
| Verifier or log unreachable | The site keeps announcing on its last passing verdict until the governed grace window passes; a rejected verdict withdraws at once |
| Load | Never a reason to withdraw ([ddos-protection.md](ddos-protection.md) §5.1) |
| Permit expired | Withdraw; the floor still applies |
| Process crash | The routing owner alone withdraws; a crashed speaker withdraws nothing by itself |

## 4. Routing security

- Route origin authorisations with exact maximum lengths for every announced
  prefix.
- A hijacker can drop traffic but not impersonate a service: every service
  authenticates with a network CA certificate.

## 5. Bootstrap

Two paths: the anycast address, and a signed `site-list` shipped in every
network-agent image and refreshed from the directory. A client uses the list
when anycast fails.

## 6. Nodes without public addresses

A node without a public address may receive an address from the IPv6 node
range tunnelled from a site. The tunnel protocol, packet size and per-site
capacity are set in the row's engineering page before stage 1. A node with no
IPv6 path is not a cell host.
