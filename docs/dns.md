# letstrust.net — Names and DNS

> **Status: NORMATIVE** · Scope: rows `node-names`, `dns-records`, `gateway-dns`, `custom-domains`, `dns-signing`
> Conflicts with this document are defects. Fix them here first.
> Every node and service has a name that resolves through ordinary DNS. DNS finds things; it never proves who they are. Every service still authenticates under the network CA, and every record is a signed object a client can check itself.

---

## 1. Layers

| Layer | What | Signed by | Served by |
|---|---|---|---|
| 1. Node names | One name per admitted node, from its key | Derived from the `node-record`; zone signed (§6) | Gateways (§4) |
| 2. Records | `dns-record` objects in the directory: A, AAAA, CNAME, TXT, SRV, MX, HTTPS | The name's controller (§3) | Gateways, from the directory |
| 3. Gateway DNS | Authoritative service for the network zone on the anycast address | Zone keys (§6) | Gateway seat holders ([roles.md](roles.md) §1 and §10) |
| 4. Custom domains | A domain outside the network zone, proven by its holder and served by the network | The domain holder's key (§5) | Gateways, after NS delegation |

The network zone is the zone recorded for each network by
`network-environments` ([ingress.md](ingress.md) §1). Until that record
exists no zone name is fixed; this page writes `<zone>`, and examples use
`example.net`.

## 2. Node names

- Name: `<label>.node.<zone>`, where the label is the first 16 hex digits
  of the digest of the node's identity key.
- The name exists from the checkpoint that logs the node's `admission`
  and resolves to the endpoints in its current `node-record`
  ([directory.md](directory.md) §2). It has no separate record to sign.
- If a label is already taken, the later admission takes the next 16 hex
  digits of the same digest. The label is fixed for the node's life.
- A suspended or revoked node's name answers NXDOMAIN from that
  checkpoint on.

## 3. Records

A `dns-record` is a directory record kind (proposed for
[directory.md](directory.md) §2).

| Field | Rule |
|---|---|
| Name | Under `<zone>` or under a proven custom domain (§5) |
| Type | A, AAAA, CNAME, TXT, SRV, MX, HTTPS |
| Data | Per type, at most the record size bound |
| TTL | Between the minimum and maximum TTL |
| Sequence, expiry | As every signed object ([signed-objects.md](signed-objects.md) §4); at most the record lifetime |
| Controller | The key allowed to sign this name (below) |

| Name | Controller |
|---|---|
| `<label>.node.<zone>` and names below it | The node's key |
| `<service>.svc.<zone>` | The publisher of the matching `service-record` |
| A custom domain and names below it | The key named in its `domain-ownership` (§5) |

The directory refuses a `dns-record` whose signer is not the name's
controller with `signer-not-allowed`, as for every record
([directory.md](directory.md) §4).

### 3.1 Validation

A gateway, and any client that reads records itself, accepts a record only
if every check passes:

1. The signature verifies and the signer is the name's controller.
2. For a custom domain, its `domain-ownership` is current: not expired,
   not revoked, for this name.
3. The record has not expired, and its signing time is at most the future
   skew ahead of the verifier's clock.
4. Its sequence is higher than any already seen for the name and type
   (no replay of an older record).
5. Size, TTL and lifetime are within bounds.

## 4. Gateway DNS

- Gateway seat holders serve the network zone authoritatively on the
  anycast address, port 53, over UDP and TCP
  ([ingress.md](ingress.md) §1 and §7). DNS over TLS and DNS over HTTPS on the
  same address are optional per network **[confirm]**.
- Answers come from the gateway's view of the directory at its latest
  co-signed checkpoint. A gateway caches records up to their TTL and
  re-validates them on refresh.
- **Not an open resolver.** Gateways answer only for the network zone and
  delegated custom domains. Recursive resolution for other names is
  served only to authenticated accounts and admitted nodes, under their
  quotas, so the anycast address cannot be used for reflection
  ([ddos-protection.md](ddos-protection.md) §5.7).
- Response size from an unvalidated source is bounded as for every
  anycast listener; large answers set the truncation bit so the client
  retries over TCP.

```mermaid
flowchart LR
  C[client resolver] -->|query, UDP or TCP 53| G[gateway on anycast]
  G --> Z{name in the network zone or a delegated domain?}
  Z -->|no, unauthenticated| R[REFUSED]
  Z -->|yes| D[directory view at the latest co-signed checkpoint]
  D --> V[validation §3.1]
  V -->|pass| S[answer signed online with the gateway's zone-signing key]
  V -->|fail| N[NXDOMAIN or SERVFAIL]
  S --> C
  C -.->|then| T[connect and authenticate under the network CA]
```

## 5. Custom domains

### 5.1 Domain proof

The same proof serves custom domains and organization identity
([federation.md](federation.md) §2).

1. The account requests a proof for a domain apex. The network returns a
   32-byte challenge, valid for the challenge lifetime.
2. The domain holder publishes a TXT record at `_letstrust.<domain>`:
   the proof version, the challenge, the digest of the key that will
   control the domain, and a signature by that key over the challenge.
3. The account submits the proof. Five checkers, admitted nodes of five
   related groups in distinct ASNs, assigned from the next co-signed
   checkpoint like probers ([reputation.md](reputation.md) §4), each query
   the domain's authoritative servers and validate DNSSEC where the
   domain has it.
4. When at least three checkers report a matching record, the publishers
   append a `domain-ownership` object, counted at the publisher threshold:
   domain, controller key digest, the controlling account, the checkers'
   reports, expiry.
5. Failed attempts may be retried after the retry cooldown, up to the
   retry count per challenge.

```mermaid
sequenceDiagram
  autonumber
  participant A as Account
  participant N as Network (log, publishers)
  participant H as Domain's DNS
  participant K as Five checkers
  A->>N: request proof for example.com
  N-->>A: challenge (32 bytes, expiry)
  A->>H: TXT _letstrust.example.com = version, challenge, key digest, signature
  A->>N: submit proof
  N-->>K: assignment from the next co-signed checkpoint
  K->>H: query, validate DNSSEC where present
  K->>N: signed reports
  N->>N: at least 3 of 5 match: domain-ownership at the publisher threshold
  N-->>A: domain-ownership (controller key, expiry)
```

### 5.2 Rules

- **One controller.** A domain has one current `domain-ownership`. A new
  proof for the same domain by another account replaces it only after the
  replacement notice period, during which the current controller may
  re-prove; this blocks a quick takeover after a registrar compromise.
- **Expiry and renewal.** A `domain-ownership` expires after the ownership
  lifetime. It may be renewed from the renewal lead time before expiry by
  the same proof. Records under an expired domain stop resolving.
- **Apex only.** Proofs are for a registrable domain (the Public Suffix
  List **[confirm]** decides). A subdomain is covered by its apex's proof
  and is never proven on its own.
- **Delegation.** To have gateways serve the domain, the holder delegates
  it by NS records at its registrar to the gateway names of the network
  zone, and publishes a DS record for its own key (§6). Without
  delegation, the holder may still point names at network services with
  CNAME records in its own DNS.

## 6. Signing

| Zone | Key-signing key | Zone-signing keys | Where held |
|---|---|---|---|
| Network zone | A long-lived FROST(Ed448, SHAKE256) group key of the CA pool, separate from the hourly issuing keys; DNSSEC algorithm 16 (Ed448) **[confirm resolver support]** | One per gateway seat holder, listed in the DNSKEY set the KSK signs; online signing | KSK shares as CA pool shares ([admission.md](admission.md) §6); ZSKs as role keys under the custody rule ([roles.md](roles.md) §4) |
| Federated organization zone | The organization's own key | The organization's own keys | The organization's control plane ([federation.md](federation.md) §4) |
| Custom domain | The domain holder's key | The domain holder's keys, or gateway ZSKs if it delegates signing | The holder's KMS, sealed to its hardware where it has a TPM |

- The network KSK is refreshed with every CA pool reshare without
  changing its public key; a KSK rollover is a scheduled change whose DS
  update at the parent zone the maintainers perform.
- The DNSKEY set is re-signed when gateway seats change; a lapsed
  gateway's ZSK leaves the set at the next re-signing, within the DNSKEY
  TTL.
- DNSSEC has no post-quantum algorithm today. This is acceptable because
  no identity rests on DNS: a forged answer leads only to a failed
  authentication.

## 7. Threats

| Threat | Defence |
|---|---|
| Spoofed answers | DNSSEC on the network zone; every service authenticates under the network CA |
| Name hijack inside the zone | Only the name's controller may sign; the directory refuses others |
| Custom-domain takeover | Proof by five checkers in distinct ASNs; replacement notice period; expiry |
| Cache pollution | Validation of every record before caching; TTL bounds |
| Stale records | Expiry and maximum lifetime; suspended nodes answer NXDOMAIN |
| Replay of old records | Sequence numbers per name and type |
| Compromised gateway | It can lie only until its ZSK leaves the DNSKEY set; a client that checks records itself detects it; seat lapse by rule |
| Reflection through port 53 | Not an open resolver; response size limits |

## 8. First values

Every value below is governed, changed only by `rule-change`, and part of
the `network-genesis` input. Values marked **[confirm]** are proposed here.

| Parameter | First value |
|---|---|
| Node label length | 16 hex digits **[confirm]** |
| Record lifetime | 7 days **[confirm]** |
| TTL bounds | 60 seconds to 1 day **[confirm]** |
| Record size bound | 4 KiB **[confirm]** |
| Future skew | 5 minutes |
| Challenge lifetime | 24 hours |
| Checkers, agreement | 5; 3 must match |
| DNS propagation grace | 1 hour |
| Retry count, retry cooldown | 3; 4 hours |
| Ownership lifetime | 90 days |
| Renewal lead time | 30 days **[confirm]** |
| Replacement notice period | 7 days **[confirm]** |

## 9. Built on

- Zone names: `network-environments` in [SPEC.md](SPEC.md), served as in
  [ingress.md](ingress.md) §1.
- Records: [directory.md](directory.md); signed objects:
  [signed-objects.md](signed-objects.md).
- Signing keys: the CA pool of [admission.md](admission.md) §6 and the
  custody rule of [roles.md](roles.md) §4.
- Disputes over names are `naming` disputes ([disputes.md](disputes.md) §1).
- This page is owned by the network's maintainers; its rows are in
  [SPEC.md](SPEC.md).
