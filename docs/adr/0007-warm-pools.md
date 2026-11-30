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

The decision stands, and the check follows KubeSwift's checkout in two
places. KubeSwift v0.25.0 added `nestedVirtualization` to pools and boots
a claiming sandbox cold unless it resolves to the pool's value; a pool set
to `Enabled` is now refused, like a GPU or model pool. The node selector
is compared as KubeSwift compares it: every label the sandbox requires
must be one the pool requires. The exact comparison used before refused a
pool that requires more labels, which KubeSwift accepts, and no replica
was created. The egress proxy, egress credentials and SPIFFE identity that
KubeSwift compares need network mode `proxied` or `brokered`, so the
network mode comparison already covers them.
