# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
uses semantic versioning.

Releases that change the rendered SwiftSandbox spec (and therefore replace
running replicas on upgrade) say so under "Upgrade notes".

## Unreleased

### Security

- Go 1.26.12 for the controller image, the runtime image build and the
  test images, Go 1.27.5 for the cache signer image, and
  `golang.org/x/net` v0.64.0 in the controller module: GO-2026-7037,
  GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 (`net/http`,
  `net/http/httputil`, `mime/multipart`, `golang.org/x/net`). The runtime
  entrypoint imports none of these packages, so the published runtime
  image `spin-4.2.5-r2` is not affected and is not rebuilt; the next
  runtime image is built with Go 1.26.12.
- OpenTelemetry v1.48.0 and gRPC v1.85.0 in the controller module, for
  GHSA-49pp-h3pg-v763, GHSA-fjhj-hvgg-j937 and GHSA-g3pw-h497-xqr9 in the
  OTLP trace exporter. The controller, cache manager and cache signer link
  the exporter through controller-runtime but never configure one, so none
  of them affected kubeswift-spin. GHSA-fjhj-hvgg-j937 has a scanner
  exception for the `otlptrace` module, whose advisory data has no last
  affected version (see docs/security-model.md).
- The cache signer's cosign moves to v3.1.7 (sigstore 1.11.4, sigstore KMS
  client modules 1.11.4, `golang.org/x/net` v0.64.0 for GO-2026-7051 and
  GO-2026-7052). cosign v3.1.6 fixes GHSA-2x42-5f92-cm4x,
  GHSA-vv3j-mww7-7h5p, GHSA-m887-h3mp-ww97 and GHSA-8984-84r5-8mvx, which
  concern verification and cosign's local OCI layouts; the signer only
  signs remote digests, so none of them affected it. cosign v3.1.7
  fixes GO-2026-6225, so its scanner exception is removed; the chart still
  refuses `azurekms://` keys and `AZURE_*` variables, which are not tested
  with the signer. Signer images passed the compiled-cache e2e in private
  mode on a lab cluster (151 checks each): with cosign v3.1.6 on KubeSwift
  v0.34.0, and with v3.1.7 on KubeSwift v0.35.3.

### Changed

- Troubleshooting describes what the namespace label
  `kubeswift.io/launcher-isolation=enforced` refuses (exec, attach and
  port-forward into any pod, including `kubectl port-forward` to a
  SpinApp's Service) and what keeps working (pod logs and
  `swiftctl sandbox logs`). SpinApps started cold and warm on the lab
  cluster in a namespace with that label, as fast as without it.

- The KubeSwift test dependency is v0.34.0 (was v0.30.1): the contract
  test of `internal/sandboxapi` and envtest use its Go types and CRDs. No
  sandbox or placement CRD changed. The published v0.3.2 chart passed the
  KVM e2e (all phases but 6) and the local-application e2e (all phases,
  private mode) on KubeSwift v0.34.0 on the lab cluster.

- The KVM e2e scripts stop at preflight when the test namespace is
  labelled `kubeswift.io/launcher-isolation=enforced`: KubeSwift v0.32.0
  and later refuse exec into any pod there, and the scripts exec into
  their own client pods. They also stop when the namespace has no such
  label and the KubeSwift controller runs with the KubeSwift v0.34.0 chart
  value `launcherSAGate.labelLauncherNamespaces` (off by default), which
  sets the label when the first sandbox starts; label the test namespace
  `kubeswift.io/launcher-isolation=disabled` to run them there (see
  test/e2e/README.md). On the lab cluster, `kvm-e2e.sh` stopped at
  preflight with the namespace labelled `enforced` and ran with it labelled
  `disabled`; the other cases are untested.

- The example applications use spin-sdk 8.0.0 (from 7.0.0), with the same
  features. Their HTTP handlers now export `wasi:http/handler@0.3.2`
  (was 0.3.0) and pass `make example-test` with the pinned Spin v4.2.5;
  the KVM e2e has not run with them yet. The example artifacts published
  from the next release on are built with spin-sdk 8.0.0; artifacts
  already published do not change. The controller and the runtime image
  are unchanged.

## v0.3.2 (2026-12-03)

A patch release for KubeSwift v0.25.0 and later. The cache signer no
longer refuses the compiler sandboxes of KubeSwift v0.28.0 and later
(tested in envtest only). The runtime image starts as root on the
SwiftKernels on which KubeSwift runs the image's user, which also stops
Spin from reading the original Secret files there (see Security). Warm
pools are compared with the sandbox as KubeSwift compares them at
checkout, and a replica that no node can take says why. No API change is
required, but warm pools and pinned runtime images may need updating, and
the default runtime image changes (`spin-4.2.5-r2`), so upgrading from
v0.3.1 replaces each replica that uses it once (see Upgrade notes).

### Fixed

- A warm pool whose `nodeSelector` requires more labels than the SpinApp's
  executor profile is no longer refused with `WarmPoolIncompatible`, which
  left the SpinApp with no replicas. The node selector is now compared as
  KubeSwift compares it at checkout: every label the sandbox requires must
  be one the pool requires.
- A warm pool with `nestedVirtualization: Enabled` (KubeSwift v0.25.0 and
  later) or `identity.spiffe: Enabled` (v0.26.0 and later) is refused with
  `WarmPoolIncompatible`. KubeSwift boots a Spin sandbox cold from such a
  pool, so its replicas started without a warm slot and nothing on the
  SpinApp said why.
- Egress CIDRs of a warm pool are compared in canonical form, as KubeSwift
  compares them, so `10.0.0.5/24` in the executor and `10.0.0.0/24` in the
  pool are no longer refused.
- A replica whose launcher pod no node can take now says why on the
  SpinApp: `Progressing` reads "sandbox <name> is waiting: Pending: waiting
  for a node: ..." with the scheduler's reason. KubeSwift v0.25.0 and later
  report this only in the sandbox's `status.message` and an Event, with no
  condition, so the SpinApp showed only how many sandboxes were running.
  When the waiting replica is the surge replica of a rolling update, the
  `Progressing` reason is `SandboxCreating` with that message instead of
  `RollingUpdate`, as for any other waiting replica.
- Condition messages are truncated on a UTF-8 character boundary, so a
  truncated non-ASCII message no longer makes the controller patch the
  SpinApp status on every reconcile.
- The cache signer no longer refuses every compiler sandbox on KubeSwift
  v0.28.0 and later. KubeSwift stores `spec.operatingMode: Running` on
  every SwiftSandbox since v0.28.0, and the signer refused it because a
  compiler never set that field, so no cache was signed
  (`CompilerCheckFailed`) and replicas ran without one. The signer now
  accepts `operatingMode` with the value `Running` only. Tested in envtest
  with the KubeSwift v0.29.0 CRDs; the compiled-cache e2e was not run on
  v0.29.0.
- The runtime image (`spin-4.2.5-r2`) sets `USER 0:0`. KubeSwift v0.25.0
  and later run an image's `USER` once the SwiftKernel is
  `kernels/sandbox:6.6.22` or later, and give it the sandbox's Secret
  files. With `USER 65532`, the entrypoint started without root there, so
  compile mode refused to run (see also Security). The entrypoint now
  starts as root on every kernel and drops to UID 65532 before it runs
  Spin, as on older kernels, where KubeSwift still records an
  `ImageUserIgnored` Warning Event. Validated with the KVM e2e (phases 1
  to 5 and 7 to 9) on KubeSwift v0.30.0 with `kernels/sandbox:6.6.25`;
  compile mode, local applications and the private registry were not run
  on that kernel.
- The KVM e2e's warm-pool phase passes the base executor's
  `spin.kubeswift.io/runtime-image` annotation to the executor it creates,
  so it no longer fails with `WarmPoolIncompatible` when the runtime image
  is set on the executor. Phase 1 also checks that the workload starts as
  root (`status.user`), and `make runtime-test` checks the GID and
  `no_new_privs` of the Spin processes and the new refusal.

### Security

- With KubeSwift v0.25.0 or later and `kernels/sandbox:6.6.22` or later,
  runtime images up to `spin-4.2.5-r1` let Spin read the original Secret
  files. Spin already gets copies of the Secret-backed runtime
  configuration and, on the registry path, of the registry credentials;
  the added exposure was the registry credentials on the local-application
  path and any keys of a Docker config file outside `auths`. Fixed by the
  `spin-4.2.5-r2` runtime image (see Fixed). In `up` mode the entrypoint
  now also refuses to run when it did not start as root and
  `KUBESWIFT_SPIN_REGISTRY_AUTH_FILES` or
  `KUBESWIFT_SPIN_RUNTIME_CONFIG_FILE` is set, as compile mode already
  did.
- Go dependencies: OpenTelemetry v1.47.0 (GO-2026-6974) in the controller
  module, and `klauspost/compress` v1.20.2 (GO-2026-6865), OpenTelemetry
  v1.47.0 and `golang.org/x/net` v0.63.0 (GO-2026-6860, GO-2026-6866) in
  the cache signer's cosign module.
- The cache signer image is built with Go 1.27.4 (GO-2026-6859 in
  `net/http`).

### Changed

- Go 1.26.11 for the controller and runtime images, and the KubeSwift test
  dependency is v0.29.0, so the contract test and envtest use the v0.29.0
  Go types and CRDs.
- The example applications build `spin-sdk` 7.0.0 with only the features
  they use (`http`, `json`, `key-value`, `llm`, `variables`). The default
  `pg` feature pulled in `chrono`, which is unmaintained
  (RUSTSEC-2026-0543, informational) and failed every full OSV-Scanner
  scan of `main`, and therefore the release gate. The Postgres crates
  are no longer in the examples' lockfile.
- The OSV-Scanner exception for GO-2026-5932 (`golang.org/x/crypto/openpgp`
  through cosign) is removed: the cache signer's cosign module has used
  `golang.org/x/crypto` v0.59.0, which the advisory lists as fixed, since
  the dependency updates in this release.

### Upgrade notes

- The default runtime image changes (`spin-4.2.5-r2`), so upgrading
  replaces each replica that uses it once.
- A warm pool's `image` must be the exact runtime image reference the
  controller uses. Update the `image` of every SwiftSandboxPool that an
  executor selects to the new reference (by digest, from the release's
  `images.txt`) with the upgrade; until then its SpinApps report
  `WarmPoolIncompatible` and get no new replicas.
- A warm pool with `nestedVirtualization: Enabled` or
  `identity.spiffe: Enabled` is now refused (`WarmPoolIncompatible`).
  Remove such a pool from the executor or drop those fields from it.
- If your values set `runtimeImage.tag` or `runtimeImage.digest`, or an
  executor sets `spin.kubeswift.io/runtime-image`, upgrading keeps that
  image. Change it to `spin-4.2.5-r2`: the Security fix is in that image.
- With compiled caches enabled, caches are rebuilt for the new runtime
  digest; until a cache is ready, replicas start without one, as on first
  use.
- A compile that is running while KubeSwift is upgraded from v0.27 or
  earlier to v0.28.0 or later fails the signer's check once
  (`CompilerCheckFailed`): the API server adds `operatingMode` to the
  stored spec, so it no longer matches the hash recorded at creation. The
  next compile attempt is signed as usual.

## v0.3.1 (2026-10-29)

A patch release that corrects the lifecycle of the SwiftArtifactPlacements
kubeswift-spin creates. No API or configuration change is required, and
the runtime image is unchanged (`spin-4.2.5-r1`), so upgrading from v0.3.0
replaces no running replica.

### Fixed

- Disabling local applications (`localApplication.enabled=false`) or
  compiled caches (`compiledCache.enabled=false`) now removes the
  placements that only that feature owns. Up to v0.3.0 they stayed in
  their namespaces, kept the artifact prepared on the pool's nodes and
  reported `PoolNotFound` once their pool was deleted, until someone
  deleted them by hand. The controller now deletes them in the namespaces
  it watches; placements of a feature that is still enabled are never
  touched.
- Placements that v0.3.0 and earlier left behind are removed
  automatically after the upgrade; no manual cleanup is needed.
- A placement is deleted only once it is at least five minutes old. While
  a rollout that turns a feature on or off runs, the old and the new
  controller and cache manager can run side by side; the minimum age
  keeps them from creating and deleting the same placement in a loop.
  Disabling a feature therefore removes a placement younger than five
  minutes when it reaches that age.
- Only placements that carry every ownership mark kubeswift-spin puts on
  them (labels, the key or record UID annotation, the derived name and the
  matching artifact) are deleted. Placements that kubeswift-spin did not
  create, or that miss any mark, are left alone. When a
  SpinCompiledCache record no longer exists, the cache manager now applies
  the same rule to its placements; it used to match on the record's labels
  alone.
- A compiled-cache record deleted and recreated under the same name (a
  new UID) no longer leaves its earlier placement in the way
  (`PlacementConflict` until it was deleted by hand); the cache manager
  replaces it.

Unchanged:

- A temporary `PoolNotFound` never causes a placement to be deleted:
  while an executor still names the pool, the placement is kept and is
  prepared again once the pool exists.
- With local applications enabled, a placement no SpinApp wants any more
  (the SpinApp was deleted or rolled to another digest) is still kept for
  `localApplication.retention` (default 24 hours) so that a rollback finds
  it.

### Upgrade notes

- The chart grants the controller list, watch and delete on
  `swiftartifactplacements` automatically, through a ClusterRole and
  ClusterRoleBinding `<fullname>-placement-cleanup`, whenever compiled
  caches or local applications are disabled (the default). It never
  grants create, update or patch. Where the SwiftArtifactPlacement API is
  installed, a controller deployed without that permission exits at
  startup and lists the missing permissions.
- To keep a feature's placements, enable the feature before or in the
  same upgrade.
- Cleanup covers the namespaces the controller watches
  (`controller.watchNamespaces`); placements in other namespaces are left
  (docs/local-application.md and docs/compiled-cache.md give the
  `kubectl delete` command). kubeswift-spin assumes one release owns a
  given set of watched namespaces.

## v0.3.0 (2026-10-26)

Optional local applications
([ADR 0015](docs/adr/0015-local-application-delivery.md),
[docs/local-application.md](docs/local-application.md)), off by default.
Warm replicas of an eligible SpinApp start Spin from a verified copy of
their own application artifact that KubeSwift placed on the pool's nodes;
on the KVM lab this took the time from dispatch to the first response from
751 to 514 ms at p50 without, and from 467 to 113 ms with, the compiled
cache. The runtime image moves to Spin v4.2.5 (`spin-4.2.5-r1`), so
upgrading replaces each replica that uses the default runtime image once.
With local applications disabled, it behaves as v0.2.1 apart from the new
runtime image.

The v0.3.0-rc1 release artifacts were validated on the KVM lab with
KubeSwift v0.20.0 (docs/compatibility.md): the upgrade from v0.2.1 and the
rollback to it, every phase of the KVM end-to-end test including the
private registry phase, and the compiled-cache and local-application
end-to-end tests against a registry behind a private CA. v0.3.0 differs
from v0.3.0-rc1 in documentation, version strings, a test script fix, and
the cache signer's cosign (v3.1.4, below), which passed the compiled-cache
end-to-end test before the release. Local applications and compiled caches
have run on linux/amd64 only.

### Added

- Local applications (ADR 0015, [docs/local-application.md](docs/local-application.md)),
  off by default: new warm replicas of a digest-pinned SpinApp start Spin
  from a verified copy of their own application artifact, which KubeSwift
  placed on the pool's nodes, instead of pulling it from the registry in
  the guest. Enabled by the chart value `localApplication.enabled` (which
  requires `localApplication.nodeCacheBounded=true` and
  `runtimeImage.digest`), the namespace label
  `spin.kubeswift.io/local-application=enabled` and the executor annotation
  `spin.kubeswift.io/local-application: enabled`; a SpinApp can opt out
  with the same annotation set to `disabled`.
  - Runtime image: the entrypoint verifies the mounted OCI layout from the
    expected digest, copies what Spin needs into its tmpfs, writes the
    locked application as `spin up` would and starts `spin trigger http`;
    any failed check starts `spin up --from` unchanged
    (`internal/spinlayout`). Without `KUBESWIFT_SPIN_APP_DIGEST` nothing
    changes.
  - The cache manager keeps one SwiftArtifactPlacement per namespace, pool,
    image and pull Secret, with per-namespace and per-hour limits and a
    retention period. It runs when compiled caches or local applications
    are enabled; with only local applications its RBAC has no SwiftSandbox
    or record access.
  - The controller attaches the artifact to new warm replicas once their
    placement is prepared, reports the `LocalApplication` condition and
    Events, counts lookups and attachments, and holds the feature for a
    SpinApp for 30 minutes after a replica that carried it failed (not for
    runtime image failures). It reads application placements and
    namespaces (new RBAC with the feature enabled). Replicas are never
    replaced because the feature appears, changes or goes away.
- `make spinlayout-golden`: compares the converter with the real
  `spin up --from` of the pinned Spin, in CI.
- The KVM e2e `test/e2e/local-application-e2e.sh`, and
  `PERF_LOCAL_APPLICATION=1` for `hack/perf-startup.sh`.

### Changed

- The runtime image moves to Spin v4.2.5 (`spin-4.2.5-r1`), signed release
  binaries verified with `hack/verify-spin-release.sh`. Spin 4.2.4 fixed a
  crafted component id in an OCI application writing outside Spin's assets
  directory. Spin 4.2.5 uses Wasmtime 50.0.0
  (`runtimecontract.WasmtimeCacheVersion` is now `wasmtime-50.0.0`).
- The cache signer's cosign moves to v3.1.4 (sigstore 1.11.1, sigstore KMS
  client modules 1.11.1), built with Go 1.27.3. KubeSwift v0.20.0 verifies
  with cosign v3.1.3 and accepts its signatures (compiled-cache e2e).
- Test scripts read container and console logs completely before matching
  them, so the runtime-image and local-application tests no longer fail
  on SIGPIPE when the line is found.
- The entrypoint drops `SPIN_LOCKED_URL`, `SPIN_WORKING_DIR`,
  `SPIN_LOCAL_APP_DIR`, `SPIN_LOG_DIR`, `RUNTIME_CONFIG_FILE`,
  `SPIN_HTTP_LISTEN_ADDR`, `SPIN_TLS_CERT` and `SPIN_TLS_KEY` from the
  environment it passes to Spin, and treats every `KUBESWIFT_SPIN_*`
  variable as its own. The controller sets none of them.

### Upgrade notes

- The default runtime image changes, so every replica of an executor that
  uses it is replaced once after the controller upgrade (one at a time).
- Compiled caches are rebuilt for the new runtime image (a new runtime
  digest and Wasmtime version); until a new cache is ready, replicas start
  without one, as on first use.
- Local applications need KubeSwift v0.19.3 or later: upgrade KubeSwift
  first.
- Before rolling the controller back below v0.3.0, remove
  `spin.kubeswift.io/local-application` from executors (older controllers
  reject unknown executor annotations). After such a rollback, SpinApps
  keep a stale `LocalApplication` condition, and application placements
  stay until deleted
  (`kubectl delete swiftartifactplacements -A -l spin.kubeswift.io/component=application-placement`).

## v0.2.1 (2026-10-24)

A hardening release for compiled caches: KubeSwift v0.19.3 becomes their
baseline, and the workarounds for KubeSwift v0.19.1 go. With compiled
caches disabled it behaves as v0.2.0. The runtime image is unchanged
(`spin-4.2.1-r3`), so upgrading replaces no replica.

The v0.2.1-rc1 release artifacts, which v0.2.1 matches except for
documentation, version strings and test scripts, were validated on the KVM
lab with KubeSwift v0.19.3 (docs/compatibility.md): the upgrade from
v0.2.0 and the rollback to it, every phase of the KVM end-to-end test
including the private registry phase, the compiled-cache end-to-end test
against a registry behind a private CA (including cold replicas, skipped
caches and failed placements), and the startup benchmark, which showed no
regression (docs/performance.md). Compiled caches have run on
linux/amd64 only.

### Added

- Chart value `compiledCache.signer.registryCABundle`: PEM CA certificates
  the cache signer and cosign trust, on top of the system roots, for a
  cache registry behind a private CA (KubeSwift's
  `sandboxMaterialize.registryCABundle` covers the rest of the path).
  Without it the signer could not sign caches in such a registry.
- `test/e2e/private-registry.sh`: a registry behind a private CA for the
  end-to-end tests. KVM e2e phase 6 runs against it
  (`E2E_PRIVATE_REGISTRY_DIR`) instead of pushing to a public scratch
  registry, and `compiled-cache-e2e.sh` has a private-registry mode and a
  fallback phase (cold replicas, skipped caches, refused placements,
  controller restart, cache pull Secret failures).
- `private-registry.sh copy` and `runtime` print `repository@digest` and
  take a `path:tag`; the e2e scripts pass it the registry's state
  directory; in private mode the wrong-key signing Job trusts the
  registry's CA, and phase 5 requires a warm replica to be skipped with
  `NotOnNode` after the claim (fixes from running them on v0.2.1-rc1).

### Changed

- Compiled caches need KubeSwift v0.19.3 or later. v0.19.2 fixed a warm
  replica that never became ready after its optional cache was skipped at
  the checkout (kubeswift-io/kubeswift#843) and a sandbox that failed when
  its cache pull Secret could not be used (#844); v0.19.3 uses a cache the
  node already holds for a replica that boots cold (#851). KubeSwift
  publishes no version kubeswift-spin can read, and v0.19.0 to v0.19.3
  have the same schema, so the requirement is documented, not detected.
  SpinApps without compiled caches keep the same KubeSwift requirements.
- The controller no longer replaces a warm replica whose cache KubeSwift
  skipped and that is not yet ready (the v0.2.0 workaround for #843), and a
  skipped cache never starts the 30-minute `DeliveryFailed` hold. The hold
  remains for a replica KubeSwift failed because of the cache, such as an
  artifact init container that failed, or a kernel without artifact
  mounts (a `KernelUnsupported` for another kernel feature no longer starts
  one). A hold now also ends on time when a reconcile is blocked.
- The placement gate (warm replicas get the cache once their pool's nodes
  are prepared) is documented as an optimization: a replica whose cache is
  skipped starts and becomes ready without it.
- The KubeSwift test dependency is v0.19.3.
- The cache signer's cosign is built with `github.com/go-chi/chi/v5`
  v5.4.0 (GHSA-j6qf-3m9c-vwj3, in a dependency of cosign).

### Upgrade notes

- With compiled caches enabled, upgrade KubeSwift to v0.19.3 first (its
  controller and sandbox-materialize from the same release), then
  kubeswift-spin (docs/compiled-cache.md#upgrading). Do not run compiled
  caches with this release on KubeSwift v0.19.1 or v0.19.2. Before
  upgrading kubeswift-spin, delete any warm replica KubeSwift v0.19.1 left
  not ready after skipping its cache (the upgrade guide shows how to find
  them): this release no longer replaces them.
- The deletion reason `compiled_cache_not_ready` of
  `kubeswift_spin_sandbox_deletions_total` is gone; alerts on it can be
  removed.

## v0.2.0 (2026-10-23)

Adds trusted compiled Wasmtime caches (ADR 0014). With compiled caches
disabled (the default) it behaves as v0.1.1, apart from the runtime image
upgrade below.

Compiled caches need KubeSwift v0.19.1 or later and the
`kernels/sandbox:6.6.17` SwiftKernel or later in the namespaces that use
them, and have run on linux/amd64 only. The v0.2.0-rc1 release artifacts,
which v0.2.0 matches except for documentation and version strings, were
validated on the KVM lab with KubeSwift v0.19.1, Spin Operator v0.6.1 and
Spin v4.2.1 (docs/compatibility.md): the upgrade from v0.1.1, the KVM
end-to-end test (every phase except the private registry phase), the
compiled-cache end-to-end test, and the release-time startup benchmark
against v0.1.1 on the same cluster, which showed no regression
(docs/performance.md).

### Added

- Trusted compiled Wasmtime caches (ADR 0014, docs/compiled-cache.md). Off
  by default; three switches turn them on: the chart value
  `compiledCache.enabled`, the namespace label
  `spin.kubeswift.io/compiled-cache=enabled` (an administrator's assertion
  of the prerequisites), and the executor annotation
  `spin.kubeswift.io/compiled-cache: enabled` (chart value
  `executors[].compiledCache`). A SpinApp can opt out with the same
  annotation set to `disabled`.
  - One `SpinCompiledCache` record (`spin.kubeswift.io/v1alpha1`, in the
    release namespace) per namespace, application digest, runtime digest,
    architecture and repository; unused records are deleted after a
    retention period, keeping each SpinApp's current and previous record.
  - The cache manager (`manager --mode=cache-manager`, its own
    ServiceAccount) compiles each record in a SwiftSandbox running the
    runtime image's compile mode, with no signing key or push credential;
    KubeSwift exports the result with platform credentials
    (`SwiftArtifactExportPolicy`). Compilers are bounded in size, time and
    concurrency, and failures back off from 1 minute to 6 hours.
  - The cache signer (`kubeswift-spin-cache-signer` image, its own
    Deployment and ServiceAccount, the only holder of the signing key)
    checks the compiler, its export and the artifact, and signs the digest
    with cosign v3.1.3 and claims for the kind, namespace, source, runtime,
    architecture and compiler. KubeSwift verifies them under a
    `SwiftArtifactVerificationPolicy`.
  - The cache manager keeps one `SwiftArtifactPlacement` per warm pool of
    a cache's consumers. New warm-pool replicas get the signed cache as an
    optional, platform-verified artifact at `/opt/kubeswift-spin-cache`
    once their pool is prepared; replicas that boot cold get it only when
    `compiledCache.fetchTimeout` is above `0s` (the default is `0s`). The
    cache is not part of the revision: it never replaces running replicas.
  - The runtime entrypoint uses the cache only from a read-only mount whose
    metadata names the replica's application, runtime and architecture,
    and drops `WASMTIME_CACHE_FILE` and `DISABLE_WASMTIME_CACHE` set
    anywhere else.
  - The SpinApp condition `CompiledCache` and the Events
    `CompiledCacheRequested`, `CompiledCacheReady`, `CompiledCacheFailed`,
    `CompiledCacheSkipped` and `CompiledCachePlacementFailed`. The cache
    never affects `Available` or `Progressing`.
  - Metrics `kubeswift_spin_compiled_cache_lookups_total`,
    `_attachments_total`, `_compilations_total` and `_signatures_total`,
    and the deletion reason `compiled_cache_not_ready`
    (docs/observability.md).
  - Workarounds for KubeSwift v0.19.1
    ([kubeswift-io/kubeswift#843](https://github.com/kubeswift-io/kubeswift/issues/843),
    [#844](https://github.com/kubeswift-io/kubeswift/issues/844)): a warm
    replica whose cache KubeSwift skipped after the checkout and whose
    readiness it never accepts is replaced, one per reconcile. After such a
    replacement, or after a replica fails on an unreadable cache pull
    Secret, the SpinApp's new replicas start without the cache for up to
    30 minutes (`DeliveryFailed`).
- The `multi-component` example.
- `test/e2e/compiled-cache-e2e.sh`, and `PERF_COMPILED_CACHE` in
  `hack/perf-startup.sh`.

### Changed

- The KubeSwift test dependency is v0.19.1, and Go is 1.26.10.
- The chart's Leases are restricted to each component's own Lease name.
- Releases also publish the cache signer image, with an SPDX SBOM, and
  list it in `images.txt`.

### Upgrade notes

- The runtime image is `spin-4.2.1-r3` (compile mode and the compiled
  cache mount). Upgrading replaces every replica that uses the chart's
  default runtime image.
- Upgrade with `--reset-then-reuse-values`, not `--reuse-values`, as the
  README describes: the new chart values must take their defaults. With
  `--reuse-values` the chart fails to render (`nil pointer evaluating
  interface {}.enabled`), because v0.1.1 has no `compiledCache` values.

## v0.1.1 (2026-10-12)

A patch release: the drain period of deleted replicas is configurable.
KubeSwift v0.16.4 or later is the recommended baseline; v0.16.3 remains the
minimum. Without the new settings nothing changes.

### Added

- The drain period of deleted replicas is configurable: how long a replica
  keeps running after its readiness was withdrawn, so requests in flight
  can finish, before KubeSwift stops it (`spec.termination.drainPeriod`).
  The annotation `spin.kubeswift.io/drain-period` on a SpinApp takes
  precedence over the same annotation on its executor (chart value
  `executors[].drainPeriod`); without either the field stays unset and
  KubeSwift's default applies (5 seconds for exposed sandboxes). Values are
  durations with units from `0s` to `10m`. Needs KubeSwift v0.16.3 or
  later. See docs/executor-contract.md (Drain period).
- Executor drain policy: `spin.kubeswift.io/max-drain-period` (chart value
  `executors[].maxDrainPeriod`, default KubeSwift's 10 minutes) caps the
  drain period of the executor's SpinApps. A SpinApp asking for more, or
  an invalid value, is reported as `UnsupportedConfiguration` with a
  Warning Event before any sandbox is created; an invalid executor value
  as `ExecutorInvalid`. A value is never clamped.

### Fixed

- A change to a `spin.kubeswift.io/` annotation of a SpinApp, such as
  `kubectl annotate spinapp <name> spin.kubeswift.io/drain-period=30s`, is
  reconciled at once; such edits do not change the generation, and were
  previously seen only with the next spec change. An unknown
  `spin.kubeswift.io/` annotation on a SpinApp is reported in a Warning
  Event.
- A SpinApp re-created while its predecessor's sandbox still drains is
  rechecked when that drain should end (every 5 to 30 seconds) instead of
  every 5 seconds, and waits 2 minutes plus that drain period before
  reporting `SandboxConflict`.

### Changed

- KubeSwift v0.16.4 is the contract-test and envtest dependency. v0.16.4
  hands a warm-pool slot to a checkout only once its guest is ready.
- While a deleted replica still terminates, `Progressing` names the sandbox
  its ordinal waits for; the `SandboxConflict` message names the deletion
  time instead of the age.

### Upgrade notes

- Upgrading from v0.1.0 changes no rendered SwiftSandbox spec, so it
  replaces no replica; the runtime image stays `spin-4.2.1-r2`.
- Upgrade the chart with `--reset-then-reuse-values` (Helm 3.14 or later)
  or with your saved values (`--values`), not with `--reuse-values`, which
  keeps the v0.1.0 chart's pinned controller digest and so the v0.1.0
  controller. See the README (Upgrade).
- Setting, changing or removing a drain period replaces the affected
  replicas once. A longer drain keeps each deleted replica, and its
  capacity, for that long, makes a rolling update of N replicas take at
  least N times the drain period of the replicas it replaces, and sets
  the launcher pod's termination grace period (drain plus 15 seconds),
  which node drains wait for.
- SpinApp authors can set a drain period of up to 10 minutes unless the
  executor sets `spin.kubeswift.io/max-drain-period`.

## v0.1.0 (2026-10-11)

First release. kubeswift-spin is an external SpinKube executor that runs
each SpinApp replica in its own KubeSwift microVM sandbox. Licensed under
the Apache License 2.0.

Supported baseline: KubeSwift v0.16.3 or later, Spin Operator v0.6.1, Spin
v4.2.1 (runtime image `spin-4.2.1-r2`), Kubernetes 1.31 or later (1.34
tested), linux/amd64. Images are also published for linux/arm64, which has
not been validated. See docs/compatibility.md for what was tested.

### Added

- External SpinKube executor: SpinApps whose executor is labelled
  `spin.kubeswift.io/managed-by: kubeswift-spin` and sets
  `createDeployment: false` are realized as KubeSwift SwiftSandboxes, one
  per replica. No CRD.
- Executor profiles through `spin.kubeswift.io/` annotations: runtime
  image, pull secret, verify key, network mode, rootfs mode, kernel
  profile, warm pool, node selector, default CPU and memory, egress
  allowlist (`egress-allow`), ingress peers (`ingress-from`) and readiness
  startup (`readiness-startup`).
- Compatibility analysis of every Spin Operator v0.6.1 `SpinAppSpec` field;
  unsupported configuration blocks reconciliation with a condition and an
  Event naming the field.
- Replica reconciliation: create, scale, deletion, conflict detection, and
  replacement of failed replicas (including liveness failures) with a
  backoff of 10 seconds doubling to 5 minutes. Status on the standard
  SpinKube conditions and `readyReplicas`, which counts only verified
  readiness.
- Rolling updates with one surge replica (ADR 0013): a replica at the new
  revision is created before an available one is removed, so
  `spec.replicas` replicas stay available, including for a single replica.
  Scale-downs keep available replicas until the remaining ones are ready.
- Exposure through Spin Operator's SpinApp Service, readiness and liveness
  probes from `spec.checks`, and readiness startup: a replica without its
  own readiness check is ready about 0.1 seconds after Spin first answers.
- Secret-backed variables and runtime-config options,
  `runtimeConfig.loadFromSecret` and private application registries through
  `imagePullSecrets`. Secrets are passed to KubeSwift by reference;
  kubeswift-spin reads no Secret.
- KubeSwift feature detection from the published OpenAPI schema (ADR 0012),
  reported in the startup log line `SwiftSandbox features detected`.
- Warm pools through `SwiftSandboxPool`, with a full shape check before a
  pool is used (`WarmPoolIncompatible`).
- `SandboxRejected` when the API server refuses to create a SwiftSandbox
  (for example a ResourceQuota), with a growing retry delay.
- Runtime image `spin-4.2.1-r2`: Spin v4.2.1 (verified against its release
  checksums and signatures) and an entrypoint that drops root and sets
  `no_new_privs`, versioned independently of the controller.
- Helm chart with least-privilege RBAC enforced by a policy check, startup
  API and permission checks, and Prometheus metrics.
- Example Spin applications: hello-http, request-info, key-value,
  outbound-http, serverless-ai and experimental MCP tools.
- `startupbench` (`test/perf/startupbench`) and `make perf-startup`, a
  startup benchmark for KVM clusters.
- Tests: unit, envtest on Kubernetes 1.34 and 1.37, a kind integration
  test with Spin Operator, Docker tests of the runtime image and examples,
  and a KVM end-to-end test with nine phases.
- Release workflow publishing signed images, chart and example artifacts,
  with provenance attestations, SBOMs and checksums, gated on a full
  OSV-Scanner scan of the tagged commit.

### Upgrade notes

- Upgrading KubeSwift to a version that adds a feature kubeswift-spin uses
  (exposure in v0.16.0, readiness startup in v0.16.2) changes the rendered
  sandbox spec, so the affected replicas are replaced once, one at a time.
  Upgrading KubeSwift from v0.16.2 to v0.16.3 changes no rendered spec;
  apply its CRDs first, as its release notes describe.
- A rollout runs one extra sandbox per SpinApp, the surge replica
  `<spinapp>-<replicas>`. Leave room for it in node capacity and in any
  ResourceQuota on SwiftSandboxes or launcher pods.
- Rotating a referenced Secret does not replace replicas; values are read
  when a sandbox starts.

### Known issues

- Spin Operator v0.6.1 rejects a `spec.checks` `httpGet` without
  `httpHeaders` at admission. Set `httpHeaders: []`.
- When a check omits `initialDelaySeconds`, Spin Operator applies 10
  seconds; the examples set 1.

### Known limitations

- Validated on linux/amd64 and one KVM lab cluster only.
- A deleted replica drains for KubeSwift's default of 5 seconds and is
  then stopped; a request still running after that is cut. A launcher pod
  deleted with `--force` bypasses the drain and the isolation kept through
  it (not tested).
- On KubeSwift v0.16.0 to v0.16.2 a deleted replica is not drained, its
  NetworkPolicy is removed while it can still serve, and a SpinApp
  re-created under the same name can be attached to the old launcher; the
  controller logs that KubeSwift is older than v0.16.3. On KubeSwift
  v0.15.1, HTTP SpinApps cannot be reached and Secret-backed configuration
  is rejected.
- The first checkout from a newly created warm pool is much slower than
  one from an established pool.
- `spec.image` must start with a registry host (`docker.io/org/app`, not
  `org/app`). Application artifacts are not signature-verified. The
  application registry must serve HTTPS with a certificate the runtime
  image's CA bundle trusts; there is no option for a custom CA.
- Registry credentials and Secret-backed configuration are readable by the
  Spin process inside the guest for the sandbox's lifetime.
- Any SpinApp author in a namespace can expose that namespace's Secrets to
  their application. Executor authors control sandbox images, nodes and
  network modes; there is no administrator policy for executor profiles.
- Not supported, among others (see docs/compatibility.md): autoscaling,
  `serviceAccountName`, volumes, `configMapKeyRef`,
  `deploymentConfig.caCertSecret`.
