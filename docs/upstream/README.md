# Upstream KubeSwift requirements

Generic KubeSwift capabilities that this integration needed and that did not
exist in KubeSwift v0.15.1. Each document was written as a proposal for the
KubeSwift project; none of them is Spin-specific, and none is implemented in
this repository. KubeSwift v0.16.0 implemented all of them and closed the
issues below.

| Document | KubeSwift issue | KubeSwift v0.16.0 | Used by kubeswift-spin for |
|---|---|---|---|
| [kubeswift-sandbox-service-exposure.md](kubeswift-sandbox-service-exposure.md) | [#729](https://github.com/kubeswift-io/kubeswift/issues/729) | `spec.network.ports`, `spec.network.ingress`, `spec.podMetadata` | reaching HTTP SpinApps through the SpinApp Service; `spin.kubeswift.io/ingress-from`; `spec.podLabels` |
| [kubeswift-sandbox-health-probes.md](kubeswift-sandbox-health-probes.md) | [#729](https://github.com/kubeswift-io/kubeswift/issues/729) | `spec.readinessProbe`, `spec.livenessProbe`, `WorkloadReady` | `readyReplicas`, `spec.checks`, readiness-gated rollouts |
| [kubeswift-sandbox-secret-projection.md](kubeswift-sandbox-secret-projection.md) | [#730](https://github.com/kubeswift-io/kubeswift/issues/730) | `env[].valueFrom.secretKeyRef`, `spec.secretFiles` | Secret-backed variables and runtime configuration, `loadFromSecret`, `imagePullSecrets`, LLM tokens (not `caCertSecret`) |
| [kubeswift-sandbox-artifact-projection.md](kubeswift-sandbox-artifact-projection.md) | [#731](https://github.com/kubeswift-io/kubeswift/issues/731) | `spec.artifacts` | mounting signed compiled caches; from v0.3.0, optionally the application's own artifact for warm replicas ([ADR 0015](../adr/0015-local-application-delivery.md)) |
| [kubeswift-sandbox-egress-allowlist.md](kubeswift-sandbox-egress-allowlist.md) | [#732](https://github.com/kubeswift-io/kubeswift/issues/732) | `spec.network.egress.allow` | `spin.kubeswift.io/egress-allow`: calling in-cluster services without the `open` mode |
| [kubeswift-sandbox-pool-shape-enforcement.md](kubeswift-sandbox-pool-shape-enforcement.md) | [#733](https://github.com/kubeswift-io/kubeswift/issues/733) | full slot shape compared at checkout | nothing new: kubeswift-spin still checks the shape itself |

Later requirements:

| Document | KubeSwift | Used by kubeswift-spin for |
|---|---|---|
| [kubeswift-sandbox-readiness-latency.md](kubeswift-sandbox-readiness-latency.md) | implemented in v0.16.2 ([#770](https://github.com/kubeswift-io/kubeswift/pull/770)): one pod write for readiness, `spec.readinessStartup` | `spin.kubeswift.io/readiness-startup`: a replica is ready about when it answers |
| [kubeswift-sandbox-termination-drain.md](kubeswift-sandbox-termination-drain.md) | implemented in v0.16.3 ([#774](https://github.com/kubeswift-io/kubeswift/pull/774)) | removing an old replica during a rollout without relying on the guest ignoring the ACPI power button |
| [kubeswift-artifact-cache-tenant-isolation.md](kubeswift-artifact-cache-tenant-isolation.md) | proposal, not filed | compiled caches in namespaces whose tenants can exec into pods ([ADR 0014](../adr/0014-compiled-wasmtime-cache.md)) |
| [kubeswift-optional-artifact-pull-secret.md](kubeswift-optional-artifact-pull-secret.md) | fixed in v0.19.2 ([kubeswift-io/kubeswift#844](https://github.com/kubeswift-io/kubeswift/issues/844)); kubeswift-spin v0.2.1 dropped its workaround | a missing cache pull Secret not failing replicas ([ADR 0014](../adr/0014-compiled-wasmtime-cache.md)) |
| [kubeswift-artifact-fetch-hardening.md](kubeswift-artifact-fetch-hardening.md) | proposal, not filed | per-artifact size limits, HTTPS-only fetches, `index.json` reference names and anonymous fetches for application artifacts tenants choose ([ADR 0015](../adr/0015-local-application-delivery.md)) |
| [kubeswift-redispatch-readiness.md](kubeswift-redispatch-readiness.md) | fixed in v0.19.2 ([kubeswift-io/kubeswift#843](https://github.com/kubeswift-io/kubeswift/issues/843)); kubeswift-spin v0.2.1 dropped its workaround | a warm replica whose cache was skipped at checkout becoming ready ([ADR 0014](../adr/0014-compiled-wasmtime-cache.md)) |
| [kubeswift-placement-target-nodes.md](kubeswift-placement-target-nodes.md) | partly addressed in v0.21.2 ([kubeswift-io/kubeswift#889](https://github.com/kubeswift-io/kubeswift/issues/889)): prepared nodes stay `Prepared` across checkouts and rechecks; `NoTargetNodes` remains while no slot runs, and always with `minWarm: 0` | local applications not falling back while a pool is between a checkout and its refill ([ADR 0015](../adr/0015-local-application-delivery.md)) |

kubeswift-spin uses these features only when the installed KubeSwift
serves them ([ADR 0012](../adr/0012-feature-detection.md)). On v0.15.1 it
runs in the degraded mode described in
[compatibility.md](../compatibility.md#kubeswift-features).
