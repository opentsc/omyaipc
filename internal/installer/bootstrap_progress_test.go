package installer

import (
	"testing"

	"github.com/opentsc/omyaipc/internal/workspace"
)

func TestForwardWorkspaceProgressReservesVerifyAndActivateRange(t *testing.T) {
	var events []workspace.Progress
	lifecycle := &BootstrapLifecycle{progress: func(event workspace.Progress) {
		events = append(events, event)
	}}
	forward := lifecycle.forwardWorkspaceProgress(60)

	forward(workspace.Progress{Stage: "check", Status: "running", Item: "targets"})
	forward(workspace.Progress{Stage: "copy", Status: "running", Current: 1, Total: 2, Item: "one"})
	forward(workspace.Progress{Stage: "copy", Status: "complete", Current: 2, Total: 2, Item: "done"})
	forward(workspace.Progress{Stage: "verify", Status: "running", Item: "verify"})

	if len(events) != 4 {
		t.Fatalf("progress event count = %d, want 4", len(events))
	}
	if got := events[0]; got.Stage != "copy" || got.Current != 60 || got.Total != 100 {
		t.Fatalf("forwarded check = %#v", got)
	}
	if got := events[1]; got.Current != 65 || got.Total != 100 {
		t.Fatalf("halfway copy = %#v, want current 65 of 100", got)
	}
	if got := events[2]; got.Current != 70 || got.Total != 100 {
		t.Fatalf("completed copy = %#v, want current 70 of 100", got)
	}
	if got := events[3]; got.Stage != "verify" || got.Current != 0 || got.Total != 0 {
		t.Fatalf("verify progress was unexpectedly remapped: %#v", got)
	}
}
