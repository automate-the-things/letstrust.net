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
| 0. Test network | Everything, on the test network's own genesis, for invited operators and members; seats held by letstrust.net |
| 1. Production opening | Everything on the production genesis: admission of every qualifying class (trusted and confidential), Hybrid and P2P modes, resource offers under barter (and premium once the payment service is connected), the contribution rule, secure storage, peering, trusted services, posture search, voting in every ballot kind (with the bootstrap countersignature while its criteria are unmet), funded features; seats held by letstrust.net |
| 2. Open seats | Seat ballots open for Verifier, co-signer, CA issuer, log node and council seats beyond letstrust.net's |
| 3. Open gateways | Gateway seats for other operators, once the routing-registry and legal review of operators announcing the network's prefix is done |

## 2. Gates

Before stage 0: the genesis ceremony held and published; two sites
announcing; a log cluster spanning two sites; a co-signer set meeting
`2t − n > f`.

Before stage 1:

- Every signed object proven by test vectors and the compatibility matrix.
- Rehearsed on the test network: an upgrade, a measurement retirement, a
  trust-root quarantine and its ratification, a trust-root removal with the
  window effect, a seat change, a key-set rotation, a disaster recovery of the
  log, an anycast failover, a Verifier outage, a peering failover drill, a
  contribution-rule freeze and restore, a P2P cell replica replacement.
- A directory simulation at tens of thousands of nodes under churn with a
  stated hostile share; a BGP lab test; an enrolment storm; a load test at the
  first limits, including the capacity-proof write load.
- Recompute commands for scores, balances and every ballot kind passing
  against the test network's log.
- An independent security audit of admission, trust roots, voting, the log,
  capacity proofs and peering; reproducible builds and an SBOM for every
  governed image.
- Platform version 1: the formats freeze with it.
- Operator and consumer terms published; public network status live.

Before stage 2: every seat key meets the custody rule; at least two hardware
vendors in use. Before stage 3: the routing review above.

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
