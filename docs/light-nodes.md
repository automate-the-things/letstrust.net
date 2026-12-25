# letstrust.net — Light nodes

> **Status: NORMATIVE** · Scope: rows `light-identity`, `light-limits`, `light-penalties`
> Conflicts with this document are defects. Fix them here first.
> A light node is a device that runs the network agent without qualifying attestation: a phone, a laptop without a usable TPM, a board whose hardware root is not on the trust-root list. It may use the network. It never holds a seat or a role, and never holds anyone else's data or secrets.

---

## 1. Two tiers

| | Admitted node | Light node |
|---|---|---|
| Evidence | `enroll-01` with a hardware root on the trust-root list ([admission.md](admission.md) §3) | None about hardware; an account's authenticator and a puzzle |
| Identity | Composite node identity certified by the network CA | A light key certified by its controlling account (§2) |
| Score | `node` score ([reputation.md](reputation.md) §1) | None of its own |
| Roles and seats | By rule or pool draw ([roles.md](roles.md) §1) | Never |
| Others' data, keys, replicas | When its role allows | Never |
| Quota tier | Floor, standard, established ([ddos-protection.md](ddos-protection.md) §5.3) | `light`, below floor (§4) |

A node whose hardware root later qualifies enrols by `enroll-01` as a new
admitted node. Its light history counts for nothing toward tenure or score.

```mermaid
flowchart TD
  S[device starts the network agent] --> Q{hardware root on the trust-root list and enroll-01 passes?}
  Q -->|yes| AD[admitted node: network CA certificate, may earn roles]
  Q -->|no| A{account with a hardware authenticator?}
  A -->|no| N[client only through a gateway: browser-gateway.md]
  A -->|yes| P[solve the light puzzle]
  P --> L[light-identity: light key certified by the account key, logged]
  L --> U[use the network under the light limits]
  U -->|rate or replay violation| PEN[penalty ladder §5]
  U -->|qualifying hardware later| AD
```

## 2. Light identity

- The device generates a light key. The key is hybrid, like account keys
  ([admission.md](admission.md) §9), and stays on the device.
- An administrator authenticator of the controlling account signs a
  `light-identity` object with the account key: light key, device class
  (statement only), expiry. It is logged. Before signing, the device
  presents a solved light puzzle bound to the light key.
- Peers authenticate a light node by its light key and the
  `light-identity` chain to the account; they never treat it as admitted.
  The network CA does not certify light keys.
- A light identity lives at most the light identity lifetime and is
  renewed with a new puzzle.
- An account controls at most the governed number of light identities.

## 3. What a light node may and may not do

| May | May not |
|---|---|
| Read the directory and the log; look up records through directory nodes as a client | Be stored in other nodes' routing tables as a record holder, or hold directory records for others |
| Use services, storage and capacity offered to its account, as a consumer | Hold other parties' ciphertext, keys, cell replicas or evidence |
| Publish records its controlling account may sign, under the account's quotas | Hold any rule role (directory node, prober, storage host, relay, publisher and the rest) |
| Run the account's agents in the `minimal` scope ([agents.md](agents.md) §3) | Hold any seat, join any pool draw, take part in a DKG or reshare |
| Hold the account's own data and keys, for that account | Co-sign checkpoints, witness evidence, or sign any object that others rely on as attested |
| Reach other nodes directly over QUIC, and through the IPv6 node range when tunnelled ([ingress.md](ingress.md) §6) | Earn a `node` score, or raise its account's `member` score by its activity |
| | Vote: accounts vote, and a light node adds nothing to its account's weight |

- Operators may not list light nodes in a `resource-record` or an
  `offer-record`: capacity on the network comes from admitted nodes.
- A light node does no verifiable work and holds no computing class
  ([computing-classes.md](computing-classes.md) §2). As a client it is
  refused by the client eligibility tiers `standard`, `high` and `maximum`
  and admitted by `open` and `basic`
  ([resource-offering.md](resource-offering.md) §6b).
- This list matches the light participation of [modes.md](modes.md) §6; a
  light node's limits are those of its client class
  ([ddos-protection.md](ddos-protection.md) §5.13).
- A light node's misbehaviour is attributed to its controlling account
  and can be a dispute against that account ([disputes.md](disputes.md)).

## 4. Rate limits and scrutiny

Light nodes sit in the `light` quota tier, below the floor tier of
admitted identities.

| Limit | `light` tier |
|---|---|
| Directory lookups | 60 per minute per light identity |
| Directory writes | 10 per hour, within the account's record quota |
| New QUIC connections | 10 per minute per light identity |
| Concurrent connections | 8 per light identity |
| Bytes from storage and services | As the offer sets, and at most the light byte cap per day |
| Per address | Pre-authentication limits and the per-source score apply first ([ddos-protection.md](ddos-protection.md) §5.2, §5.11) |

| Scrutiny level | When | Effect |
|---|---|---|
| Standard | Normal load | The limits above |
| Elevated | Load above the elevated threshold, or the account below `member` 0.3 | Limits at 50 %; a puzzle on every new session |
| Maximum | Under attack ([ddos-protection.md](ddos-protection.md) §6) | Limits at 10 % |

At every level, light traffic is shed before accounts and devices
([ddos-protection.md](ddos-protection.md) §5.6).

## 5. Penalties

| Violation | First | Second | Third |
|---|---|---|---|
| Rate violation (sustained excess after a refusal) | 1-hour block of the light identity | 24-hour block | Light identity revoked |
| Replay (a reused nonce or signed request) | 24-hour block | 7-day block | Light identity revoked |
| Sybil pattern (many light identities from one account or address range acting together) | All of them revoked; the account's light limit drops to 1 for the repeat window | — | — |

- Counts reset after the repeat window with no violation.
- A revoked light identity is logged as `light-revoked`. The account may
  certify a new one only after the block ends, and with a new puzzle.

## 6. Unknown hardware

A device whose hardware root is not listed may still be the start of a new
trust root.

- An operator collects evidence from such devices running as light nodes
  over the observation period: the root's certificates, platform
  measurements and their stability.
- The evidence supports a `trust-root-change` ballot
  ([trust-roots.md](trust-roots.md) §4). Only a counted outcome adds the
  root; until then the devices stay light nodes.

## 7. First values

Every value below is governed, changed only by `rule-change`, and part of
the `network-genesis` input. Values marked **[confirm]** are proposed here.

| Parameter | First value |
|---|---|
| Light identity lifetime | 30 days **[confirm]** |
| Light identities per account | 5 **[confirm]** |
| Light puzzle | The account-creation puzzle at its current difficulty ([ddos-protection.md](ddos-protection.md) §5.2) **[confirm]** |
| `light` tier limits | §4 **[confirm]** |
| Light byte cap | 10 GiB per day **[confirm]** |
| Elevated scrutiny | Limits at 50 % with a puzzle per session |
| Maximum scrutiny | Limits at 10 % |
| Penalty ladder | §5 |
| Repeat window | 90 days **[confirm]** |
| Observation period for unknown hardware | 180 days |

## 8. Built on

- Accounts and authenticators: [admission.md](admission.md) §1.
- Quota tiers, puzzles, shedding and client classes:
  [ddos-protection.md](ddos-protection.md) §5.2, §5.3, §5.6, §5.13.
- Trust-root changes: [trust-roots.md](trust-roots.md) §4.
- This page is owned by the network's maintainers; its rows are in
  [SPEC.md](SPEC.md).
