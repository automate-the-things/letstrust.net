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
| Fewer than `t` colluding CA pool members | Withhold shares and batch-root signatures; delay issuance; learn which requests the pool handles | Produce a FROST signature or a batch root; stop issuance while `t` honest members, the standbys and the other issuing groups remain; escape the duty metrics that lapse them |
| At least `t` colluding CA pool members | Issue an admission certificate without an affirming appraisal | Make a peer accept it without its `admission` entry and batch root under a co-signed checkpoint; admit one uniqueness value twice (the first in log order counts); sign two batch roots or two rotation certificates for one slot without leaving an equivocation proof that lapses them |
| A sybil bidding to capture the CA pool | Run many eligible nodes to raise its odds in the VRF draw | Choose the draw; exceed the per-operator, ASN, prefix, country, organization, manufacturer or trust-root caps; serve before probation and 180 days of tenure; hold a seat past the term limit |
| A quantum attacker | Forge classical signatures (Ed448, ECDSA, FIDO2) | Forge an admission certificate, whose ML-DSA-87 batch half needs `t` member keys; forge a node identity, whose ML-DSA-87 half is required; forge the genesis anchors (ML-DSA-87 and SLH-DSA) |
| A thief of one role key | Sign as that role until revoked | Act beyond that role's threshold; sign after the revoking checkpoint |
| A network attacker | Flood, spoof sources, hijack routes | Impersonate a service; forge a record; make network nodes amplify toward a victim |
| letstrust.net itself | Run sites, log nodes, Verifiers and seats; propose ballots; hold the five genesis council seats, which count as one party with it until the first council `seat` outcome ([trust-roots.md](trust-roots.md) §5) | Rewrite the log unseen: it never holds `t` co-signer seats, because co-signers of other related groups hold more than `n − t` from before stage 1 ([launch-stages.md](launch-stages.md) §2), so a rewrite needs other groups' co-signers; change a score or outcome against the recount; add a trust root after the bootstrap phase without a vote |
| A compromised security council (3 of 5) | Quarantine a trust root, a TPM model, a firmware range, one hardware root or a measurement, which suspends or restricts the matching nodes | Add trust; keep a quarantine past an unratified ballot |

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
| Misissued admission certificate | Threshold `t = ceil(2n/3)` of a VRF-drawn, diversity-capped pool; every member checks every request before its share or batch-root signature; peers accept a certificate only with its `admission` entry and batch root under a co-signed checkpoint and no later suspension or revocation; first in log order counts; equivocation and bad signing lapse a member | [admission.md](admission.md) §6.6, §6.7 |
| CA pool capture | VRF selection over a co-signed checkpoint, diversity caps (trust root below `n − t`), tenure, probation, term limits, at most 10 % turnover per epoch, cartel alarms | [admission.md](admission.md) §6.1, [roles.md](roles.md) |
| Quantum forgery of the CA | Post-quantum half required: Merkle inclusion in a batch root signed by `t` ML-DSA-87 member keys; rotation certificates carry the same quorum | [admission.md](admission.md) §6.4, §6.5 |
| CA key theft over time | Hourly issuing keys from a fresh DKG; recovery-key refresh every 30 days (7 for standbys); reshare on every membership change; shares sealed to the TPM | [admission.md](admission.md) §6.3 |
| DKG or rotation failure, CA outage | Four staggered issuing groups, DKG 15 minutes ahead, recovery levels 1 to 4, standby promotion, emergency DKG within 1 hour, genesis `emergency-pool` change ratified by ballot; renewal grace while degraded; admissions stop, the network does not | [admission.md](admission.md) §6.8 |
| A broken TPM model or firmware | Quarantine scoped to a model, a firmware range or one hardware root, not only a whole root | [trust-roots.md](trust-roots.md) §5 |
| A revoked endorsement key | The vendor's revocation list checked at every appraisal (`endorsement-revoked`) | [trust-roots.md](trust-roots.md) §5 |
| A burst of admissions from one source | Admission alarm per trust root, manufacturer and model against a 7-day baseline; automatic pause at 10× | [trust-roots.md](trust-roots.md) §5a |
| Role-key compromise | `role-key-change` entry signed by the holder's operator administrators, logged, effective at its checkpoint; signatures by the old key after that checkpoint are refused; the custody rule limits extraction | [roles.md](roles.md) §4 |
| Rollback of a node's stored state | Agent state rebuilt from the directory and log at a co-signed checkpoint; spent sets and last-seen checkpoint kept in the stack's store with a monotonic counter bound to the attestation report; a Verifier refuses a store older than the staleness bound | [architecture.md](architecture.md) §4, [trust-roots.md](trust-roots.md) §7 |
| Metadata on the public log | Votes public by design; usage summaries optional (decline earns nothing); exact versions `party` only; the list of what is public in §4 | [reputation.md](reputation.md) §9, [voting.md](voting.md) §9 |
| Cross-network confusion | Network ID in every signature; disjoint trust roots | [signed-objects.md](signed-objects.md), [trust-roots.md](trust-roots.md) §8 |
| Sequencer grinding of the draw seed | The seed is a co-signed checkpoint root fixed by time; VRF keys fixed an epoch earlier; the sequencer committee is itself drawn and capped, so a biased seed needs a sequencer majority and the co-signer threshold at once | [roles.md](roles.md) §6, §9 |
| Pool cartels | Diversity caps per operator, ASN, prefix, country, organization and manufacturer; the cross-role cap; correlated-signing, promotion and concentration alarms | [roles.md](roles.md) §6, §7, §11 |
| A patient adversary collecting fragments over time | Fragment rotation moves a share of each object's fragments each period, so fragments held over time do not add up | [secure-storage.md](secure-storage.md) §7a |
| Loss of a region or an ASN | Region and ASN spread at placement: at most `n − k` fragments in any one region, ASN or trust root | [secure-storage.md](secure-storage.md) §4, [resource-offering.md](resource-offering.md) §3 |
| Silent bit rot | Provider, data-holder and prober scrubs; a `block-corrupt` notice and repair | [secure-storage.md](secure-storage.md) §7b |
| A provider gaming its SLA during announced maintenance | A capped maintenance allowance, announced at least 1 epoch ahead; breaches computed outside it only within the allowance | [resource-offering.md](resource-offering.md) §6c |
| False accusations and biased judges | Filer score floor and filing rate; attested evidence; VRF-drawn, capped and conflict-checked panels; appeal; reputation at risk for false filings and panel members | [disputes.md](disputes.md) §5, §7, §9, §10 |
| Name hijack, DNS reflection | Name controller rule, domain proof by independent checkers, DNSSEC under the CA pool's key; no open resolution | [dns.md](dns.md) §3.1, §5.1, §7 |
| A lying gateway to a browser | The extension checks records and proofs itself against the checkpoint and asks more than one gateway | [browser-gateway.md](browser-gateway.md) §3 |
| Agent abuse | Agent authority is the least of its scopes, its account's authority and its host node's state; measured units; rate limits, audit, automatic suspension and revocation | [agents.md](agents.md) §2, §8, §9, §10 |
| Unattested Sybils through light nodes | Light identities certified by hardware-authenticator accounts, puzzles, the `light` tier, penalties; never admitted, never in a pool | [light-nodes.md](light-nodes.md) §3, §4, §5 |
| Organization concentration | The organization cap counts every group linked to one organization | [federation.md](federation.md) §2.3, [roles.md](roles.md) §7 |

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
  affiliation entries; agent certificate digests, and per agent the digest and
  call counts of each epoch's audit; light identities; organization identities
  and their links.
- Classical signatures where no post-quantum form exists yet, as
  [signed-objects.md](signed-objects.md) §8 lists them: FIDO2 assertions
  (countersigned by the account key), the TPM P-384 half of a node's
  identity (always paired with ML-DSA-87), the FROST-Ed448 half of an
  admission certificate (always paired with the ML-DSA-87 batch half), blind
  storage tokens, the network zone's Ed448 key-signing key
  ([dns.md](dns.md) §6), and hardware evidence chains **[confirm]**.
