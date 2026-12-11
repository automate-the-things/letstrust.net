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
| A network attacker | Flood, spoof sources, hijack routes | Impersonate a service; forge a record; make network nodes amplify toward a victim |
| letstrust.net itself | Run sites, log nodes, Verifiers and seats; propose ballots | Rewrite the log unseen; change a score or outcome against the recount; add a trust root after the bootstrap phase without a vote |
| A compromised security council (3 of 5) | Quarantine roots, suspending nodes | Add trust; keep a quarantine past an unratified ballot |

## 3. Which page defends what

| Threat | Defence | Page |
|---|---|---|
| Forged hardware identity, cloned node | Trust-root chains, hardware-root uniqueness, continuous attestation | [admission.md](admission.md), [trust-roots.md](trust-roots.md) |
| Compromised vendor root | Council quarantine, ratification, effect on nodes | [trust-roots.md](trust-roots.md) |
| Statement shown as fact | Classes, capability records, mandatory claims | [claims.md](claims.md), [posture-search.md](posture-search.md) |
| Provider reads a consumer's workload | Hosting rules: confidential units only on confidential hosts; consumer's own appraisal before key release | [roles.md](roles.md) |
| Split view of the log | Co-signers with `2t − n > f`; checkpoint gossip | [architecture.md](architecture.md) §7 |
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
| Cross-network confusion | Network ID in every signature; disjoint trust roots | [signed-objects.md](signed-objects.md), [trust-roots.md](trust-roots.md) §8 |

## 4. Out of scope

- Physical attacks on confidential-computing hardware beyond what its vendor
  claims; side channels the vendor has not mitigated.
- A consumer's own application vulnerabilities.
- A global network observer correlating an owner's traffic timing with providers' (secure storage reduces it by relay and jitter, does not prevent it).
- Availability of any single provider.
- Legal disputes between providers and consumers beyond the network's record.
