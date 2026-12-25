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
| 3. Gateway DNS | Authoritative service for the network zone on the anycast address | Zone keys (§6) | Gateway pool members ([roles.md](roles.md) §1 and §10) |
| 4. Custom domains | A domain outside the network zone, proven by its holder and served by the network | The domain holder's key (§5) | Gateways, after NS delegation |

The network zone is the zone recorded for each network by
`network-environments` ([ingress.md](ingress.md) §1). Until that record
exists no zone name is fixed; this page writes `<zone>`, and examples use
`example.net`.

## 2. Node names

- Name: `<label>.node.<zone>`, where the label is the first 16 hex digits
  of the node ID, the digest of the node's two public keys
  ([admission.md](admission.md) §3).
- The name exists from the checkpoint that logs the node's `admission`
  and resolves to the endpoints in its current `node-record`
  ([directory.md](directory.md) §2). It has no separate record to sign.
- If a label is already taken, the later admission takes the next 16 hex
  digits of the same digest. The label is fixed for the node's life.
- A suspended or revoked node's name answers NXDOMAIN from that
  checkpoint on.

## 3. Records

A `dns-record` is a directory record kind ([directory.md](directory.md)
§2).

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
| A custom domain and names below it, down to any name with its own `domain-ownership` | The key named in its `domain-ownership` (§5) |

The directory refuses a `dns-record` whose signer is not the name's
controller with `signer-not-allowed`, as for every record
([directory.md](directory.md) §4).

### 3.1 Validation

A gateway, and any client that reads records itself, accepts a record only
if every check passes:

1. The signature verifies and the signer is the name's controller.
2. For a custom domain, its `domain-ownership` is current: not ended
   and not replaced, for this name.
3. The record has not expired, and its signing time is at most the future
   skew ahead of the verifier's clock.
4. Its sequence is higher than any already seen for the name and type
   under the current controller (no replay of an older record).
5. Size, TTL and lifetime are within bounds.

## 4. Gateway DNS

- **One implementation.** The DNS server, the zone signer and the
  validating resolver are the platform's, reached through its SDK
  ([contract.md](contract.md) #58, #63). The network supplies the records
  and the threshold key at the top of its zone (§6), and writes no second
  server, signer or resolver.
- Gateway pool members serve the network zone authoritatively on the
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
  V -->|pass| S[answer signed online with the gateway's two zone-signing keys]
  V -->|fail| N[NXDOMAIN or SERVFAIL]
  S --> C
  C -.->|then| T[connect and authenticate under the network CA]
```

## 5. Custom domains

### 5.1 Domain proof

The same proof serves custom domains and organization identity
([federation.md](federation.md) §2).

1. The account requests a proof for a domain. The network returns a
   32-byte challenge, valid for the challenge lifetime.
2. The domain holder publishes a TXT record at `_letstrust.<domain>`:
   the proof version, the challenge, the digest of the key that will
   control the domain, and a signature by that key over the challenge.
   The record stays published for as long as the proof is to hold.
3. The account submits the proof. Five checkers, admitted nodes of five
   related groups in distinct ASNs, assigned from the next co-signed
   checkpoint like probers ([reputation.md](reputation.md) §4), each read
   the record through the platform's validating resolver. DNSSEC is
   required: a checker reports an unsigned zone, or an answer that does
   not validate, as a refusal.
4. When at least three checkers report a matching record, the publishers
   append a `domain-ownership` object, counted at the publisher threshold:
   domain, controller key digest, the controlling account, the basis
   (`proof`) and the checkers' reports.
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
  N-->>A: challenge (32 bytes, valid 24 hours)
  A->>H: TXT _letstrust.example.com = version, challenge, key digest, signature
  A->>N: submit proof
  N-->>K: assignment from the next co-signed checkpoint
  K->>H: read through the validating resolver, DNSSEC required
  K->>N: signed reports
  N->>N: at least 3 of 5 match: domain-ownership at the publisher threshold
  N-->>A: domain-ownership (controller key)
  loop every re-check interval
    N-->>K: five newly assigned checkers
    K->>H: read the same record
    K->>N: signed reports, and the proof holds while 3 of 5 match
  end
```

### 5.2 Rules

- **One controller.** A domain has one current `domain-ownership`. When
  another account proves the same domain, the name moves at once, at the
  checkpoint that logs the new `domain-ownership`. There is no notice
  period: whoever controls the signed zone controls the name. Records
  signed by the earlier controller stop being served at that checkpoint.
- **A proof holds while its re-check passes.** Every re-check interval,
  five newly assigned checkers read the record again under the rules of
  §5.1. If fewer than three match, the check is retried after the retry
  cooldown, up to the retry count. If it still fails, the publishers
  append a `domain-ownership` with state `ended`, and records under the
  domain stop resolving at that checkpoint.
- **A name under a proven domain.** Another account gets one either way:
  - *By grant.* The domain's controller signs a grant of the name to that
    account and its key. The publishers append a `domain-ownership` with
    basis `grant` that names the parent. It ends when the controller
    revokes the grant, or when the parent domain ends or moves to another
    account.
  - *By its own proof.* The name is proven as in §5.1. It then no longer
    depends on the parent's `domain-ownership`, and it takes precedence
    over a grant.

  Either way the name becomes its own zone with its own keys, and the
  parent's controller no longer signs records at or below it.
- **Delegation.** To have gateways serve the domain, the holder delegates
  it by NS records at its registrar to the gateway names of the network
  zone, and publishes a DS record for its own key (§6). Without
  delegation, the holder may still point names at network services with
  CNAME records in its own DNS.

## 6. Signing

| Zone | Key-signing key | Zone-signing keys | Where held |
|---|---|---|---|
| Network zone | A long-lived FROST(Ed448, SHAKE256) group key of the CA pool, separate from the hourly issuing keys; DNSSEC algorithm 16 (Ed448) **[confirm resolver support]** | Two per gateway pool member, ECDSA P-256 (DNSSEC algorithm 13) and ML-DSA-44 (18), listed in the DNSKEY set the KSK signs; online signing with both | KSK shares as CA pool shares ([admission.md](admission.md) §6); ZSKs as role keys under the custody rule ([roles.md](roles.md) §4) |
| Federated organization zone | The organization's own key | The organization's own keys | The organization's control plane ([federation.md](federation.md) §4) |
| Custom domain | The domain holder's key | The domain holder's keys, or gateway ZSKs if it delegates signing; ECDSA P-256 and ML-DSA-44 by default | The holder's KMS, sealed to its hardware where it has a TPM |

- The network KSK is refreshed with every CA pool reshare without
  changing its public key; a KSK rollover is a scheduled change whose DS
  update at the parent zone the maintainers perform.
- The DNSKEY set is re-signed when the gateway pool changes; a lapsed
  gateway's ZSKs leave the set at the next re-signing, within the DNSKEY
  TTL.
- **Post-quantum.** Records carry an ML-DSA-44 signature beside the ECDSA
  P-256 one. The key at the top of the network zone is Ed448, because it is
  a threshold key, so the chain from the parent zone is classical at that
  step. This is acceptable because no identity rests on DNS: a forged
  answer leads only to a failed authentication.
- **Mixed algorithms.** The network zone's DNSKEY set holds Ed448 beside
  the two zone-signing algorithms, and the threshold key signs only that
  set. RFC 4035 §2.2 asks a signer to sign every record set with each
  algorithm in the DNSKEY set; RFC 6840 §5.11 tells validators to accept
  any one valid path. Whether the network zone may rely on that is open
  **[confirm]**.
- ML-DSA-44 signatures are about 2.4 KB, so a signed answer often exceeds
  the UDP size limit and is fetched over TCP (§4).

## 7. Threats

| Threat | Defence |
|---|---|
| Spoofed answers | DNSSEC on the network zone; every service authenticates under the network CA |
| Name hijack inside the zone | Only the name's controller may sign; the directory refuses others |
| Custom-domain takeover | DNSSEC required; proof by five checkers in distinct ASNs; periodic re-check. A takeover of the zone itself, at the registrar or its keys, moves the name at once; the holder recovers the zone and proves it again |
| Cache pollution | Validation of every record before caching; TTL bounds |
| Stale records | Expiry and maximum lifetime; suspended nodes answer NXDOMAIN |
| Replay of old records | Sequence numbers per name and type |
| Compromised gateway | It can lie only until its ZSKs leave the DNSKEY set; a client that checks records itself detects it; seat lapse by rule |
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
| Future skew | 5 seconds ([architecture.md](architecture.md) §8c.1) |
| Challenge lifetime | 24 hours |
| Checkers, agreement | 5; 3 must match |
| DNS propagation grace | 1 hour |
| Retry count, retry cooldown | 3; 4 hours |
| Re-check interval | 1 day **[confirm]** |

## 9. Built on

- Zone names: `network-environments` in [SPEC.md](SPEC.md), served as in
  [ingress.md](ingress.md) §1.
- Records: [directory.md](directory.md); signed objects:
  [signed-objects.md](signed-objects.md).
- The DNS server, zone signer, domain proof and validating resolver: the
  platform SDK ([contract.md](contract.md) #58, #59, #63).
- Signing keys: the CA pool of [admission.md](admission.md) §6 and the
  custody rule of [roles.md](roles.md) §4.
- Disputes over names are `naming` disputes ([disputes.md](disputes.md) §1).
- This page is owned by the network's maintainers; its rows are in
  [SPEC.md](SPEC.md).
