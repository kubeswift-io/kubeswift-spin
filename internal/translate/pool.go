package translate

import (
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"

	sandboxv1alpha1 "github.com/kubeswift-io/kubeswift-spin/internal/sandboxapi"
)

// PoolMismatches lists every way a SwiftSandboxPool's slot shape differs from
// the sandbox spec that would claim a slot.
//
// KubeSwift v0.16.0 compares the full shape at checkout and boots cold on a
// mismatch; v0.15.1 compared only image, network mode and verification key
// and could hand out a slot of a different shape. kubeswift-spin checks the
// shape itself on every version and refuses an incompatible pool instead of
// falling back silently (ADR 0007).
func PoolMismatches(spec *sandboxv1alpha1.SwiftSandboxSpec, namespace string, pool *sandboxv1alpha1.SwiftSandboxPool) []string {
	ps := &pool.Spec
	var out []string
	add := func(field, want, got string) {
		out = append(out, fmt.Sprintf("%s: sandbox needs %q, pool has %q", field, want, got))
	}
	if ps.Image != spec.Image {
		add("image", spec.Image, ps.Image)
	}
	if orDefaultCPU(ps.CPU) != orDefaultCPU(spec.CPU) {
		add("cpu", fmt.Sprint(orDefaultCPU(spec.CPU)), fmt.Sprint(orDefaultCPU(ps.CPU)))
	}
	if ps.Memory.Cmp(spec.Memory) != 0 {
		add("memory", spec.Memory.String(), ps.Memory.String())
	}
	if orDefaultNet(ps.Network.Mode) != orDefaultNet(spec.Network.Mode) {
		add("network.mode", string(orDefaultNet(spec.Network.Mode)), string(orDefaultNet(ps.Network.Mode)))
	}
	if orDefaultRootfs(ps.RootfsMode) != orDefaultRootfs(spec.RootfsMode) {
		add("rootfsMode", string(orDefaultRootfs(spec.RootfsMode)), string(orDefaultRootfs(ps.RootfsMode)))
	}
	if kernelName(ps.KernelProfileRef) != kernelName(spec.KernelProfileRef) {
		add("kernelProfileRef", kernelName(spec.KernelProfileRef), kernelName(ps.KernelProfileRef))
	}
	if secretName(ps.VerifyKeySecretRef) != secretName(spec.VerifyKeySecretRef) {
		add("verifyKeySecretRef", secretName(spec.VerifyKeySecretRef), secretName(ps.VerifyKeySecretRef))
	}
	// As KubeSwift compares it: every label the sandbox requires must be one
	// the pool requires too, so every slot's node satisfies it. A pool that
	// requires more labels is compatible.
	if missing := unmetSelector(ps.NodeSelector, spec.NodeSelector); len(missing) > 0 {
		out = append(out, fmt.Sprintf("nodeSelector: the pool does not require %s", strings.Join(missing, ", ")))
	}
	// KubeSwift v0.16.0 compares exposed ports, the egress allowlist and the
	// ingress peers at checkout too: a slot booted without them cannot be
	// given them.
	if a, b := portsKey(spec.Network.Ports), portsKey(ps.Network.Ports); a != b {
		add("network.ports", a, b)
	}
	if a, b := egressKey(spec.Network.Egress, namespace), egressKey(ps.Network.Egress, pool.Namespace); a != b {
		add("network.egress", a, b)
	}
	if a, b := ingressKey(spec.Network.Ingress), ingressKey(ps.Network.Ingress); a != b {
		add("network.ingress.from", a, b)
	}
	if ps.GPUProfileRef != nil {
		out = append(out, "gpuProfileRef: pool slots hold a GPU, which a Spin sandbox does not use")
	}
	if ps.Model != nil {
		out = append(out, "model: pool slots mount a model artifact, which a Spin sandbox does not use")
	}
	// KubeSwift boots a claiming sandbox cold unless it resolves to the
	// pool's value, and a Spin sandbox leaves it unset (Disabled).
	if ps.NestedVirtualization == sandboxv1alpha1.NestedVirtualizationEnabled {
		out = append(out, "nestedVirtualization: pool slots run with nested virtualization Enabled, which a Spin sandbox does not use")
	}
	// Likewise for a SPIFFE identity. KubeSwift needs network mode proxied or
	// brokered for it, but checks that for pools only in the pool controller,
	// so a restricted pool with an identity is admitted.
	if ps.Identity != nil && ps.Identity.SPIFFE == sandboxv1alpha1.SandboxIdentitySPIFFEEnabled {
		out = append(out, "identity: pool slots get a SPIFFE identity, which a Spin sandbox does not use")
	}
	return out
}

// unmetSelector returns the sandbox's node labels the pool does not require,
// sorted, as key=value.
func unmetSelector(pool, sandbox map[string]string) []string {
	var missing []string
	for k, v := range sandbox {
		if pv, ok := pool[k]; !ok || pv != v {
			missing = append(missing, k+"="+v)
		}
	}
	sort.Strings(missing)
	return missing
}

func orDefaultCPU(c int32) int32 {
	if c == 0 {
		return 1
	}
	return c
}

func orDefaultNet(m sandboxv1alpha1.SandboxNetworkMode) sandboxv1alpha1.SandboxNetworkMode {
	if m == "" {
		return sandboxv1alpha1.SandboxNetworkRestricted
	}
	return m
}

func orDefaultRootfs(m sandboxv1alpha1.SandboxRootfsMode) sandboxv1alpha1.SandboxRootfsMode {
	if m == "" {
		return sandboxv1alpha1.SandboxRootfsBlock
	}
	return m
}

func secretName(r *sandboxv1alpha1.SecretObjectReference) string {
	if r == nil {
		return ""
	}
	return r.Name
}

// defaultKernelProfile is the SwiftKernel KubeSwift boots when
// kernelProfileRef is unset (KubeSwift v0.15.1).
const defaultKernelProfile = "sandbox"

func kernelName(r *corev1.LocalObjectReference) string {
	if n := refName(r); n != "" {
		return n
	}
	return defaultKernelProfile
}

func refName(r *corev1.LocalObjectReference) string {
	if r == nil {
		return ""
	}
	return r.Name
}

func portsKey(ports []sandboxv1alpha1.SandboxPort) string {
	var out []string
	for _, p := range ports {
		proto := string(p.Protocol)
		if proto == "" {
			proto = "TCP"
		}
		out = append(out, fmt.Sprintf("%s=%d/%s", p.Name, p.Port, proto))
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// egressKey normalizes an egress allowlist; a Service without a namespace is
// in the namespace of the object that declares it.
func egressKey(e *sandboxv1alpha1.SandboxEgress, namespace string) string {
	if e == nil {
		return ""
	}
	var out []string
	for _, r := range e.Allow {
		var ports []string
		for _, p := range r.Ports {
			proto := string(p.Protocol)
			if proto == "" {
				proto = "TCP"
			}
			ports = append(ports, fmt.Sprintf("%d/%s", p.Port, proto))
		}
		sort.Strings(ports)
		// As KubeSwift compares it: in canonical form (10.0.0.5/24 is
		// 10.0.0.0/24).
		dest := "cidr " + r.CIDR
		if _, n, err := net.ParseCIDR(r.CIDR); err == nil {
			dest = "cidr " + n.String()
		}
		if r.Service != nil {
			ns := r.Service.Namespace
			if ns == "" {
				ns = namespace
			}
			dest = "service " + ns + "/" + r.Service.Name
		}
		out = append(out, dest+" "+strings.Join(ports, ","))
	}
	sort.Strings(out)
	return strings.Join(out, "; ")
}

// ingressKey is ingress.from as JSON, compared the way KubeSwift v0.16.0
// does at checkout (order matters); "" when any source may connect.
func ingressKey(in *sandboxv1alpha1.SandboxIngress) string {
	if in == nil || len(in.From) == 0 {
		return ""
	}
	b, err := json.Marshal(in.From)
	if err != nil {
		return fmt.Sprintf("unencodable %d peers", len(in.From))
	}
	return string(b)
}
