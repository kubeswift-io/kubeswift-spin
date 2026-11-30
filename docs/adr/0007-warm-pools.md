# 0007: Warm pools are optional capacity, checked for compatibility

Status: accepted

## Context

SwiftSandboxPool keeps pre-booted microVMs for fast checkout. KubeSwift
v0.15.1 checkout compares only image, network mode and verification key.

## Decision

An executor profile may name a pool. Each replica is still its own
SwiftSandbox with `poolRef`; the pool is never the replica set.
kubeswift-spin compares the full slot shape (image, CPU, memory, network
mode, rootfs mode, kernel profile, verify key, node selector, and on
KubeSwift v0.16.0 exposed ports, egress allowlist and ingress peers; no
GPU, no model) and refuses a missing or incompatible pool with
`WarmPoolIncompatible`. When the pool is compatible but empty, KubeSwift's
cold fallback applies.

## Consequences

- Pools never silently change a replica's shape.
- The full-shape check duplicates logic KubeSwift should own; proposed in
  [kubeswift-sandbox-pool-shape-enforcement.md](../upstream/kubeswift-sandbox-pool-shape-enforcement.md).

## Update (KubeSwift v0.16.0, 2026-10-05)

The decision stands. KubeSwift v0.16.0 compares the full slot shape at
checkout and boots cold on a mismatch (kubeswift-io/kubeswift#733).
kubeswift-spin keeps its own check, so an incompatible pool is reported as
`WarmPoolIncompatible` instead of silently booting cold.

## Update (KubeSwift v0.25.0 to v0.30.0, 2026-11-30)

The decision stands, and the check follows KubeSwift's checkout in more
places. KubeSwift v0.25.0 added `nestedVirtualization` and v0.26.0
`identity.spiffe` to pools, and boots a claiming sandbox cold unless it
asks for the same; a pool with either set to `Enabled` is now refused,
like a GPU or model pool. KubeSwift needs network mode `proxied` or
`brokered` for an identity, but checks that for pools only in the pool
controller, so a `restricted` pool with an identity is admitted. The egress
proxy and egress credentials apply only in those modes, so the network
mode comparison covers them.

The node selector is compared as KubeSwift compares it: every label the
sandbox requires must be one the pool requires. The exact comparison used
before refused a pool that requires more labels, which KubeSwift accepts,
and no replica was created. Such a pool narrows where warm replicas run;
a replica that boots cold uses the executor's selector. Egress CIDRs are
compared in canonical form, as KubeSwift compares them.
