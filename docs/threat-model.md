# letstrust.net — Threat model

> **Status: NORMATIVE** · Scope: the whole network
> Conflicts with this document are defects. Fix them here first.

---

## 1. Assets

| Asset | Property |
|---|---|
| Consumers' workloads and keys on provider nodes | Confidentiality, integrity |
| The transparency log | Append-only, one history for every reader |
| The trust-root set and governed lists | Changed only by the rules |
| Admissions, capability records, listings | Authentic; nothing stated shown as attested |
| Reputation snapshots and ballot outcomes | Exactly what the rule computes from the log |
| Members' stored data | Never lost or destroyed by an accounting state; readable only by its owner's keys |
| Proven capacity and balances | Only real, usable capacity counts; balances only from real service to others |
| Secure-storage objects | Unreadable and unattributable to anyone without the owner's manifest; no party within placement limits holds a threshold |
| Peered replicas and standby services | Keys only in attested environments; no split brain |
| Funds pledged to features | Paid only on final outcomes, refunded on the stated events (held outside the network) |
| The network's availability | Degrades by priority, not all at once |
| Participants' privacy | Only what each disclosure level allows |

## 2. Adversaries

| Adversary | Can | Cannot |
|---|---|---|
| A malicious provider | Run any software outside its nodes' custody boundaries; lie in statements; withhold service; collude with its own fake consumers; attack the host of its own confidential VMs | Forge measured evidence, read a confidential guest, get a key released without the consumer's appraisal, raise its score from its own nodes or fake consumers beyond the caps |
| A compromised host or hypervisor | Read and alter everything outside the guest; deny service; replay old disk state | Read or alter a confidential guest's memory; forge the processor's report; make an in-guest register lie about later events (report-bound) |
| A malicious consumer | Abuse quotas; file false complaints; refuse to countersign usage | Change a provider's score beyond its per-consumer cap; delist without a ballot |
| A sybil operator | Buy many TPMs and run many accounts | Admit one hardware root twice; gain vote weight faster than tenure and reputation allow; count more than once per related group |
| A colluding ring of operators | Vote together; probe each other when assigned | Choose probe assignments; pass a ballot without a quorum of the electorate; add a trust root in bootstrap without the genesis countersignature |
| A capacity fraudster | Offer capacity it does not have; withdraw capacity after checks | Pass placement-backed challenges without storing the data; consume without proven capacity beyond the allowance |
| A hostile peer | Withhold replication; keep ciphertext after termination; stall drills | Read replicated data or services' keys outside an attested environment; promote a standby without a fencing token |
| An operator of a trusted node | Read the memory of `trusted` units it hosts | Receive a key not marked operator-visible; host a `confidential` unit |
| A coalition of providers storing secure blocks | Pool the blocks they hold; correlate timing | Reach `k` fragments of an object while each stays within the placement limits; tell real blocks from decoys; name the owner from the blocks |
| A token issuer or relay | Learn an owner's volume and timing | Link a token or a relayed block to the blocks it stored |
| A hostile Verifier | Countersign a false head | Escape detection by anyone re-verifying the bundle; keep its seat after the proof |
| A hostile index node | Omit or delay results; learn queries | Forge a result; hide a record from a client that asks a second index node |
| A hostile gateway | Drop first contact; see enrolment codes in transit to itself; refer to its own site | Forge a referral outside its seat certificate; choose bootstrap contacts outside the checkpoint sample |
| A CA-issuer quorum that misissues | Issue an admission certificate without an affirming appraisal | Make a peer accept it without an `admission` entry under a co-signed checkpoint; admit one uniqueness value twice (the first in log order counts) |
| A thief of one role key | Sign as that role until revoked | Act beyond that role's threshold; sign after the revoking checkpoint |
| A network attacker | Flood, spoof sources, hijack routes | Impersonate a service; forge a record; make network nodes amplify toward a victim |
| letstrust.net itself | Run sites, log nodes, Verifiers and seats; propose ballots; hold the five genesis council seats, which count as one party with it until the first council `seat` outcome ([trust-roots.md](trust-roots.md) §5) | Rewrite the log unseen **[confirm]**; change a score or outcome against the recount; add a trust root after the bootstrap phase without a vote |
| A compromised security council (3 of 5) | Quarantine roots, suspending nodes | Add trust; keep a quarantine past an unratified ballot |

## 3. Which page defends what

| Threat | Defence | Page |
|---|---|---|
| Forged hardware identity, cloned node | Trust-root chains, hardware-root uniqueness, continuous attestation | [admission.md](admission.md), [trust-roots.md](trust-roots.md) |
| Compromised vendor root | Council quarantine, ratification, effect on nodes | [trust-roots.md](trust-roots.md) |
| Statement shown as fact | Classes, capability records, mandatory claims | [claims.md](claims.md), [posture-search.md](posture-search.md) |
| Provider reads a consumer's workload | Hosting rules: confidential units only on confidential hosts; consumer's own appraisal before key release | [roles.md](roles.md) |
| Split view of the log | Co-signers with `2t − n > f`; checkpoint consistency proofs and the `log-fork` proof | [architecture.md](architecture.md) §8, §8a |
| Score or tally manipulation | Deterministic rules, publisher threshold, recompute and fault proof | [reputation.md](reputation.md), [voting.md](voting.md) |
| Self-dealing and collusion | Related groups, caps, reciprocity discount, random probe assignment | [reputation.md](reputation.md) §6 |
| Sybil voting | Identity-based electorates with tenure and reputation floors; snapshot | [voting.md](voting.md) §3, §11 |
| Bought votes | No value in the network; equal weight for trust decisions | [voting.md](voting.md) |
| DDoS, eclipse, amplification, spam | Layered limits and quotas | [ddos-protection.md](ddos-protection.md) |
| Route hijack | Route origin authorisation; service authentication | [ingress.md](ingress.md) |
| Capacity fraud, barter loops | Placement-backed proofs, anti-affinity, related groups | [resource-offering.md](resource-offering.md), [contribution-rule.md](contribution-rule.md) |
| Data loss through accounting | Freeze, never delete; export always | [contribution-rule.md](contribution-rule.md) §6 |
| Peering exfiltration, split brain, posture drift | Owner-signed scope, attested destinations, fencing, suspension on drift | [peering.md](peering.md) |
| Placement on a node that stops meeting a posture | Continuous compliance | [posture-search.md](posture-search.md) §5 |
| Trusted-class operator reading a workload | Confidential by default; trusted only by explicit profile; operator-visible keys only | [computing-classes.md](computing-classes.md) |
| Secure-storage reconstruction, owner tracing | AONT-RS threshold, placement limits, decoys, anonymous tokens, oblivious relay | [secure-storage.md](secure-storage.md) |
| Loss of the manifest | Hardware, network-encrypted, peer-split and printable backups | [secure-storage.md](secure-storage.md) §8 |
| Misuse of funds | Funds held by a payment service; network issues instructions only from final logged outcomes | [funded-features.md](funded-features.md) |
| Hostile index node | Ask at least two index nodes of different operators; verify every returned record | [posture-search.md](posture-search.md) §3 |
| Hostile gateway | Referral key certified by the network CA for the gateway seat; bootstrap contacts sampled from the checkpoint | [ingress.md](ingress.md) §2, [directory.md](directory.md) §6 |
| Misissued admission certificate | Peers accept a certificate only with its `admission` entry under a co-signed checkpoint and no later suspension or revocation; first in log order counts | [admission.md](admission.md) §6 |
| Role-key compromise | `role-key-change` entry signed by the holder's operator administrators, logged, effective at its checkpoint; signatures by the old key after that checkpoint are refused; the custody rule limits extraction | [roles.md](roles.md) §4 |
| Rollback of a node's stored state | Agent state rebuilt from the directory and log at a co-signed checkpoint; spent sets and last-seen checkpoint kept in the stack's store with a monotonic counter bound to the attestation report; a Verifier refuses a store older than the staleness bound | [architecture.md](architecture.md) §4, [trust-roots.md](trust-roots.md) §7 |
| Metadata on the public log | Votes public by design; usage summaries optional (decline earns nothing); exact versions `party` only; the list of what is public in §4 | [reputation.md](reputation.md) §9, [voting.md](voting.md) §9 |
| Cross-network confusion | Network ID in every signature; disjoint trust roots | [signed-objects.md](signed-objects.md), [trust-roots.md](trust-roots.md) §8 |

## 4. Out of scope

- Physical attacks on confidential-computing hardware beyond what its vendor
  claims; side channels the vendor has not mitigated.
- A consumer's own application vulnerabilities.
- A global network observer correlating an owner's traffic timing with providers' (secure storage reduces it by relay and jitter, does not prevent it).
- Availability of any single provider.
- Legal disputes between providers and consumers beyond the network's record.
- Linking an account's votes, usage pairs and admissions from the public log
  is possible by design. Public on the log: every vote with its voter; usage
  summaries with their consumer identity digest; admissions with their
  attested attributes; declared jurisdictions; account, authenticator and
  affiliation entries.
- Classical signatures where no post-quantum form exists yet, as
  [signed-objects.md](signed-objects.md) §8 lists them: FIDO2 assertions
  (countersigned by the account key), the TPM P-384 half of a node's
  identity (always paired with ML-DSA-87), blind storage tokens, and hardware evidence
  chains **[confirm]**.
