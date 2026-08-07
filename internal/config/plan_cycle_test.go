package config

import (
	"errors"
	"testing"

	"github.com/opentsc/omyaipc/internal/schema"
)

func TestPLAN_CYCLE_001RejectsSelfDependency(t *testing.T) {
	digest := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	body := `{"schema_version":1,"manifest_digest":"` + digest + `","observed_digest":"` + digest + `","steps":[{"id":"step-a","member_id":"opencode","action":"install","depends_on":["step-a"]}]}`

	_, err := ParsePlan([]byte(body))
	if err == nil {
		t.Fatal("expected self dependency to be rejected")
	}
	var schemaError *schema.Error
	if !errors.As(err, &schemaError) {
		t.Fatalf("error type = %T, want *schema.Error", err)
	}
	if schemaError.Field != "steps[0].depends_on" || schemaError.Rule != "dependency cycle: step-a -> step-a" {
		t.Fatalf("schema error = %#v, want deterministic self-cycle error", schemaError)
	}
}

func TestPLAN_CYCLE_002RejectsTwoStepCycle(t *testing.T) {
	digest := "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	body := `{"schema_version":1,"manifest_digest":"` + digest + `","observed_digest":"` + digest + `","steps":[{"id":"step-a","member_id":"opencode","action":"install","depends_on":["step-b"]},{"id":"step-b","member_id":"claude","action":"install","depends_on":["step-a"]}]}`

	_, err := ParsePlan([]byte(body))
	if err == nil {
		t.Fatal("expected two-step dependency cycle to be rejected")
	}
	var schemaError *schema.Error
	if !errors.As(err, &schemaError) {
		t.Fatalf("error type = %T, want *schema.Error", err)
	}
	if schemaError.Field != "steps[1].depends_on" || schemaError.Rule != "dependency cycle: step-a -> step-b -> step-a" {
		t.Fatalf("schema error = %#v, want deterministic two-step cycle error", schemaError)
	}
}
