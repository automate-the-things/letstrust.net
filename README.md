# letstrust.net

letstrust.net is a peer-to-peer network, still being designed, where people and hosting providers share storage, compute, GPUs and bandwidth. It is the free tier of the trusted platform.

Before a machine can host anything for others, it has to prove what hardware it runs on. You pick a host by what it has proven. If you run your workload on confidential hardware, you don't have to trust whoever owns the machine.

There is no release and no network to join yet.

## How it will work

A machine that wants to host sends evidence from its own hardware, such as a TPM. The network accepts it only if that evidence traces back to a hardware root on its trusted list. The list starts with a published set, and members vote on changes to it. A phone or laptop without that hardware can still use the network, but it never holds anyone else's data.

Members also vote on which roles machines hold and on how much you give back for what you use. Every admission and vote is signed and written to a log, and the results are computed from the log. You can run the same computation and check the answer.

Hosts can also say things about themselves that they haven't proven. The network shows those as statements, so you can tell them apart.

There is no token, no coin and no blockchain ledger.

## Read the design

Start with the [architecture](docs/architecture.md). It covers the whole system on one page and links to the detailed page for each part.

- [Specification](docs/SPEC.md): every planned feature and its status
- [Roadmap](ROADMAP.md): what gets built, in what order
- [Threat model](docs/threat-model.md): the attacks the design defends against
- [Open issues](https://github.com/automate-the-things/letstrust.net/issues): the work, feature by feature

## License

You can use letstrust.net under the [AGPL-3.0](LICENSE). If its source-disclosure terms don't suit you, Automate The Things, LLC sells a [commercial license](LICENSE-COMMERCIAL.md); write to licensing@automatethethings.com.
