# letstrust.net — Launch stages

> **Status: NORMATIVE** · Scope: rows `launch-stages`, `bootstrap-phases`, `independent-cosigners`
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
| 0. Test network | Everything except a connected payment service: payment rows run only against the conformance double; on the test network's own genesis, for invited operators and members (the governed `invited` list); pools held by the test genesis's bootstrap holders (§4) |
| 1. Production opening | Everything on the production genesis: admission of every qualifying class (trusted and confidential), Hybrid and P2P modes, resource offers under barter (and premium once the payment service is connected), the contribution rule, secure storage, peering, trusted services, posture search, voting in every ballot kind (with the bootstrap countersignature while its criteria are unmet), funded features; pools held by the bootstrap holders the production genesis names, letstrust.net among them, under the independent co-signer gate (§2) **[confirm]** |
| 2. Drawn pools | `seat` ballots open for the security council first; then each pool moves from bootstrap holders to VRF draws as it meets its growth condition (§4), in the order Verifier, co-signer, publisher, token issuer, log node, CA pool **[confirm]** |
| 3. Open gateways | The gateway pool drawn per region for every operator, once the routing-registry and legal review of operators announcing the network's prefix is done |

The launch stage and the per-capability switches are governed lists. A stage
changes only by `rule-change` outcome, after its gates (§2) are recorded met;
the row `launch-stages` is the one place gates are recorded. A capability the
current stage does not switch on refuses with the typed error
`stage-not-open`, which names the stage.

## 2. Gates

Before stage 0: the genesis ceremony held and published; two sites
announcing; a log cluster spanning two sites; a co-signer set meeting
`2t − n > f`; every pool member key, council key and CA member key, and every key of the genesis key set, meets the
custody rule ([roles.md](roles.md) §4).

Before stage 1:

- **Independent co-signers.** Co-signers of related groups other than
  letstrust.net's hold more than `n − t` of the co-signer seats, from at
  least two such groups **[confirm]**, so letstrust.net never holds `t` and
  cannot co-sign a checkpoint alone; a log rewritten by letstrust.net is
  refused by the others. The gate stays a rule after stage 1: a bootstrap
  roster that breaks it is refused, and drawn pools meet it through the
  related-group cap ([roles.md](roles.md) §7).
- Every signed object proven by test vectors and the compatibility matrix.
- Rehearsed on the test network: an upgrade, a measurement retirement, a
  trust-root quarantine and its ratification, a measurement quarantine and a
  fast add, a trust-root removal with the window effect, a pool draw, a
  standby promotion after a duty lapse, an emergency pool change and its
  ratification, a log sequencer succession, a key-set rotation, a disaster recovery of the
  log, a detected log fork, an anycast failover, a Verifier outage, a peering
  failover drill, a contribution-rule freeze and restore, a P2P cell replica
  replacement, a network partition and its heal, and the bootstrap hand-over, with the test network's genesis
  setting lower hand-over criteria ([trust-roots.md](trust-roots.md) §3).
- A directory simulation of 100,000 nodes on the flat structure under churn
  with 10 % hostile nodes, and a two-level simulation of 10M nodes with a
  model extended to 1B before the established tier
  ([directory.md](directory.md) §8); the log throughput targets of each
  scale tier met in simulation ([architecture.md](architecture.md) §8d.2);
  a BGP lab test; an enrolment storm and a load test at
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

Before stage 2: every bootstrap holder's custody evidence re-appraised by a
Verifier of another related group; the network in the Early phase or later
(§4); at least three manufacturers among each pool's eligible nodes
([roles.md](roles.md) §7). Before stage 3: the routing review above; route
origin authorisation issuance and revocation rehearsed on a gateway pool
change.

The 60-day soak on the test network, with every rehearsal passed inside it,
is the exit criterion of stage 0.

## 3. Where each switch is enforced

The component behind each capability refuses what the governed lists do not
allow; a
screen reading the stage is never the only check.

| Capability | Enforced by |
|---|---|
| Pool seats | The counted `pool-roster`, `pool-change` and `emergency-pool` entries, and each role's receiver ([roles.md](roles.md) §2) |
| Council seats and pool removals | The voting component's `seat` hook |
| Hosting, cells, peering placement | The stack's placement |
| Trust-root changes | The `trust-root` hook and the bootstrap countersignature |
| Gateway announcement | `gatewayd` origination through the permit |
| Premium payments | The payment-service flag, set by `rule-change` once the payment service and its terms are connected |
| Admission at stage 0 | `network-admission`, refusing an operator or account not on the governed `invited` list with `not-invited` |

Each enforcing row refuses a capability the current stage does not switch on
with `stage-not-open`. P2P mode has its own entry in the governed list:
closing it refuses new cells and leaves running ones alone.

## 4. Bootstrap phases and pool growth

The network passes through bootstrap phases by admitted node count. A phase
is reached only when its node count and its minimum distinct operators and
ASNs among admitted nodes all hold, with 10 % hysteresis on the node count.

| Phase | Admitted nodes | Minimum operators (related groups) | Minimum ASNs |
|---|---|---|---|
| Genesis | 0–100 | 3 | 2 |
| Early | 100–1,000 | 5 | 3 |
| Growth | 1,000–10,000 | 10 | 5 |
| Mature | 10,000 and more | 20 | 7 |

Every value is governed, changed only by `rule-change`, within half to twice
each first value.

Each pool ([roles.md](roles.md) §5) grows in three steps:

1. **Bootstrap holders.** While `round(p × N)` is below the pool's floor, or
   the eligible set cannot fill `n` and the standby set within the diversity
   caps, the genesis document names the pool's holders and their key digests
   ([signed-objects.md](signed-objects.md) §1). letstrust.net runs a
   backbone of 10 to 20 nodes among them **[confirm]**. Bootstrap holders meet
   the custody rule, log duty metrics and lapse by duty like any member; the
   genesis key set replaces one by a `pool-bootstrap` entry, which a
   `pool-change-ratify` ballot ratifies once the voting component is on
   ([voting.md](voting.md) §8).
2. **Mixed.** From the first epoch in which the growth condition holds, the
   draw ([roles.md](roles.md) §6) fills seats from eligible candidates.
   Bootstrap holders keep the seats the draw has not yet filled, count as one
   related group, are exempt from the term limit, and give up seats by at
   most the size step per epoch, so a pool never turns over at once.
3. **Drawn.** When no bootstrap holder remains, or at the Mature phase at the
   latest, the pool is fully drawn. A former bootstrap holder stands as an
   ordinary candidate under every cap.

The growth condition for a pool is: `round(p × N)` at or above its floor, the
network at the Early phase or later, and an eligible set that fills `n` and
the standby set within the caps. With the CA pool's 5 % below 10K nodes and
its floor of 20, for example, the condition can first hold at 400 admitted
nodes, once enough of them have the 180 days of tenure. The co-signer gate
of §2 binds in every step.
