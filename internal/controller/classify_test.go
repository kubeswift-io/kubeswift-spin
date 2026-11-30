package controller

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/kubeswift-io/kubeswift-spin/internal/rollout"
	sandboxv1alpha1 "github.com/kubeswift-io/kubeswift-spin/internal/sandboxapi"
	"github.com/kubeswift-io/kubeswift-spin/internal/translate"
)

func TestClassifyWaiting(t *testing.T) {
	resolvedFalse := metav1.Condition{
		Type: sandboxv1alpha1.SwiftSandboxConditionResolved, Status: metav1.ConditionFalse,
		Reason: "KernelNotFound", Message: "no SwiftKernel named sandbox",
	}
	resolvedTrue := metav1.Condition{
		Type: sandboxv1alpha1.SwiftSandboxConditionResolved, Status: metav1.ConditionTrue, Reason: "Resolved",
	}
	const unschedulable = "waiting for a node: 0/2 nodes are available: 2 Insufficient memory."
	cases := []struct {
		name        string
		phase       sandboxv1alpha1.SwiftSandboxPhase
		message     string
		conditions  []metav1.Condition
		wantReason  string
		wantMessage string
	}{
		{name: "not reconciled yet"},
		{name: "pending without a message", phase: sandboxv1alpha1.SwiftSandboxPending},
		{name: "unschedulable launcher", phase: sandboxv1alpha1.SwiftSandboxPending, message: unschedulable,
			wantReason: "Pending", wantMessage: unschedulable},
		{name: "unschedulable launcher after resolving", phase: sandboxv1alpha1.SwiftSandboxPending, message: unschedulable,
			conditions: []metav1.Condition{resolvedTrue}, wantReason: "Pending", wantMessage: unschedulable},
		{name: "unresolved reference wins", phase: sandboxv1alpha1.SwiftSandboxPending, message: "no SwiftKernel named sandbox",
			conditions: []metav1.Condition{resolvedFalse}, wantReason: "KernelNotFound", wantMessage: "no SwiftKernel named sandbox"},
		{name: "materializing", phase: sandboxv1alpha1.SwiftSandboxMaterializing, message: "materializing rootfs"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sb := &sandboxv1alpha1.SwiftSandbox{
				ObjectMeta: metav1.ObjectMeta{Name: translate.SandboxName("hello", 0), Labels: map[string]string{
					translate.LabelOrdinal: "0", translate.LabelRevision: "r1",
				}},
				Status: sandboxv1alpha1.SwiftSandboxStatus{Phase: tc.phase, Message: tc.message, Conditions: tc.conditions},
			}
			inst := Classify("hello", sb)
			if inst.Health != rollout.Pending {
				t.Fatalf("health %v, want Pending", inst.Health)
			}
			if inst.WaitingReason != tc.wantReason || inst.WaitingMessage != tc.wantMessage {
				t.Fatalf("waiting %q: %q, want %q: %q", inst.WaitingReason, inst.WaitingMessage, tc.wantReason, tc.wantMessage)
			}
		})
	}
}
