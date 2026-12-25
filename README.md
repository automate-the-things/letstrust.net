# letstrust.net

letstrust.net is a free peer-to-peer network that joins privately owned sites into one cloud. Each member runs the trusted platform on their own hardware, and that site is an isolated cell: a small data center with its own keys, users and rules. Members run workloads on each other's machines and publish services that anyone on the network can find in its registry.

Every machine that hosts for others proves what it is running before it gets any work. On a confidential host, the memory your workload uses is encrypted, and the person who owns the machine can't read it.

The network is still being designed. You can read the whole design here, but there is no release to install yet.

## Why run a workload here

With a commercial cloud, one company owns the machines, sets the prices and decides who can stay. Most of what happens on the host you take on its word. On letstrust.net:

- You check the host yourself. Its hardware signs evidence of the firmware, kernel and software it started, your own verifier compares that with your policy, and your keys are released only if it passes.
- You can leave. Your site runs the same platform as everyone else's, so a workload can move to another member or back to your own hardware.
- No single company can switch it off. The machines belong to independent members in different places, and the members vote on the network's rules.
- What you own can pay your way. Idle disks, processors, GPUs and bandwidth earn you the use of someone else's, and you can sell premium services to other members.

## Trusted and confidential computing

Encryption usually protects data on disk and on the wire. While a program is using the data, it sits in memory where whoever controls the machine can read it. Confidential computing encrypts that memory too. Trusted computing proves which software a machine started, so a tampered host is found before it gets your work.

You choose which one a workload needs:

| | Trusted host | Confidential host |
|---|---|---|
| Hardware | TPM 2.0, or DICE on small devices | AMD SEV-SNP, Intel TDX or Arm CCA |
| What it proves | Which firmware, kernel and software it started | The same for the virtual machine your workload runs in, and that its memory is encrypted |
| Can the host's owner read your workload's memory? | Yes | No |
| Good for | Public services, data you have already encrypted, batch jobs on public data | Private data and services that hold keys |

Workloads go to confidential hosts unless you say a trusted one is enough. GPUs come in both kinds. Hosts prove themselves again every hour, and one that fails is suspended at once. Side-channel flaws that the chip vendor hasn't fixed are outside what confidential computing can protect.

## Trusted services

A member can publish a service, such as a managed database or a signing service, for the rest of the network to use. Its entry in the registry is signed and says who runs it, which computing class it runs in and what its operator has proven about it. An independent verifier countersigns the manifest that describes it.

As a consumer you search by what you need, for example a database on confidential hosts in two regions. Only proven facts count as a match. You see the operator's reputation and any broken service levels before you connect, and your client checks the running service itself. A service that stops passing its checks drops out of the search results.

## Peering across regions

Two members can sign a peering agreement to replicate data and run each other's services. There are two ways to set it up:

- Active/active: both sites run the service and take traffic at the same time. If one goes down, the other keeps serving.
- Active/passive: one site takes the traffic while the other holds a replica of the data and a standby copy of the service. If the active site goes down, other members confirm the outage and the standby takes over.

The agreement names the data, the sites, how much data loss is acceptable and how fast a failover has to finish. Replication can be synchronous within a region or asynchronous between regions. Data travels encrypted, and the peer's site gets keys only after it proves its state. Failover drills run every 90 days by default, and their measured results are logged.

Add a second agreement and you have three sites in as many regions without renting a data center.

## The free tier

The free tier works by barter: to use free resources, you give free resources to other members. The starting rate is two for one, counting every copy. If you store 20 GB in three copies, you are using 60 GB, so you share 120 GB. You can cover part of what you owe in one kind of resource with another, such as storage with GPU time.

The network tests that shared capacity is really there before it counts. Members can vote to change the rate.

Providers can also sell premium services and capacity on their own terms. If you have no hardware to share, you can buy what you need from them.

## Reputation

Every node and operator has a public score. A new node starts near the bottom and earns its first points by helping to absorb denial-of-service attacks on the network. After that, its score grows with uptime, passed attestations, proven capacity and work done for others. It rises slowly and drops at once when a node fails its checks.

A higher score puts your offers further up in search and opens up bigger jobs, from hosting storage to running part of the network itself. Scores can't be bought or transferred. They are calculated from a public signed log, so anyone can recompute one and check it.

## Read the design

The [architecture](docs/architecture.md) covers the whole system on one page. These go deeper:

- [Computing classes](docs/computing-classes.md), [trusted services](docs/trusted-services.md) and [peering](docs/peering.md)
- [The barter rule](docs/contribution-rule.md), [reputation](docs/reputation.md) and [DDoS protection](docs/ddos-protection.md)
- [Threat model](docs/threat-model.md): the attacks the design defends against
- [Specification](docs/SPEC.md) and [roadmap](ROADMAP.md): every planned feature and the order it gets built in
- [Open issues](https://github.com/automate-the-things/letstrust.net/issues): the work, feature by feature

## License

letstrust.net is dual-licensed:

1. **GNU Affero General Public License v3.0 (AGPL-3.0)** - [LICENSE](LICENSE)
2. **Commercial License** - [LICENSE-COMMERCIAL.md](LICENSE-COMMERCIAL.md)
