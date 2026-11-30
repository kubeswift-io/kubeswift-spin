# 0004: One runtime rootfs image plus the unchanged Spin application artifact

Status: accepted; amended by [ADR 0015](0015-local-application-delivery.md),
which lets warm replicas start from a KubeSwift-mounted copy of the
unchanged application artifact when the platform enables it, and by the
amendment below on the image user.

## Context

A SwiftSandbox boots an OCI image as its root filesystem. A SpinApp names a
Spin OCI artifact, which is a manifest plus Wasm layers, not a filesystem
image. Options were to convert every application into a bootable image, or
to boot a generic Spin image that pulls the application.

## Decision

Build one runtime image (`kubeswift-spin-runtime`) containing the pinned
static Spin binary and an entrypoint. Every SpinApp boots it; Spin pulls
`SpinApp.spec.image` at start with `spin up --from`. The entrypoint drops
root to UID 65532 because KubeSwift runs the workload as root and ignores
the image user.

## Consequences

- No per-application image builds or registries; nodes materialize one
  rootfs, and warm pools can hold it booted.
- The guest needs egress to the application registry, which excludes
  network mode `none`, and private registries would need credentials in the
  guest, which are not supported. Host-side artifact projection is proposed
  upstream.
- Spin version upgrades are runtime image upgrades and roll replicas.

## Update (KubeSwift v0.16.0, 2026-10-05)

The decision stands. Private application registries are now supported:
KubeSwift v0.16.0 delivers `imagePullSecrets` to the guest as secret files
and the entrypoint writes them to Spin's Docker configuration
([ADR 0006](0006-secrets.md),
[executor-contract.md](../executor-contract.md#registry-credentials)). The
credentials are therefore inside the guest. KubeSwift v0.16.0 also added
read-only artifact projection (`spec.artifacts`), but Spin 4.2.1 cannot run
an application from a local OCI layout, so Spin still pulls the application
inside the guest
([kubeswift-sandbox-artifact-projection.md](../upstream/kubeswift-sandbox-artifact-projection.md)).

## Amendment: the image user is root (KubeSwift v0.25.0)

KubeSwift v0.25.0 and later run a sandbox workload as its image's `USER`
once the SwiftKernel is `kernels/sandbox:6.6.22` or later, and give that
user the sandbox's Secret files. The runtime image set `USER 65532`, so on
such a kernel the entrypoint started without root: compile mode refused to
run, and Spin could read the original Secret files. Spin already gets its
own copies of the Secret-backed runtime configuration and, on the registry
path, of the registry credentials, so the added exposure was the registry
credentials on the local-application path, where Spin holds none (ADR
0015), and any keys of a Docker config file outside `auths`. The runtime
image now sets `USER 0:0` (its distroless base sets 65532, and an image
cannot leave the user unset). The entrypoint starts as root on every kernel
and drops to UID 65532 before it runs Spin, as before. On older kernels
KubeSwift records an `ImageUserIgnored` Warning Event, as it did for 65532.
In `up` mode the entrypoint refuses to run with Secret files when it did
not start as root, as compile mode already did, so a runtime image or
sandbox with another user fails instead of giving Spin the files. Setting
`spec.securityContext.runAsUser: 0` instead was not chosen: a sandbox that
sets `securityContext` fails with `KernelUnsupported` on older kernels,
and kubeswift-spin cannot see the kernel version.
