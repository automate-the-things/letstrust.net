# letstrust.net — Launch stages

> **Status: NORMATIVE** · Scope: row `launch-stages`
> Conflicts with this document are defects. Fix them here first.

---

**Launch stages are an operational rollout order for opening the live
network, and nothing else.** Every feature of every page in this folder is
specified, built, tested and shipped in the initial release, whatever stage
the live network is at. A stage decides only which already-built capabilities
the live network switches on, by governed lists, and in what order. No row is
deferred, reduced or left unbuilt because of a stage, and no stage changes a
format: the signed-object formats freeze at stage 1.

## 1. Stages of the live network

| Stage | Switched on by the governed lists |
|---|---|
| 0. Test network | Everything except a connected payment service: payment rows run only against the conformance double; on the test network's own genesis, for invited operators and members (the governed `invited` list); seats held by letstrust.net |
| 1. Production opening | Everything on the production genesis: admission of every qualifying class (trusted and confidential), Hybrid and P2P modes, resource offers under barter (and premium once the payment service is connected), the contribution rule, secure storage, peering, trusted services, posture search, voting in every ballot kind (with the bootstrap countersignature while its criteria are unmet), funded features; seats held by letstrust.net **[confirm]** |
| 2. Open seats | Seat ballots open for council seats first, then Verifier, co-signer, CA issuer, log node and token issuer seats beyond letstrust.net's **[confirm]** |
| 3. Open gateways | Gateway seats for other operators, once the routing-registry and legal review of operators announcing the network's prefix is done |

The launch stage and the per-capability switches are governed lists. A stage
changes only by `rule-change` outcome, after its gates (§2) are recorded met;
the row `launch-stages` is the one place gates are recorded. A capability the
current stage does not switch on refuses with the typed error
`stage-not-open`, which names the stage.

## 2. Gates

Before stage 0: the genesis ceremony held and published; two sites
announcing; a log cluster spanning two sites; a co-signer set meeting
`2t − n > f`; every seat key, and every key of the genesis key set, meets the
custody rule ([roles.md](roles.md) §4).

Before stage 1:

- Every signed object proven by test vectors and the compatibility matrix.
- Rehearsed on the test network: an upgrade, a measurement retirement, a
  trust-root quarantine and its ratification, a trust-root removal with the
  window effect, a seat change, a key-set rotation, a disaster recovery of the
  log, a detected log fork, an anycast failover, a Verifier outage, a peering
  failover drill, a contribution-rule freeze and restore, a P2P cell replica
  replacement, and the bootstrap hand-over, with the test network's genesis
  setting lower hand-over criteria ([trust-roots.md](trust-roots.md) §3).
- A directory simulation at tens of thousands of nodes under churn with a
  stated hostile share; a BGP lab test; an enrolment storm and a load test at
  the first limits, including the capacity-proof write load (row
  `launch-load-tests`), whose measured values are production's genesis input.
- The node-range tunnel parameters recorded: tunnel protocol, packet size and
  per-site capacity ([ingress.md](ingress.md) §6), with a tunnelled node
  reachable at its address by probes of another related group.
- Recompute commands for scores, balances and every ballot kind passing
  against the test network's log.
- An independent security audit of admission, trust roots, voting, the log,
  capacity proofs and peering **[confirm]**; reproducible builds and an SBOM
  for every governed image (row `node-image-release`).
- Platform version 1: the formats freeze with it.
- Operator, consumer and peering terms, and the acceptable-use terms for
  secure storage, published; provider premium terms before the payment flag
  is set; public network status live.

Before stage 2: every seat key's custody evidence re-appraised by a Verifier
of another related group; at least two hardware vendors among seat holders.
Before stage 3: the routing review above; route origin authorisation issuance
and revocation rehearsed on a seat change.

The 60-day soak on the test network, with every rehearsal passed inside it,
is the exit criterion of stage 0.

## 3. Where each switch is enforced

The owner of each capability refuses what the governed lists do not allow; a
screen reading the stage is never the only check.

| Capability | Enforced by |
|---|---|
| Seats | The voting component's `seat` hook and each role's receiver |
| Hosting, cells, peering placement | The stack's placement |
| Trust-root changes | The `trust-root` hook and the bootstrap countersignature |
| Gateway announcement | `gatewayd` origination through the permit |
| Premium payments | The payment-service flag, set by `rule-change` once the payment service and its terms are connected |
| Admission at stage 0 | `network-admission`, refusing an operator or account not on the governed `invited` list with `not-invited` |

Each enforcing row refuses a capability the current stage does not switch on
with `stage-not-open`.
