# letstrust.net

letstrust.net is a peer-to-peer network for sharing storage, compute, GPUs and bandwidth with people you have no reason to trust. A machine that hosts for others has to prove what hardware and software it runs. On confidential hosts, not even the machine's owner can read your workload's memory. The network is the free tier of the trusted platform.

It is still being designed. There is no release yet and nothing to join.

## Trusted and confidential hosts

The network supports trusted computing and confidential computing, and you choose which one a workload needs.

| | Trusted host | Confidential host |
|---|---|---|
| Hardware | TPM 2.0, or DICE on small devices | AMD SEV-SNP, Intel TDX or Arm CCA |
| What it proves | Which firmware, kernel and software it started | The same for the virtual machine your workload runs in, and that the machine's memory is encrypted |
| Can the host's owner read your workload's memory? | Yes | No |
| Good for | Public services, data you have already encrypted, batch jobs on public data | Private data and services that hold keys |

Workloads go to confidential hosts unless you say a trusted one is enough. Your keys are released to a host only after its evidence passes your policy. GPUs come in the same two kinds. Confidential computing does not cover side-channel flaws that the chip vendor hasn't fixed.

## How it works

1. A machine that wants to host sends signed evidence from its hardware. It is admitted if that evidence traces back to a hardware root on the network's trusted list. A phone or laptop without such hardware can use the network but can't host.
2. The host publishes what it offers, and the network tests that the capacity is really there.
3. You describe what you need, for example an AMD SEV-SNP host with debugging turned off, and search. Only what a host has proven counts as a match, and your requirement stays in force for as long as you use the host.
4. You pay for what you use by offering capacity of your own, starting at twice what you consume. Established accounts also get a small free allowance. Some hosts can charge money instead, through a payment service outside the network.

Members vote on the trusted hardware list, on which roles machines hold and on how much everyone gives back. Admissions, votes and scores go into a signed log that anyone can check. There is no token, no coin and no blockchain ledger.

## What you get from it

- You can trade spare capacity for the kind you need. Someone with idle GPUs can cover part of their storage use with them.
- Files in secure storage are encrypted and split across independent hosts. No single host gets enough pieces to rebuild one, and a file survives the loss of some of its hosts. You hold the manifest that puts it back together.
- You and another member can agree to keep copies of each other's data and services, and fail over when one side goes down.
- You can recompute any admission, score or vote result from the log and check it yourself.

## Read the design

The [architecture](docs/architecture.md) covers the whole system on one page and links to the details of each part, including the [computing classes](docs/computing-classes.md) behind the table above.

- [Specification](docs/SPEC.md): every planned feature and its status
- [Roadmap](ROADMAP.md): what gets built, in what order
- [Threat model](docs/threat-model.md): the attacks the design defends against
- [Open issues](https://github.com/automate-the-things/letstrust.net/issues): the work, feature by feature

## License

You can use letstrust.net under the [AGPL-3.0](LICENSE). If its source-disclosure terms don't suit you, Automate The Things, LLC sells a [commercial license](LICENSE-COMMERCIAL.md); write to licensing@automatethethings.com.
