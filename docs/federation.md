# letstrust.net — Federation and organization identity

> **Status: NORMATIVE** · Scope: rows `org-identity`, `federation-agreements`, `federated-sso`
> Conflicts with this document are defects. Fix them here first.
> An organization proves its identity once, by a DNS proof, and the network uses that identity to cap any one organization's share of every pool. An organization that runs its own certificate authority and identity provider can link them to its partners and to the network without giving up control of either. Network admission never changes: a node is admitted by its hardware evidence, not by any organization's word.

---

## 1. Three parts

| Part | What it gives | Required for |
|---|---|---|
| Organization identity (§2) | A verified organization behind accounts and related groups | The organization cap of every pool; declaring affiliation |
| Federation agreements (§3, §4) | Signed trust between two organizations' certificate authorities and policies | Cross-organization services, device profiles, policy recognition |
| Single sign-on (§5) | An organization's identity provider vouches for its people to its own and partners' services | Convenience for organizations' services; never for network actions |

## 2. Organization identity

### 2.1 The record

| Field | Meaning |
|---|---|
| Organization ID | Digest of the network ID and the proven domain apex |
| Domain | The registrable domain, proven by the domain proof ([dns.md](dns.md) §5.1) with the TXT label `_letstrust-org.<domain>` |
| Administrators | Accounts that may sign for the organization |
| Linked accounts and related groups | Each link signed by an organization administrator and by the account |
| Display name | A statement; never used for any decision |
| State | Holds while the proof's periodic re-check passes ([dns.md](dns.md) §5.2) |

The `org-identity` object is appended by the publishers at their
threshold, from the checkers' reports, like a `domain-ownership`. Links
and removals are `org-link` and `org-unlink` entries.

### 2.2 Lifecycle

```mermaid
stateDiagram-v2
  [*] --> Pending: proof requested
  Pending --> Active: 3 of 5 checkers match
  Pending --> Rejected: proof fails after retries
  Active --> Active: periodic re-check passes
  Active --> Suspended: affiliation or naming dispute upheld, or the re-check fails after its retries
  Suspended --> Active: proof restored or appeal reverses
  Active --> Lapsed: withdrawn, or another organization proves the domain
  Suspended --> Terminated: grace ends without restoration
  Lapsed --> [*]
  Terminated --> [*]
```

- A lapsed or terminated organization's links stay in the log. For the
  organization cap they keep counting for the cap memory period, so
  letting a proof lapse does not free seats at once.

### 2.3 Use in the diversity caps

- The organization cap of every pool ([roles.md](roles.md) §7) counts the
  seats held by nodes of related groups linked to one organization. A
  draw that would break it skips to the next candidate.
- A seat candidate's operator declares its organization, or declares
  itself independent. A declaration is a statement; a false one is an
  `affiliation` dispute ([disputes.md](disputes.md) §1).
- Two operators linked to one organization are not merged into one
  related group by this alone. They are capped together, which is the
  point.
- **Evidence of undeclared links.** The same domain in two operators'
  proofs, account recovery contacts in one domain, or shared signing
  infrastructure is evidence for an `affiliation` dispute.

## 3. Federation agreements

A `federation-agreement` is a signed object between two organizations.

| Field | Rule |
|---|---|
| Parties | Two active organization IDs |
| Direction | `bilateral`, or `unilateral` (only the issuer trusts the subject) |
| Scope | Any of `sso`, `cross-certification`, `policy-recognition`, `device-profiles`, `service-discovery` |
| CA links | Each party's CA certificate digest and the cross-certificate it issues to the other |
| Constraints | Name constraints (permitted and excluded names), permitted purposes, maximum path length 1 |
| Attribute mapping | For `sso`: which assertion attributes map to which service roles |
| Revocation | The party's CRL or OCSP location, and the network revocation entry (§3.1) |
| Validity | At most the agreement lifetime |

- Both parties' organization administrators sign it with their account
  keys. Its digest is logged; its body may be private to the parties.
- An organization may publish an opt-in `org-listing` in the directory
  ([directory.md](directory.md) §2): its capabilities for
  federation, its requirements of partners (minimum operator score,
  tenure, attestation), and where to send a proposal.

### 3.1 Revocation

- A party ends an agreement, or revokes a cross-certificate, with a
  `federation-revoke` entry signed by its organization administrator. It
  takes effect at the next checkpoint everywhere the network's checkpoint
  is trusted.
- Each organization also runs its own CRL and OCSP. A relying service
  checks the network entry first, then OCSP, then its cached CRL, and
  refuses if all fail.

## 4. Trust model

Each organization keeps its own CA hierarchy. The network's own CA is a
separate root.

| Certificate from | Cross-certificate | Relying service trusts the network CA | Decision |
|---|---|---|---|
| Own organization | — | — | Trusted |
| Partner, bilateral agreement | Yes | — | Trusted within the agreement's constraints |
| Partner, unilateral agreement | Issued by the relying organization | — | Trusted within constraints |
| An admitted node | — | Yes | Trusted as a network node |
| An admitted node | — | No | Not trusted |
| Anything else | No | — | Not trusted |

- **Network admission is separate.** No organization certificate admits a
  node, grants a role, a seat or a quota, or counts for reputation.
  Organization nodes join the network by `enroll-01` like every node
  ([admission.md](admission.md) §3).
- **Operator CAs.** An organization's CA may run as an operator CA on the
  network's control planes ([admission.md](admission.md) §8); that does
  not change the rule above.
- **Organization zones.** An organization may run its own DNS zone and
  have gateways serve it, as a custom domain ([dns.md](dns.md) §5).

## 5. Single sign-on

- An organization's identity provider (OpenID Connect or SAML 2.0
  **[confirm the profiles supported]**) may vouch for its people to
  services: its own, and partners' under an `sso` agreement.
- A service checks that the assertion's issuer belongs to an active
  organization and, for a partner, to a current `sso` agreement, and maps
  attributes as the agreement says.
- **Linked identities.** An account may link an identity at its
  organization's identity provider by an `idp-link` entry, signed by the
  account key and asserted by its hardware authenticator, with the
  provider's assertion digest. Services can then accept either.
- **Never for network actions.** Votes, sponsorships, panel verdicts,
  administrator actions, authenticator changes and account recovery
  always need the account's own hardware authenticator
  ([admission.md](admission.md) §1). An identity-provider assertion never
  replaces it.

```mermaid
sequenceDiagram
  autonumber
  participant U as Person (browser)
  participant S as Partner service (org B)
  participant I as Identity provider (org A)
  participant L as Network log
  U->>S: open service
  S->>L: is org A active, and is the sso agreement A-B current?
  L-->>S: org-identity and federation-agreement at the checkpoint
  S-->>U: redirect to org A's identity provider
  U->>I: authenticate
  I-->>U: signed assertion
  U->>S: assertion
  S->>S: check issuer, signature, agreement constraints, attribute mapping
  S-->>U: session with mapped roles
```

## 6. First values

Every value below is governed, changed only by `rule-change`, and part of
the `network-genesis` input. Values marked **[confirm]** are proposed here.

| Parameter | First value |
|---|---|
| Organization proof | As the domain proof ([dns.md](dns.md) §8): 5 checkers, 3 must match, 24-hour challenge, 3 retries every 4 hours, the same re-check interval |
| Suspension grace before termination | 30 days **[confirm]** |
| Cap memory period | One membership epoch after lapse **[confirm]** |
| Organization cap | ≤ 5 % of each pool, at least 1 seat ([roles.md](roles.md) §7) |
| Agreement lifetime | 1 year **[confirm]** |
| Cross-certificate path length | 1 |
| Administrators per organization | At least 2, at most 20 **[confirm]** |

## 7. Built on

- The domain proof and custom-domain rules: [dns.md](dns.md) §5.
- Diversity caps on pools: [roles.md](roles.md) §7.
- Accounts, related groups and affiliation: [admission.md](admission.md)
  §1 and §2.
- Disputes over affiliation and names: [disputes.md](disputes.md).
- This page is owned by the network's maintainers; its rows are in
  [SPEC.md](SPEC.md).
