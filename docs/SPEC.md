# letstrust.net specification

> **Status: NORMATIVE** · Scope: the whole repository · Last verified: 2026-12-10
> Conflicts with this document are defects. Fix them here first.
> [ROADMAP.md](../ROADMAP.md) orders the work this file specifies; the two agree feature for feature.

A feature listed in this file, in any status, is never deleted: not its docs or its issues. Removing or re-scoping a feature needs the owner's change to this file.

## Purpose

letstrust.net is the free P2P tier of the trusted platform: a network of attested hosting providers and services, kept at parity with the self-run platform and the paid service.
This repository holds the network's own material: how the network is operated, the onboarding guides for tenants, operators and service publishers, and the network's public site.
The platform that runs the network, and its P2P plan, belong to go-trusted-platform (`go-trusted-platform/docs/SPEC.md`, `go-trusted-platform/docs/p2p/`); this repository consumes that plan and owns no platform code.

## Boundaries

- Owns the network's runbooks, its onboarding guides, its public status and its public site.
- Owns no platform code: admission, claims, search, roles, the trust log, ingress and placement are go-trusted-platform rows and the rows of the libraries it names.
- Restates no platform requirement; a guide links the platform's page and explains the journey.
- Never holds an internal host name, an address, the AS number or a prefix; examples use the documentation ranges (RFC 5737, RFC 3849, RFC 5398), and CI refuses the rest.
- No coin, token, payments or escrow.
- Nothing is published or deployed without the owner's go.

## Features

| Feature | Status | Requirements | Detail |
|---|---|---|---|
| network-site | planned | The public explainer site (#4): what the network is, the three offerings and the three modes, the current launch stage, and the entry points to the guides. It follows the company website's launch. It is published only with the owner's go. | none |
| tenant-onboarding | future | The tenant guide (#5): reach a gateway, register a hardware authenticator as the first administrator, hold the recovery shares, and enrol devices by claim. It states the account limits and the failure cases the platform returns. | none |
| operator-onboarding | future | The operator guide and terms (#6): the operator account, the operator terms, qualifying hardware, the admission request, the node states and the typed refusals. It explains how a node's roles are granted and lost. At stage 0 it serves invited operators only. | none |
| service-publishing | future | The service publisher guide (#7): how a Hybrid deployment publishes service and resource records. It explains attested attributes against stated ones, quotas, delisting, and how a record appears in network search. | none |
| network-status | future | The public network status (#8), an observability gate before stage 1: the launch stage, the health of the company-run roles and the trust log's published checkpoints. It shows no internal host, address, AS number or prefix. | none |
| network-operations | future | The runbooks for the roles the company runs at stages 0 and 1 (#9): the testnet genesis ceremony and its published genesis document, governance operations, and the rehearsals the stage 1 gate names. It records each stage's entry criteria as met or open. | none |

## Interfaces

- The public site: static pages built from this repository; none is published yet.
- The guides and runbooks: markdown under `docs/`, one folder per feature once its work starts.
- The platform's plan, read and never restated: `go-trusted-platform/docs/p2p/`.

## Release criteria

- The network's launch stages are the platform's (`go-trusted-platform/docs/p2p/launch-stages.md`); this repository has no release-candidate milestone of its own.
- Stage 0 (testnet) needs from this repository: the genesis document published, operator-onboarding for invited operators, and tenant-onboarding covering the minimum stage 0 run.
- Stage 1 (public launch) needs from this repository: network-status live, the operator terms published, and network-site live with the owner's go.
