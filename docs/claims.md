# letstrust.net — Claims, capability records and manifests

> **Status: NORMATIVE** · Scope: rows `capability-records`, `verifier-admission`, `manifest-publication`
> Conflicts with this document are defects. Fix them here first.
> The attestation manifest (its schema, the claim registry, the four classes, appraisal, signing and selective disclosure) is the stack's: go-xkms owns it and go-trusted-platform serves it at each workload's endpoint. This page states how the network uses it. Device pre-registration claims are a platform feature in every mode and are not specified here.

---

## 1. Classes

Every claim carries the class of the proof behind it, derived by the Verifier,
never asserted by an author:

| Class | Proof |
|---|---|
| `measured` | Hardware-rooted evidence appraised against signed reference values |
| `verified` | Checked cryptographically by the Verifier (a signature, a chain) |
| `endorsed` | Signed by a named third party, or a checkable public record (a FIPS validation, a cloud's instance identity) |
| `declared` | Signed by the provider or application owner; nobody can check it |

A derived claim takes the weakest class of its inputs.

## 2. What the network adds

- **Capability records** (§3): a node-level projection of an affirming
  appraisal, the source of roles, placement labels and search attributes.
- **Verifier admission** (§4): which Verifiers' countersignatures make a
  listing.
- **Mandatory listing claims** (§5): what a listed service must disclose
  publicly.
- **Consequences of false claims** (§6).

## 3. Capability record

Object type `capability-record`, signed by the Verifier that produced the
attestation result, issued on every affirming appraisal of an admitted node.

| Field | Source | Class |
|---|---|---|
| `node`, `operator` | The admission certificate | `verified` |
| `attestation_result` | The Verifier | — |
| `platform_class`, `hardware_vendor`, `processor_generation`, `tcb`, `node_image_measurement` | Appraised evidence | `measured` (or `endorsed` for the upper layers of a cloud provider's vTPM inside a confidential VM, [admission.md](admission.md) §4) |
| `manifest_head` | The node's current manifest head digest | — |
| `trust_root` | The trust-root entry the evidence chain ended at | `verified` |
| GPU class and evidence, on a node with a GPU | Appraised GPU evidence ([computing-classes.md](computing-classes.md)) | As that page states |
| Role candidacies | The operator's opt-in to a pool ([roles.md](roles.md) §6) | — |
| `role_keys` | Each role key's digest and custody class, from key-attestation evidence of its custody boundary ([roles.md](roles.md) §4) | `measured` or `verified` |
| `endorsed` group | Provider-signed placement facts a cloud signs (instance type, region) | `endorsed` |
| `resource_record` | Digest of the node's current resource record (statements: capacity, site, jurisdiction, custody class) | `declared` |
| `issued_at`, `expires_at` | The Verifier; never longer than the result's validity | — |

Rules: an attribute the evidence does not support is absent, never defaulted;
a record whose result is no longer affirming, or past `expires_at`, is void
(no label, no role, no search attribute); each attested field and each stated
attribute is one placement label of the same name, stated ones marked as
stated. Refusals, typed: signer not an admitted Verifier; signer's operator in
the node's own related group (`verifier-not-independent`); result unknown or
not affirming; class not on the qualifying list; trust root not active;
resource record not current; expired.

Independence: a capability record counts only when signed by an admitted
Verifier whose operator is in a different related group from the node's.
Appraisals at admission and on each refresh are assigned by the checkpoint
among such Verifiers, as probes are ([reputation.md](reputation.md) §4).

Assignment diversity: the Verifiers are a pool with the diversity caps of
[roles.md](roles.md) §7, and each assignment applies them again per node.

- For each appraisal the checkpoint ranks the admitted Verifiers by VRF over
  the checkpoint root and the node. The first in rank that meets every rule
  below takes it; a Verifier that does not answer within its window passes
  it to the next.
- The Verifier's operator is in neither the node's related group nor its
  organization (DNS proof), and the Verifier is in neither the node's ASN nor
  its /24 or /48.
- Over 30 days, no one Verifier operator holds more than a third of one
  node's appraisals, and the node's appraisals span at least 2 ASNs and 2
  countries once the pool has them **[confirm]**.
- Over each epoch, no Verifier operator, ASN or country holds more of all
  assigned appraisals than its pool cap ([roles.md](roles.md) §7); the
  ranking skips a Verifier at its share.
- Listing countersignatures (§4) are assigned by the same rule over the
  listing's operator.
- Anyone recomputes an assignment from the checkpoint; a capability record
  from a Verifier that was not assigned does not count
  (`verifier-not-assigned`).
- An operator may ask for a second appraisal by the next Verifier in rank.
  Two results that disagree are both logged, and the disagreement may open
  a dispute ([disputes.md](disputes.md)).

## 4. Verifier admission

- Anyone may run a Verifier. The network's admitted Verifiers are a pool
  role sized by percentage and drawn by VRF ([roles.md](roles.md) §5, §6);
  draws, lapses and removals are logged entries.
- A manifest head is published as a listing only with a countersignature from
  the Verifier assigned by the rule of §3, whose operator differs from the
  listing's operator, and with its transparency-log receipt. A head
  countersigned by a Verifier that was not assigned is refused
  (`verifier-not-assigned`).
- Directory nodes also refuse a head without a valid receipt
  (`receipt-invalid`), with a serial that does not extend the previous one
  (`stale-sequence`), or without a mandatory claim of §5
  (`mandatory-claim-missing`).
- When a Verifier is removed or its seat lapses for a false countersignature,
  the heads it countersigned are void from that entry on.
- Consumers may always use their own Verifier; key release to a provider node
  is always bound to the consumer's own appraisal.

## 5. Mandatory claims and disclosure

A listing's head must carry, at level `public`: platform class; confidential
class or `none`; Secure Boot state; node-image release and patch age;
isolation class; exceptions count; every key's storage, locality and
validation; secrets custody; firmware owner; provider and region where a cloud
is used; operator and jurisdiction (declared); the trust-boundary statement;
evidence age.

| Level | Audience | Default content |
|---|---|---|
| `public` | Anyone | The mandatory claims above and the network's reputation figures |
| `member` | An authenticated network identity; the request is logged | Only what the provider opts to share with members |
| `party` | The provider's customers and the auditors they name | Exact versions and digests, TCB values, SBOM digest, provenance, raw evidence bundles, raw logs |

Exact versions are customer-only by default so that a listing does not hand
an attacker a map of every provider's unpatched components; a provider may
opt to share them with all members. The head always carries the salted digest
of every claim, so a withheld claim is visibly withheld and cannot be changed
later.

## 6. False claims

| Class | Caught by | Consequence |
|---|---|---|
| `measured`, `verified` | Anyone's re-verification of the bundle against the logged head | The countersigning Verifier's seat lapses by rule; its heads are void; the node's capability record is void; roles lapse; consumers' call policies close connections |
| `endorsed` | The endorser's record changes, or the binding is shown wrong | The claim drops at the next refresh |
| `declared` | A complaint with evidence, or a contradiction with a measured claim the catalog flags automatically | A `delisting` ballot; the provider's dispute component; liability per the provider and consumer terms |
| Any | Two heads with one serial (equivocation) | Proof anyone can publish; the listing is delisted by rule |
