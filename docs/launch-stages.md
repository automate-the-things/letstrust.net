# letstrust.net — Launch stages

> **Status: NORMATIVE** · Scope: row `launch-stages`
> Conflicts with this document are defects. Fix them here first.
> No stage changes a format. Only governed lists change. The signed-object formats freeze at stage 1.

---

## 1. Stages

| Stage | Open to everyone | Held by letstrust.net |
|---|---|---|
| 0. Test network | Invited operators and consumers on the test network's own genesis | Every seat |
| 1. Public launch (formats frozen) | Admission with qualifying hardware; Hybrid mode; providing and consuming under the workload-host rule; publishing and search; voting in every ballot kind (bootstrap countersignature applies); funded-feature proposals and pledges | Every seat; the bootstrap countersignature |
| 2. Open roles | Seats by ballot: Verifier, co-signer, publisher criteria opened, CA issuer, council seats beyond letstrust.net's; P2P cells | Gateways and the anycast prefix |
| 3. Open governance | The bootstrap phase ends when its criteria hold ([trust-roots.md](trust-roots.md) §3) | The AS number and prefixes |

## 2. Gates

Before stage 0: genesis ceremony held and published; two sites announcing; a
log cluster spanning two sites; a co-signer set meeting `2t − n > f`.

Before stage 1:

- Every signed object proven by test vectors and the compatibility matrix.
- Rehearsed on the test network: an upgrade, a measurement retirement, a
  trust-root quarantine and its ratification, a trust-root removal with the
  window effect, a seat change, a key-set rotation, a disaster recovery of the
  log, an anycast failover, a Verifier outage.
- A directory simulation at tens of thousands of nodes under churn with a
  stated hostile share; a BGP lab test; an enrolment storm; a load test at the
  first limits.
- Recompute commands for the score and every ballot kind passing against the
  test network's log.
- An independent security audit of admission, trust roots, voting and the
  log; reproducible builds and an SBOM for every governed image.
- Platform version 1: the formats freeze with it.
- Operator and consumer terms published; public network status live.

Before stage 2: confidential-VM attestation shipped and in use by every
workload host; two hardware vendors available; the custody rule met by every
seat key.

## 3. Where each gate is enforced

The owner of each capability refuses what the governed lists do not allow; a
screen reading the stage is never the only check.

| Capability | Enforced by |
|---|---|
| Seats | The voting component's `seat` hook and each role's receiver |
| Hosting | The stack's placement |
| Trust-root changes | The `trust-root` hook and the bootstrap countersignature |
| Gateway announcement | `gatewayd` origination through the permit |
| Payments | The `payment-service` row's enablement, a governed flag that only `rule-change` sets, after the decision recorded in [funded-features.md](funded-features.md) |
